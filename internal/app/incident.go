package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"nulltrace/internal/adapters/ciscoios"
	"nulltrace/internal/audit"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/topology"
	"os"
	"slices"
	"strings"
	"time"
)

var ErrIncident = errors.New("invalid incident, source job or interface evidence")

type Incident struct {
	Type        string             `json:"type"`
	Segment     netip.Prefix       `json:"segment"`
	Destination netip.Addr         `json:"destination"`
	Start       time.Time          `json:"start"`
	VLAN        uint16             `json:"vlan,omitempty"`
	Source      string             `json:"source"`
	Job         string             `json:"job,omitempty"`
	Port        audit.PortEvidence `json:"port"`
	ProbeJob    string             `json:"probe_job,omitempty"`
}
type Hypothesis struct {
	Cause         string   `json:"cause"`
	Confidence    string   `json:"confidence"`
	Supporting    []string `json:"supporting"`
	Contradicting []string `json:"contradicting"`
	Missing       []string `json:"missing"`
	Next          string   `json:"next"`
}
type Investigation struct {
	Host        *HostView        `json:"management_host_now,omitempty"`
	Mode        string           `json:"mode"`
	Input       Incident         `json:"input"`
	Evidence    Report           `json:"collection"`
	Findings    []domain.Finding `json:"findings"`
	Rates       audit.Rates      `json:"ingress"`
	Probe       *ProbeEvidence   `json:"probe,omitempty"`
	Hypotheses  []Hypothesis     `json:"hypotheses"`
	Limitations []string         `json:"limitations"`
}

// Report only aggregate local context. Current interface state cannot
// reconstruct the earlier path of a stored probe.
type HostView struct {
	CheckedAt time.Time `json:"checked_at"`
	Status    string    `json:"status"`
}

func inspectHost(segment netip.Prefix) *HostView {
	h := &HostView{time.Now().UTC(), "unknown"}
	interfaces, e := net.Interfaces()
	if e != nil {
		return h
	}
	complete := true
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, e := iface.Addrs()
		if e != nil {
			complete = false
			continue
		}
		for _, addr := range addrs {
			p, e := netip.ParsePrefix(addr.String())
			if e != nil {
				complete = false
				continue
			}
			if segment.Contains(p.Addr()) {
				h.Status = "local address in reported segment"
				return h
			}
		}
	}
	if complete {
		h.Status = "no active non-loopback address observed in reported segment"
	}
	return h
}

type ProbeEvidence struct {
	Status string    `json:"status"`
	At     time.Time `json:"at"`
	Port   uint16    `json:"port"`
}

