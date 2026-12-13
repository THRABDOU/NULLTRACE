package app

import (
	"context"
	"nulltrace/internal/discovery"
	"nulltrace/internal/domain"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeScenarioAndSnapshot(t *testing.T) {
	ctx := context.Background()
	a, e := RunOffline(ctx, "matching")
	if e != nil {
		t.Fatal(e)
	}
	b, e := RunOffline(ctx, "native-mismatch")
	if e != nil || b.Assessment != domain.Fail || b.Findings[0].Outcome != domain.Pass || b.Findings[1].NativeB != 30 {
		t.Fatal(e, b.Findings)
	}
	checkEvidence(t, b)
	old, next := domain.NewSnapshot(a.Devices[1]), domain.NewSnapshot(b.Devices[1])
	diff := domain.CompareSnapshots(old, next)
	if len(diff.Changes) != 1 || old.Fingerprint == next.Fingerprint {
		t.Fatal("native change omitted")
	}
	old.Schema = "trunks-v1"
	if domain.CompareSnapshots(old, next).Comparable {
		t.Fatal("compared incompatible schemas")
	}
}
func TestProbeVantage(t *testing.T) {
	ctx := context.Background()
	r, _ := RunOffline(ctx, "matching")
	in, e := LoadIncident(filepath.Join("..", "..", "docs", "examples", "connectivity.json"))
	if e != nil {
		t.Fatal(e)
	}
	// Controlled live-format double, no TCP or SSH connection.
	r.Mode = "LIVE"
	r.SourceKind = "live_ssh"
	for i := range r.Devices {
		r.Devices[i].Trunks.SourceKind = r.SourceKind
		r.Devices[i].NeighborObservation.SourceKind = r.SourceKind
	}
	j := SavedJob{SiteID: "lab", ID: "job", Report: r}
	in.Source = "operator"
	in.Job = j.ID
	in.ProbeJob = "check"
	probe := ExecutionState{SiteID: "other", ID: "check", Discovery: &discovery.Report{SourceKind: "live_tcp", Checks: []discovery.Check{{Target: discovery.Target{Address: in.Destination.String(), Port: 22}, Status: "reachable", ObservedAt: in.Start}}}}
	if _, e = Investigate(ctx, in, j, &probe); e == nil {
		t.Fatal("cross-site probe")
	}
	probe.SiteID = j.SiteID
	v, e := Investigate(ctx, in, j, &probe)
	if e != nil || v.Host == nil || len(v.Hypotheses[3].Contradicting) != 1 || len(v.Hypotheses[0].Supporting) == 0 {
		t.Fatal(e, v.Hypotheses)
	}
}

func TestIncidentScopeAndTime(t *testing.T) {
	ctx := context.Background()
	r, _ := RunOffline(ctx, "mismatch")
	in, e := LoadIncident(filepath.Join("..", "..", "docs", "examples", "connectivity.json"))
	if e != nil {
		t.Fatal(e)
	}
	in.Start = in.Start.Add(2 * time.Hour)
	v, e := Investigate(ctx, in, SavedJob{Report: r}, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, h := range v.Hypotheses {
		if len(h.Supporting) > 0 || len(h.Contradicting) > 0 {
			t.Fatal("stale evidence", h)
		}
	}
	in.Port.Device = "absent"
	if _, e = Investigate(ctx, in, SavedJob{Report: r}, nil); e == nil {
		t.Fatal("unknown device")
	}
}
func TestStrictIncident(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.json")
	for _, bad := range []string{`{"type":"a","TYPE":"b"}`, `{"port":{"admin":"up","admin":"down"}}`, `{"password":"sensitive"}`, `{}{}`, string(make([]byte, 65537))} {
		if os.WriteFile(path, []byte(bad), 0600) != nil {
			t.Fatal("write")
		}
		if _, e := LoadIncident(path); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
