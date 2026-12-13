package app

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestExports(t *testing.T) {
	for _, scenario := range []string{"matching", "mismatch", "incomplete"} {
		r, e := RunOffline(context.Background(), scenario)
		if e != nil {
			t.Fatal(e)
		}
		r.Description = "<script>alert('x')</script>"
		for _, format := range []string{"json", "html"} {
			var b bytes.Buffer
			e = ExportReport(&b, format, SavedJob{Report: r})
			if e != nil {
				t.Fatal(e)
			}
			if !strings.Contains(b.String(), "synthetic_fixture") {
				t.Fatal("missing source")
			}
			if format == "json" && !json.Valid(b.Bytes()) {
				t.Fatal("invalid JSON")
			}
			if format == "html" && strings.Contains(b.String(), "<script>") {
				t.Fatal("unescaped markup")
			}
			if format == "html" {
				for _, part := range []string{"No ICMP ping", "Interface records", "show interfaces trunk", "show cdp neighbors", "&lt;script&gt;", "line 2"} {
					if !strings.Contains(b.String(), part) {
						t.Fatalf("%s missing %s", scenario, part)
					}
				}
				if scenario == "mismatch" && !strings.Contains(b.String(), "sw-a GigabitEthernet1/0/1 allows VLANs 30") {
					t.Fatal("missing directional evidence")
				}
			}
		}
		r.Description = "password=never-export"
		var b bytes.Buffer
		if ExportReport(&b, "json", SavedJob{Report: r}) == nil || b.Len() != 0 {
			t.Fatal("sensitive data exported")
		}
	}
}
func TestHistoryValidation(t *testing.T) {
	r, _ := RunOffline(context.Background(), "matching")
	r.Devices[0].Trunks.SourceKind = "live_ssh"
	if ValidateStoredReport(r) == nil {
		t.Fatal("mixed source")
	}
}

func TestAllScenarioExports(t *testing.T) {
	names, e := ScenarioNames()
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			r, e := RunOffline(context.Background(), name)
			if e != nil {
				t.Fatal(e)
			}
			if e = ValidateStoredReport(r); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestMissingLiveExport(t *testing.T) {
	r, _ := RunOffline(context.Background(), "matching")
	d := r.Devices[0]
	d.Trunks.SourceKind = "live_ssh"
	d.NeighborObservation.SourceKind = "live_ssh"
	d.NeighborObservation.Completeness = "missing"
	d.NeighborObservation.ObservedAt = time.Time{}
	live := CollectionReport(Collection{Status: "failed", Device: d})
	var b bytes.Buffer
	if e := ExportReport(&b, "html", SavedJob{Report: live}); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(b.String(), "live_ssh") || !strings.Contains(b.String(), "UNKNOWN") {
		t.Fatal("live collection mislabeled")
	}
}
