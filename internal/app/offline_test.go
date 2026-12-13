package app

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"nulltrace/internal/domain"
)

func TestAcceptanceScenarios(t *testing.T) {
	tests := []struct {
		name       string
		outcome    domain.Outcome
		complete   bool
		links      int
		linkStatus domain.LinkStatus
	}{
		{"matching", domain.Pass, true, 1, domain.Confirmed},
		{"mismatch", domain.Fail, true, 1, domain.Confirmed},
		{"equivalent", domain.Pass, true, 1, domain.Confirmed},
		{"incomplete", domain.Unknown, false, 1, domain.Confirmed},
		{"unsupported", domain.Unknown, false, 1, domain.Confirmed},
		{"conflict", domain.Unknown, false, 2, domain.Conflicting},
		{"unknown-link", domain.Unknown, false, 1, domain.UnknownEndpoint},
		{"one-sided", domain.Unknown, false, 1, domain.OneSided},
		{"missing-neighbors", domain.Unknown, false, 0, ""},
		{"exception", domain.Excepted, true, 1, domain.Confirmed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := RunOffline(context.Background(), tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if r.Mode != "OFFLINE" || r.SourceKind != "synthetic_fixture" || len(r.Limitations) == 0 {
				t.Fatal("fixture provenance or limitations missing")
			}
			if r.Assessment != tt.outcome || r.Complete != tt.complete || len(r.Graph.Links) != tt.links {
				t.Fatalf("assessment=%s complete=%v links=%d", r.Assessment, r.Complete, len(r.Graph.Links))
			}
			if len(r.Graph.Nodes) != 2 || len(r.Findings) != 2*tt.links {
				t.Fatal("invented nodes or missing candidate evaluation")
			}
			for _, link := range r.Graph.Links {
				if link.Status != tt.linkStatus {
					t.Fatalf("link status %s", link.Status)
				}
			}
			for _, f := range r.Findings {
				if f.RuleID == "VLAN-002" {
					want := domain.Pass
					if !tt.complete {
						want = domain.Unknown
					}
					if f.Outcome != want {
						t.Fatal(f)
					}
					continue
				}
				if f.Outcome != tt.outcome || f.RuleID != "VLAN-001" || f.RuleVersion != "1" {
					t.Fatalf("wrong finding: %+v", f)
				}
				if tt.outcome == domain.Fail || tt.outcome == domain.Excepted {
					if !reflect.DeepEqual(f.OnlyA, []uint16{30}) || len(f.OnlyB) != 0 {
						t.Fatal("wrong VLAN difference; check allowed versus active/forwarding")
					}
				}
				if tt.outcome == domain.Pass && (len(f.OnlyA)+len(f.OnlyB) != 0 || f.Severity == "warning") {
					t.Fatal("compatible pair labeled faulty")
				}
				if tt.outcome == domain.Excepted && f.ExceptionReason == "" {
					t.Fatal("undocumented exception")
				}
			}
			checkEvidence(t, r)
			second, err := RunOffline(context.Background(), tt.name)
			if err != nil {
				t.Fatal(err)
			}
			a, _ := json.Marshal(r)
			b, _ := json.Marshal(second)
			if string(a) != string(b) {
				t.Fatal("output is nondeterministic")
			}
		})
	}
}

func checkEvidence(t *testing.T, r Report) {
	t.Helper()
	observations := make(map[string]domain.Observation)
	for _, d := range r.Devices {
		for _, o := range []domain.Observation{d.Trunks, d.NeighborObservation} {
			if o.SourceKind != "synthetic_fixture" || o.ParserVersion == "" || o.ObservedAt.IsZero() || o.DeviceID != d.ID {
				t.Fatal("lost observation provenance")
			}
			observations[o.ID] = o
		}
	}
	for _, f := range r.Findings {
		if len(f.Evidence) == 0 {
			t.Fatal("finding lacks evidence")
		}
		for _, ref := range f.Evidence {
			o, ok := observations[ref.ObservationID]
			if !ok {
				t.Fatal("dangling evidence reference")
			}
			data, err := fixtures.ReadFile("testdata/ciscoios/" + o.Source)
			if err != nil || ref.Line < 1 || ref.Line > len(strings.Split(string(data), "\n")) {
				t.Fatalf("bad source line: %+v", ref)
			}
		}
	}
}

func TestExceptionsAreExactAndNeverBypassPrerequisites(t *testing.T) {
	r, err := RunOffline(context.Background(), "mismatch")
	if err != nil {
		t.Fatal(err)
	}
	base := domain.Exception{RuleID: "VLAN-001", LinkID: r.Graph.Links[0].ID, OnlyA: []uint16{30}, OnlyB: []uint16{}, Reason: "Synthetic approved difference."}
	for _, change := range []func(*domain.Exception){
		func(e *domain.Exception) { e.LinkID = "different-link" }, func(e *domain.Exception) { e.RuleID = "different-rule" },
		func(e *domain.Exception) { e.OnlyA = []uint16{20} }, func(e *domain.Exception) { e.OnlyA = []uint16{}; e.OnlyB = []uint16{30} },
		func(e *domain.Exception) { e.Reason = " " },
	} {
		e := base
		change(&e)
		got, err := AuditOffline(context.Background(), r.Devices, []domain.Exception{e})
		if err != nil || got.Assessment != domain.Fail {
			t.Fatalf("nonmatching exception suppressed finding: %s %v", got.Assessment, err)
		}
	}
	r.Devices[1].Trunks.Completeness = domain.Partial
	got, err := AuditOffline(context.Background(), r.Devices, []domain.Exception{base})
	if err != nil || got.Assessment != domain.Unknown {
		t.Fatal("exception bypassed incomplete evidence")
	}
}

func TestUnknownScenarioAndCancellation(t *testing.T) {
	if _, err := RunOffline(context.Background(), "synthetic-secret"); err == nil || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatal("unsafe unknown-scenario error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RunOffline(ctx, "matching"); err != context.Canceled {
		t.Fatalf("cancellation: %v", err)
	}
	names, err := ScenarioNames()
	if err != nil || len(names) != 11 {
		t.Fatalf("scenario list: %v, %v", names, err)
	}
}

func TestUncoveredTrunkDoesNotImplyGlobalPass(t *testing.T) {
	r, err := RunOffline(context.Background(), "matching")
	if err != nil {
		t.Fatal(err)
	}
	extra := r.Devices[0].Interfaces[0]
	extra.Name = "GigabitEthernet1/0/2"
	r.Devices[0].Interfaces = append(r.Devices[0].Interfaces, extra)
	got, err := AuditOffline(context.Background(), r.Devices, nil)
	if err != nil || got.Assessment != domain.Unknown || got.Complete || len(got.Graph.Links) != 1 || got.Findings[0].Outcome != domain.Pass {
		t.Fatal("uncovered interface hidden or invented as a link")
	}
}

func TestOfflineRejectsUnlabeledEvidence(t *testing.T) {
	r, err := RunOffline(context.Background(), "matching")
	if err != nil {
		t.Fatal(err)
	}
	r.Devices[0].Trunks.SourceKind = "live"
	if _, err := AuditOffline(context.Background(), r.Devices, nil); err == nil {
		t.Fatal("live data relabeled synthetic")
	}
}
