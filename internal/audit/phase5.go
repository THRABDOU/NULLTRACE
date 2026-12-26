package audit

import (
	"context"
	"nulltrace/internal/domain"
	"time"
)

func EvaluateNative(ctx context.Context, devices []domain.Device, g domain.Graph, exceptions []domain.Exception) ([]domain.Finding, error) {
	index, err := indexDevices(ctx, devices)
	if err != nil {
		return nil, err
	}
	return evaluateNative(ctx, index, g, exceptions)
}

func evaluateNative(ctx context.Context, devices deviceIndex, g domain.Graph, _ []domain.Exception) ([]domain.Finding, error) {
	var findings []domain.Finding
	for _, l := range g.Links {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f := domain.Finding{ID: "VLAN-002/1/" + l.ID, RuleID: "VLAN-002", RuleVersion: "1", Scope: "link", LinkID: l.ID, Outcome: domain.Unknown, Severity: "info", Evidence: append([]domain.EvidenceRef{}, l.Evidence...), Summary: "Reciprocal link or native VLAN evidence is incomplete.", Recommendation: "Verify both trunk endpoints and their intended native VLANs."}
		a, okA := trunk(devices, l.A)
		b, okB := trunk(devices, l.B)
		if l.Status == domain.Confirmed && linkEvidenceValid(l, devices) && okA && okB && a.NativeVLAN > 0 && a.NativeVLAN <= 4094 && b.NativeVLAN > 0 && b.NativeVLAN <= 4094 {
			f.NativeA, f.NativeB = a.NativeVLAN, b.NativeVLAN
			f.Evidence = append(f.Evidence, a.Evidence[0], b.Evidence[0])
			f.Outcome, f.Summary = domain.Pass, "Observed native VLANs match."
			if f.NativeA != f.NativeB {
				f.Outcome, f.Severity, f.Summary = domain.Fail, "warning", "Native VLANs differ. Untagged traffic may enter different VLANs."
			}
		}
		findings = append(findings, f)
	}
	return findings, nil
}

// A counter epoch identifies one continuous period since the last reset or wrap.
// A nil count means the measurement was unavailable.
type Sample struct {
	At       time.Time `json:"at"`
	Epoch    uint64    `json:"epoch"`
	Errors   *uint64   `json:"errors,omitempty"`
	Drops    *uint64   `json:"drops,omitempty"`
	Octets   *uint64   `json:"octets,omitempty"`
	SpeedBPS uint64    `json:"speed_bps,omitempty"`
}
type PortEvidence struct {
	Device     string    `json:"device"`
	Interface  string    `json:"interface"`
	IntendedUp *bool     `json:"intended_up,omitempty"`
	Admin      string    `json:"admin,omitempty"`
	Oper       string    `json:"oper,omitempty"`
	StateAt    time.Time `json:"state_at"`
	Samples    []Sample  `json:"samples,omitempty"`
}
type Rates struct {
	Seconds         float64  `json:"seconds"`
	ErrorDelta      *uint64  `json:"error_delta,omitempty"`
	ErrorsPerSecond *float64 `json:"errors_per_second,omitempty"`
	DropsPerSecond  *float64 `json:"drops_per_second,omitempty"`
	IngressPercent  *float64 `json:"ingress_percent,omitempty"`
}

func delta(a, b *uint64) *uint64 {
	if a == nil || b == nil || *b < *a {
		return nil
	}
	v := *b - *a
	return &v
}
func perSecond(d *uint64, s float64) *float64 {
	if d == nil {
		return nil
	}
	v := float64(*d) / s
	return &v
}
func Measure(samples []Sample) Rates {
	if len(samples) != 2 {
		return Rates{}
	}
	a, b := samples[0], samples[1]
	elapsed := b.At.Sub(a.At)
	if a.At.IsZero() || elapsed < time.Second || elapsed > time.Hour || a.Epoch == 0 || a.Epoch != b.Epoch {
		return Rates{}
	}
	r := Rates{Seconds: elapsed.Seconds()}
	r.ErrorDelta = delta(a.Errors, b.Errors)
	r.ErrorsPerSecond = perSecond(r.ErrorDelta, r.Seconds)
	r.DropsPerSecond = perSecond(delta(a.Drops, b.Drops), r.Seconds)
	if octets := delta(a.Octets, b.Octets); octets != nil && a.SpeedBPS > 0 && a.SpeedBPS == b.SpeedBPS {
		percent := float64(*octets) * 800 / r.Seconds / float64(a.SpeedBPS)
		if percent <= 100 {
			r.IngressPercent = &percent
		}
	}
	return r
}

// Evidence references use the one-based position in the typed input records.
func EvaluatePort(p PortEvidence) ([]domain.Finding, Rates) {
	key := p.Device + ":" + p.Interface
	makeFinding := func(id, summary, next string) domain.Finding {
		return domain.Finding{ID: id + "/1/" + key, RuleID: id, RuleVersion: "1", Scope: "interface", Object: key, Outcome: domain.Unknown, Severity: "info", Summary: summary, Recommendation: next}
	}
	state := makeFinding("IF-001", "Expected use or observed interface state is unavailable.", "Verify port intent and both administrative and operational state.")
	if p.IntendedUp != nil && !*p.IntendedUp {
		state.Summary = "Outside policy scope. This port is not intended up."
	}
	if !p.StateAt.IsZero() && (p.Admin == "up" || p.Admin == "down") && (p.Oper == "up" || p.Oper == "down") {
		state.Evidence = []domain.EvidenceRef{{ObservationID: key + "/state", Line: 1}}
		if p.IntendedUp != nil && *p.IntendedUp {
			state.Outcome, state.Summary = domain.Pass, "The intended interface is administratively and operationally up."
			if p.Admin != "up" || p.Oper != "up" {
				state.Outcome, state.Severity, state.Summary = domain.Fail, "warning", "The intended-up interface is down. Its attached segment may lose service."
			}
		}
	}
	rate := makeFinding("IF-002", "Two comparable ingress error samples are required.", "Check continuity and repeat the timed sample. Inspect the peer and physical path if errors persist.")
	r := Measure(p.Samples)
	if r.ErrorDelta != nil {
		rate.Evidence = []domain.EvidenceRef{{ObservationID: key + "/samples", Line: 1}, {ObservationID: key + "/samples", Line: 2}}
		rate.Outcome, rate.Summary = domain.Pass, "No new ingress errors during the measured interval."
		if *r.ErrorDelta > 0 {
			rate.Outcome, rate.Severity, rate.Summary = domain.Fail, "warning", "Ingress errors accumulated during the sample. Check for recurring loss."
		}
	}
	return []domain.Finding{state, rate}, r
}