func LoadIncident(path string) (Incident, error) {
	f, e := os.Open(path)
	if e != nil {
		return Incident{}, ErrIncident
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() {
		return Incident{}, ErrIncident
	}
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 || !inventory.UniqueJSON(b) {
		return Incident{}, ErrIncident
	}
	var in Incident
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		return Incident{}, ErrIncident
	}
	return in, nil
}
func Investigate(ctx context.Context, in Incident, j SavedJob, probe *ExecutionState) (Investigation, error) {
	if e := ctx.Err(); e != nil {
		return Investigation{}, e
	}
	r := j.Report
	if ValidateStoredReport(r) != nil || in.Job != j.ID || in.Start.IsZero() || !in.Segment.IsValid() || in.Segment != in.Segment.Masked() || in.Segment.Addr().Is4In6() || in.VLAN > 4094 || (in.Type != "connectivity-failure" && in.Type != "slow-network") {
		return Investigation{}, ErrIncident
	}
	if _, e := domain.NewScope([]string{in.Destination.String()}); e != nil {
		return Investigation{}, ErrIncident
	}
	if r.Mode == "OFFLINE" && in.Source != "synthetic_fixture" || r.Mode == "LIVE" && (in.Source != "operator" || j.ID == "") {
		return Investigation{}, ErrIncident
	}
	p := &in.Port
	name, e := ciscoios.NormalizeInterface(p.Interface)
	if e != nil || len(p.Samples) > 2 {
		return Investigation{}, ErrIncident
	}
	p.Interface = name
	for _, v := range []string{p.Admin, p.Oper} {
		if v != "" && v != "up" && v != "down" {
			return Investigation{}, ErrIncident
		}
	}
	found := false
	for _, d := range r.Devices {
		if d.ID == p.Device {
			found = true
		}
	}
	if !found {
		return Investigation{}, ErrIncident
	}
	out := Investigation{Mode: r.Mode, Input: in, Evidence: r, Limitations: []string{"The operator associates the selected interface with the reported segment. The forwarding path and routing context are unverified.", "Device observations and management-host checks cannot establish user endpoint connectivity or prove causation.", "Only evidence at or after the reported start and within one hour is used to rank hypotheses."}}
	if r.Mode == "LIVE" {
		out.Host = inspectHost(in.Segment)
		out.Limitations = append(out.Limitations, "Current local interface membership does not establish the historical probe path or gateway reachability.")
	}
	if in.ProbeJob != "" {
		if probe == nil || probe.ID != in.ProbeJob || probe.SiteID != j.SiteID || probe.Discovery == nil || probe.Discovery.SourceKind != "live_tcp" || r.Mode != "LIVE" {
			return Investigation{}, ErrIncident
		}
		for _, v := range probe.Discovery.Checks {
			if v.Target.Address == in.Destination.String() {
				out.Probe = &ProbeEvidence{v.Status, v.ObservedAt, v.Target.Port}
			}
		}
		if out.Probe == nil {
			return Investigation{}, ErrIncident
		}
	}
	recent := func(t time.Time) bool { return !t.Before(in.Start) && t.Sub(in.Start) <= time.Hour }
	portRules, rates := audit.EvaluatePort(*p)
	out.Rates = rates
	out.Findings = portRules
	graph := topology.Build(r.Devices)
	links, e := audit.Evaluate(ctx, r.Devices, graph, nil)
	if e != nil {
		return Investigation{}, e
	}
	exceptions := map[string]domain.Finding{}
	for _, f := range r.Findings {
		if f.Outcome == domain.Excepted {
			exceptions[f.ID] = f
		}
	}
	times := map[string]time.Time{}
	for _, d := range r.Devices {
		for _, o := range []domain.Observation{d.Trunks, d.NeighborObservation} {
			times[o.ID] = o.ObservedAt
		}
	}
	path := Hypothesis{Cause: "Trunk inconsistency on an adjacent link", Next: "Confirm the affected VLAN traverses this link and check native tagging at each end."}
	state := Hypothesis{Cause: "Selected interface unavailable", Next: portRules[0].Recommendation}
	loss := Hypothesis{Cause: "Ingress errors or drops", Next: portRules[1].Recommendation}
	classify := func(h *Hypothesis, f domain.Finding, usable bool) {
		switch {
		case !usable || f.Outcome == domain.Unknown:
			h.Missing = append(h.Missing, f.ID+" lacks relevant, contemporaneous evidence")
		case f.Outcome == domain.Fail:
			h.Supporting = append(h.Supporting, f.ID)
		case f.Outcome == domain.Pass:
			h.Contradicting = append(h.Contradicting, f.ID)
		}
	}
	classify(&state, portRules[0], recent(p.StateAt))
	timely := len(p.Samples) == 2 && recent(p.Samples[0].At) && recent(p.Samples[1].At)
	classify(&loss, portRules[1], timely)
	if timely && rates.DropsPerSecond != nil {
		if *rates.DropsPerSecond > 0 {
			loss.Supporting = append(loss.Supporting, "Ingress drops accumulated")
		} else {
			loss.Contradicting = append(loss.Contradicting, "No additional ingress drops")
		}
	} else {
		loss.Missing = append(loss.Missing, "Comparable ingress drop counts")
	}
	adjacent := map[string]bool{}
	for _, l := range graph.Links {
		for _, ep := range []domain.Endpoint{l.A, l.B} {
			if ep.DeviceID == p.Device && ep.Interface == name {
				adjacent[l.ID] = true
			}
		}
	}
	if len(adjacent) == 0 {
		path.Missing = append(path.Missing, "No observed adjacency for this port")
	}
	for _, f := range links {
		if !adjacent[f.LinkID] {
			continue
		}
		if prior, ok := exceptions[f.ID]; ok && f.RuleID == audit.VLANRuleID && f.Outcome == domain.Fail && slices.Equal(prior.OnlyA, f.OnlyA) && slices.Equal(prior.OnlyB, f.OnlyB) {
			f = prior
		}
		out.Findings = append(out.Findings, f)
		usable := true
		for _, ref := range f.Evidence {
			if !recent(times[ref.ObservationID]) {
				usable = false
			}
		}
		if f.Outcome == domain.Fail {
			usable = usable && in.VLAN != 0 && (slices.Contains(f.OnlyA, in.VLAN) || slices.Contains(f.OnlyB, in.VLAN) || f.NativeA == in.VLAN || f.NativeB == in.VLAN)
		}
		classify(&path, f, usable)
	}
	reach := Hypothesis{Cause: "Destination service unavailable from the management host", Next: "Compare the same service from the affected segment and check gateway and route evidence."}
	if out.Probe == nil || !recent(out.Probe.At) || out.Probe.Status == "unverified" {
		reach.Missing = []string{"No timely destination TCP check from the management host"}
	} else if out.Probe.Status == "reachable" {
		reach.Contradicting = []string{"Management host connected to this port"}
	} else if out.Probe.Status == "unreachable_by_probe" {
		reach.Supporting = []string{"Management host could not reach this port. Filtering is possible."}
	} else {
		return Investigation{}, ErrIncident
	}
	out.Hypotheses = []Hypothesis{state, path, loss, reach}
	if in.Type == "slow-network" {
		capacity := Hypothesis{Cause: "Ingress capacity pressure", Next: "Compare measured utilization with the site's normal workload and inspect queues over a longer interval."}
		if !timely || rates.IngressPercent == nil {
			capacity.Missing = []string{"Two timed ingress octet counts and a stable link speed"}
		} else if *rates.IngressPercent == 100 {
			capacity.Supporting = []string{"Measured ingress occupied the full nominal capacity over the interval"}
		} else if *rates.IngressPercent == 0 {
			capacity.Contradicting = []string{"No ingress octets accumulated"}
		} else {
			capacity.Missing = []string{"No workload baseline or queue evidence to interpret measured utilization"}
		}
		out.Hypotheses = []Hypothesis{capacity, loss, state, path, reach}
	}
	for i := range out.Hypotheses {
		h := &out.Hypotheses[i]
		h.Confidence = "inconclusive"
		if len(h.Supporting) > 0 {
			h.Confidence = "partial evidence"
		}
	}
	slices.SortStableFunc(out.Hypotheses, func(a, b Hypothesis) int { return len(b.Supporting) - len(a.Supporting) })
	return out, ctx.Err()
}
func (r Investigation) Write(w io.Writer) error {
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil || len(b) > 16<<20 {
		return ErrIncident
	}
	lower := strings.ToLower(string(b))
	for _, s := range []string{"password", "secret", "private key", "community", "authorization:", "token"} {
		if strings.Contains(lower, s) {
			return ErrIncident
		}
	}
	_, e = w.Write(append(b, '\n'))
	return e
}
