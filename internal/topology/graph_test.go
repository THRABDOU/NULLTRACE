package topology

import (
	"reflect"
	"testing"

	"nulltrace/internal/domain"
)

func device(id, name string, neighbors ...domain.Neighbor) domain.Device {
	return domain.Device{ID: id, Name: name, Neighbors: neighbors, NeighborObservation: domain.Observation{ID: id + "/neighbors", Completeness: domain.Complete}}
}

func neighbor(local, remote, port, obs string) domain.Neighbor {
	return domain.Neighbor{LocalInterface: local, RemoteName: remote, RemoteInterface: port, Evidence: domain.EvidenceRef{ObservationID: obs, Line: 2}}
}

func TestGraphReconciliation(t *testing.T) {
	a := device("a", "A", neighbor("Gi1", "B", "Gi2", "a/neighbors"))
	b := device("b", "B", neighbor("Gi2", "A", "Gi1", "b/neighbors"))
	for _, tc := range []struct {
		name    string
		devices []domain.Device
		count   int
		status  domain.LinkStatus
	}{
		{"reciprocal", []domain.Device{a, b}, 1, domain.Confirmed},
		{"one sided", []domain.Device{a, device("b", "B")}, 1, domain.OneSided},
		{"unresolved", []domain.Device{a}, 1, domain.UnknownEndpoint},
		{"no observations", []domain.Device{device("a", "A"), device("b", "B")}, 0, ""},
		{"self link", []domain.Device{device("a", "A", neighbor("Gi1", "A", "Gi1", "a/neighbors"))}, 1, domain.Conflicting},
		{"same device ports", []domain.Device{device("a", "A", neighbor("Gi1", "A", "Gi2", "a/neighbors"), neighbor("Gi2", "A", "Gi1", "a/neighbors"))}, 1, domain.Conflicting},
		{"conflicting reverse", []domain.Device{a, device("b", "B", neighbor("Gi2", "A", "Gi3", "b/neighbors"))}, 2, domain.Conflicting},
		{"third party claim", []domain.Device{a, b, device("c", "C", neighbor("Gi3", "B", "Gi2", "c/neighbors"))}, 2, domain.Conflicting},
		{"duplicate name with competing claim", []domain.Device{a, b, device("other", "B")}, 2, domain.Conflicting},
		{"duplicate unresolved name", []domain.Device{a, device("b", "B"), device("other", "B")}, 1, domain.UnknownEndpoint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph := Build(tc.devices)
			if len(graph.Links) != tc.count {
				t.Fatalf("links=%d", len(graph.Links))
			}
			for _, link := range graph.Links {
				if link.Status != tc.status {
					t.Fatalf("status=%s link=%s", link.Status, link.ID)
				}
				if len(link.Evidence) == 0 {
					t.Fatal("link has no source evidence")
				}
			}
			reversed := append([]domain.Device{}, tc.devices...)
			for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
				reversed[i], reversed[j] = reversed[j], reversed[i]
			}
			if !reflect.DeepEqual(graph, Build(reversed)) {
				t.Fatal("graph depends on device ordering")
			}
		})
	}
}

func TestPartialNeighborObservationCannotConfirm(t *testing.T) {
	a := device("a", "A", neighbor("Gi1", "B", "Gi2", "a/neighbors"))
	b := device("b", "B", neighbor("Gi2", "A", "Gi1", "b/neighbors"))
	b.NeighborObservation.Completeness = domain.Partial
	graph := Build([]domain.Device{a, b})
	if len(graph.Links) != 1 || graph.Links[0].Status != domain.OneSided {
		t.Fatal("partial data confirmed a link")
	}
}

func TestMissingProvenanceCannotConfirm(t *testing.T) {
	a := device("a", "A", neighbor("Gi1", "B", "Gi2", "a/neighbors"))
	b := device("b", "B", neighbor("Gi2", "A", "Gi1", "wrong-observation"))
	graph := Build([]domain.Device{a, b})
	if len(graph.Links) != 1 || graph.Links[0].Status != domain.OneSided {
		t.Fatal("unreferenced neighbor confirmed a link")
	}
}
