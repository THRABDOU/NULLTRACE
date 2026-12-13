// Package discovery checks one owner-approved management endpoint per address.
// It never authenticates, fingerprints vendors or expands observed neighbors.
package discovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
	"strconv"
	"time"
)

var ErrInvalid = errors.New("invalid or unapproved discovery plan")

type Target struct {
	Address     string `json:"address"`
	Port        uint16 `json:"port"`
	InventoryID string `json:"inventory_id,omitempty"`
}
type Plan struct {
	Site     string      `json:"site"`
	Scope    []string    `json:"scope"`
	Targets  []Target    `json:"targets"`
	Limits   jobs.Limits `json:"limits"`
	Approval string      `json:"approval"`
}

func Preview(site inventory.Site, requested []string, port uint16, limits jobs.Limits) (Plan, error) {
	if site.Validate() != nil || port == 0 || limits.Validate() != nil {
		return Plan{}, ErrInvalid
	}
	requestedScope, e := domain.NewScope(requested)
	if e != nil {
		return Plan{}, ErrInvalid
	}
	allowed, _ := domain.NewScope(site.Scopes)
	// Validate the full requested extent, not just addresses selected for probing.
	for _, entry := range requested {
		p, e := netip.ParsePrefix(entry)
		if e != nil {
			a, _ := netip.ParseAddr(entry)
			p = netip.PrefixFrom(a, a.BitLen())
		}
		n := 1 << (p.Addr().BitLen() - p.Bits())
		for i, a := 0, p.Addr(); i < n; i, a = i+1, a.Next() {
			if _, e := allowed.Authorize(a.String()); e != nil {
				return Plan{}, ErrInvalid
			}
		}
	}
	p := Plan{Site: site.Name, Scope: append([]string{}, requested...), Targets: []Target{}, Limits: limits}
	keys := map[string]string{}
	for _, d := range site.Devices {
		a, _ := netip.ParseAddr(d.Address)
		keys[a.String()] = d.ID
	}
	for _, a := range requestedScope.Targets() {
		p.Targets = append(p.Targets, Target{Address: a.String(), Port: port, InventoryID: keys[a.String()]})
	}
	if len(p.Targets) == 0 {
		return Plan{}, ErrInvalid
	}
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	p.Approval = hex.EncodeToString(sum[:])
	return p, nil
}

type Check struct {
	Target     Target    `json:"target"`
	Status     string    `json:"status"`
	ObservedAt time.Time `json:"observed_at"`
}
type Report struct {
	Mode        string   `json:"mode"`
	SourceKind  string   `json:"source_kind"`
	Plan        Plan     `json:"plan"`
	Status      string   `json:"status"`
	Checks      []Check  `json:"checks"`
	Limitations []string `json:"limitations"`
}
type Probe interface {
	Check(context.Context, domain.Scope, Target) (bool, error)
}
type TCP struct{}

func (TCP) Check(ctx context.Context, scope domain.Scope, t Target) (bool, error) {
	a, e := scope.Authorize(t.Address)
	if e != nil || t.Port == 0 {
		return false, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	conn, e := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(a.String(), strconv.Itoa(int(t.Port))))
	if e != nil {
		return false, errors.New("management endpoint not reached by this probe")
	}
	conn.Close()
	return true, nil
}
func Run(ctx context.Context, site inventory.Site, requested []string, port uint16, limits jobs.Limits, approval string, authorized bool, probe Probe) (Report, error) {
	p, e := Preview(site, requested, port, limits)
	if e != nil || !authorized || approval != p.Approval || probe == nil {
		return Report{}, ErrInvalid
	}
	r := Report{Mode: "LIVE", SourceKind: "live_tcp", Plan: p, Status: "completed", Checks: make([]Check, len(p.Targets)), Limitations: []string{"A TCP connection only shows this management endpoint was reachable from this host at observation time.", "Failed probes do not establish that a device is offline. No authentication or vendor support was inferred.", "Neighbors and interface suggestions never authorize additional probes."}}
	scope, _ := domain.NewScope(site.Scopes)
	pool, _ := jobs.New[bool](limits)
	tasks := make([]jobs.Task, len(p.Targets))
	for i, t := range p.Targets {
		tasks[i] = jobs.Task{Key: t.Address, Index: i}
		r.Checks[i] = Check{Target: t, Status: "unverified"}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	results, runErr := pool.Run(ctx, tasks, func(ctx context.Context, t jobs.Task) (bool, error) {
		return probe.Check(ctx, scope, p.Targets[t.Index])
	})
	for i, result := range results {
		status := "unreachable_by_probe"
		if result.Value {
			status = "reachable"
		}
		if result.Status == "canceled" {
			status = "unverified"
		}
		r.Checks[i].Status = status
		r.Checks[i].ObservedAt = result.StartedAt
		if status != "reachable" {
			r.Status = "partial"
		}
	}
	if runErr != nil {
		r.Status = "canceled"
	}
	return r, runErr
}

// Merge preserves existing identities and adds reachable candidates as unverified.
func Merge(site inventory.Site, r Report) (inventory.Site, error) {
	if site.Validate() != nil || r.SourceKind != "live_tcp" || r.Plan.Site != site.Name || len(r.Plan.Targets) == 0 {
		return inventory.Site{}, ErrInvalid
	}
	p, e := Preview(site, r.Plan.Scope, r.Plan.Targets[0].Port, r.Plan.Limits)
	if e != nil || p.Approval != r.Plan.Approval || len(r.Checks) != len(p.Targets) {
		return inventory.Site{}, ErrInvalid
	}
	result := site
	result.Devices = append([]inventory.Device{}, site.Devices...)
	for i, c := range r.Checks {
		if c.Target != p.Targets[i] {
			return inventory.Site{}, ErrInvalid
		}
		if c.Status != "reachable" || c.Target.InventoryID != "" {
			continue
		}
		sum := sha256.Sum256([]byte(c.Target.Address))
		id := "candidate-" + hex.EncodeToString(sum[:8])
		if e = result.Add(inventory.Device{ID: id, Address: c.Target.Address, Port: c.Target.Port, Vendor: "unverified"}); e != nil {
			return inventory.Site{}, e
		}
	}
	return result, nil
}
