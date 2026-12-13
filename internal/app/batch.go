package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"nulltrace/internal/adapters/ciscoios"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
	"nulltrace/internal/topology"
	"time"
)

type CollectionPlan struct {
	Site     inventory.Site `json:"site"`
	IDs      []string       `json:"device_ids"`
	Limits   jobs.Limits    `json:"limits"`
	Profile  string         `json:"profile"`
	Approval string         `json:"approval"`
}

func PreviewCollection(site inventory.Site, ids []string, limits jobs.Limits) (CollectionPlan, error) {
	if site.Validate() != nil || limits.Validate() != nil || len(ids) == 0 || len(ids) > 256 {
		return CollectionPlan{}, inventory.ErrInvalid
	}
	seen := map[string]bool{}
	for _, id := range ids {
		d, _, e := site.Target(id)
		if e != nil || d.Vendor != "cisco-ios" || seen[id] {
			return CollectionPlan{}, inventory.ErrInvalid
		}
		seen[id] = true
	}
	p := CollectionPlan{Site: site, IDs: append([]string{}, ids...), Limits: limits, Profile: "ciscoios-read-only-v1"}
	p.Site.Scopes = append([]string{}, site.Scopes...)
	p.Site.Devices = append([]inventory.Device{}, site.Devices...)
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	p.Approval = hex.EncodeToString(sum[:])
	return p, nil
}

type Collector interface {
	Collect(context.Context, inventory.Site, string) (Collection, error)
	SourceKind() string
}
type SSHCollector struct {
	User       string
	Password   []byte
	KnownHosts string
}

func (SSHCollector) SourceKind() string { return "live_ssh" }
func (c SSHCollector) Collect(ctx context.Context, s inventory.Site, id string) (Collection, error) {
	return CollectDevice(ctx, s, id, c.User, c.Password, c.KnownHosts)
}

type CollectionService struct {
	pool   *jobs.Pool[Collection]
	limits jobs.Limits
}

func NewCollectionService(l jobs.Limits) (*CollectionService, error) {
	p, e := jobs.New[Collection](l)
	if e != nil {
		return nil, e
	}
	return &CollectionService{pool: p, limits: l}, nil
}

func missingDevice(id, name, source, reason string) domain.Device {
	obs := func(kind, command string) domain.Observation {
		return domain.Observation{ID: id + "/" + kind, DeviceID: id, Command: command, ParserVersion: ciscoios.ParserVersion, SourceKind: source, Source: "read-only-v1", Completeness: domain.Missing, Reason: reason}
	}
	return domain.Device{ID: id, Name: name, Trunks: obs("trunks", "show interfaces trunk"), NeighborObservation: obs("neighbors", "show cdp neighbors")}
}

// Collect builds topology only from observations and explicit inventory names.
// It does not expand neighbors, infer identity from reachability, or run new rules.
func (s *CollectionService) Collect(ctx context.Context, p CollectionPlan, authorized bool, c Collector) (Report, error) {
	current, e := PreviewCollection(p.Site, p.IDs, p.Limits)
	if e != nil || !authorized || p.Approval != current.Approval || c == nil || p.Limits != s.limits {
		return Report{}, errors.New("collection plan not approved")
	}
	source := c.SourceKind()
	mode := "LIVE"
	if source == "synthetic_fixture" {
		mode = "OFFLINE"
	} else if source != "live_ssh" {
		return Report{}, errors.New("unsupported collection source")
	}
	tasks := make([]jobs.Task, len(p.IDs))
	for i, id := range p.IDs {
		d, _, _ := p.Site.Target(id)
		tasks[i] = jobs.Task{Key: d.Address, Index: i}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	results, runErr := s.pool.Run(ctx, tasks, func(ctx context.Context, t jobs.Task) (Collection, error) {
		return c.Collect(ctx, p.Site, p.IDs[t.Index])
	})
	if results == nil {
		return Report{}, runErr
	}
	r := Report{Mode: mode, SourceKind: source, CollectionStatus: "complete", Assessment: domain.Unknown, Devices: []domain.Device{}, Findings: []domain.Finding{}, Limitations: []string{"Collection and observed CDP topology only; no complete-network or connectivity claim.", "Topology names are owner-supplied mappings, not authenticated vendor or hardware compatibility evidence.", "Unresolved neighbors are not authorized targets. No automatic neighbor expansion occurs."}}
	complete := 0
	for i, result := range results {
		target, _, _ := p.Site.Target(p.IDs[i])
		d := result.Value.Device
		if d.ID != target.ID || d.Trunks.SourceKind != source || d.NeighborObservation.SourceKind != source {
			d = missingDevice(target.ID, target.TopologyName, source, "not collected or invalid result")
		}
		d.Name = target.TopologyName
		if result.Status == "completed" && d.Trunks.Completeness == domain.Complete && d.NeighborObservation.Completeness == domain.Complete {
			complete++
		}
		r.Devices = append(r.Devices, d)
	}
	if complete < len(r.Devices) {
		r.CollectionStatus = "partial"
	}
	if complete == 0 {
		r.CollectionStatus = "failed"
	}
	if runErr != nil {
		r.CollectionStatus = "canceled"
	}
	r.Graph = topology.Build(r.Devices)
	return r, runErr
}
