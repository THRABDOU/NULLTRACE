package audit

import (
	"context"
	"reflect"
	"testing"

	"nulltrace/internal/domain"
)

func model(a, b []uint16) ([]domain.Device, domain.Graph) {
	devices := []domain.Device{}
	for i, id := range []string{"a", "b"} {
		set := a
		if i == 1 {
			set = b
		}
		devices = append(devices, domain.Device{
			ID: id, Trunks: domain.Observation{ID: id + "/trunks", Completeness: domain.Complete},
			NeighborObservation: domain.Observation{ID: id + "/neighbors", Completeness: domain.Complete},
			Interfaces:          []domain.Interface{{Name: "Gi1", Mode: "trunk", AllowedVLANs: set, Evidence: []domain.EvidenceRef{{ObservationID: id + "/trunks", Line: 2}, {ObservationID: id + "/trunks", Line: 5}}}},
		})
	}
	graph := domain.Graph{Links: []domain.Link{{ID: "a:Gi1--b:Gi1", A: domain.Endpoint{DeviceID: "a", Interface: "Gi1"}, B: domain.Endpoint{DeviceID: "b", Interface: "Gi1"}, Status: domain.Confirmed, Evidence: []domain.EvidenceRef{{ObservationID: "a/neighbors", Line: 2}, {ObservationID: "b/neighbors", Line: 2}}}}}
	return devices, graph
}

func TestVLAN001(t *testing.T) {
	for _, tc := range []struct {
		name               string
		a, b, onlyA, onlyB []uint16
		outcome            domain.Outcome
	}{
		{"equal", []uint16{10, 20}, []uint16{10, 20}, []uint16{}, []uint16{}, domain.Pass},
		{"both directions", []uint16{10, 30}, []uint16{10, 40}, []uint16{30}, []uint16{40}, domain.Fail},
		{"explicit none", []uint16{}, []uint16{}, []uint16{}, []uint16{}, domain.Pass},
		{"none differs", []uint16{}, []uint16{10}, []uint16{}, []uint16{10}, domain.Fail},
		{"missing set", nil, []uint16{10}, nil, nil, domain.Unknown},
		{"unsorted set", []uint16{20, 10}, []uint16{10, 20}, nil, nil, domain.Unknown},
		{"invalid VLAN", []uint16{4095}, []uint16{4095}, nil, nil, domain.Unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			devices, graph := model(tc.a, tc.b)
			got, err := EvaluateVLAN001(context.Background(), devices, graph, nil)
			if err != nil || len(got) != 1 {
				t.Fatalf("%v", err)
			}
			f := got[0]
			if f.Outcome != tc.outcome || !reflect.DeepEqual(f.OnlyA, tc.onlyA) || !reflect.DeepEqual(f.OnlyB, tc.onlyB) {
				t.Fatalf("unexpected finding: %+v", f)
			}
			if f.ID != "VLAN-001/1/a:Gi1--b:Gi1" || f.Scope != "link" || len(f.Evidence) == 0 {
				t.Fatal("unstable identity or missing evidence")
			}
		})
	}
}

func TestPrerequisitesAndCancellation(t *testing.T) {
	for _, change := range []func([]domain.Device, *domain.Graph){
		func(d []domain.Device, g *domain.Graph) { g.Links[0].Status = domain.OneSided },
		func(d []domain.Device, g *domain.Graph) { g.Links[0].Status = domain.Conflicting },
		func(d []domain.Device, g *domain.Graph) { d[0].Trunks.Completeness = domain.Unsupported },
		func(d []domain.Device, g *domain.Graph) { d[0].Interfaces[0].Mode = "unknown" },
		func(d []domain.Device, g *domain.Graph) { d[0].Interfaces[0].Evidence = nil },
		func(d []domain.Device, g *domain.Graph) { g.Links[0].B.Interface = "missing" },
		func(d []domain.Device, g *domain.Graph) { g.Links[0].B.DeviceID = "missing" },
		func(d []domain.Device, g *domain.Graph) { g.Links[0].Evidence = nil },
		func(d []domain.Device, g *domain.Graph) { d[0].Interfaces[0].Evidence[0].ObservationID = "wrong" },
	} {
		devices, graph := model([]uint16{10}, []uint16{10})
		change(devices, &graph)
		got, err := EvaluateVLAN001(context.Background(), devices, graph, nil)
		if err != nil || got[0].Outcome != domain.Unknown {
			t.Fatal("incomplete prerequisites passed")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	devices, graph := model([]uint16{10}, []uint16{10})
	if _, err := EvaluateVLAN001(ctx, devices, graph, nil); err != context.Canceled {
		t.Fatalf("cancel: %v", err)
	}
}

func TestCompiledRegistry(t *testing.T) {
	devices, graph := model([]uint16{10}, []uint16{10})
	got, err := Evaluate(context.Background(), devices, graph, nil)
	if err != nil || len(got) != 2 || got[0].RuleID != VLANRuleID || got[0].Outcome != domain.Pass || got[1].Outcome != domain.Unknown {
		t.Fatal("compiled rule registry did not evaluate VLAN-001")
	}
	graph.Links = append(graph.Links, graph.Links[0])
	if _, err := Evaluate(context.Background(), devices, graph, nil); err == nil {
		t.Fatal("duplicate finding identity accepted")
	}
}

func TestIndexedEvidencePreservesDuplicateOrder(t *testing.T) {
	devices, graph := model([]uint16{1}, []uint16{1})
	duplicate := devices[0]
	duplicate.Interfaces = append([]domain.Interface(nil), duplicate.Interfaces...)
	duplicate.Interfaces[0].AllowedVLANs = []uint16{2}
	duplicate.NeighborObservation.Completeness = domain.Missing
	devices = append(devices, duplicate)
	for _, want := range []domain.Outcome{domain.Pass, domain.Fail} {
		findings, err := Evaluate(t.Context(), devices, graph, nil)
		if err != nil || len(findings) != 2 || findings[0].Outcome != want {
			t.Fatalf("want %s, got %v (%v)", want, findings, err)
		}
		devices[0], devices[2] = devices[2], devices[0]
	}
}
