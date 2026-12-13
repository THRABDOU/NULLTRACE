// Package topology reconciles observations without discovering or contacting
// anything. Inventory names must be unique and explicitly supplied by the caller.
package topology

import (
	"sort"

	"nulltrace/internal/domain"
)

// Build creates one stable candidate per unordered endpoint pair. Confirmation
// needs reciprocal observations and unambiguous endpoint ownership. Any competing
// claim at either endpoint invalidates confirmation, including a one-sided claim.
func Build(devices []domain.Device) domain.Graph {
	names := make(map[string]string)
	graph := domain.Graph{Nodes: []string{}, Links: []domain.Link{}}
	for _, d := range devices {
		graph.Nodes = append(graph.Nodes, d.ID)
		if _, exists := names[d.Name]; exists {
			names[d.Name] = ""
		} else {
			names[d.Name] = d.ID
		}
	}
	type candidate struct {
		link             domain.Link
		forward, reverse bool
	}
	candidates := make(map[string]*candidate)
	peers := make(map[string]map[string]bool)
	addPeer := func(a, b string) {
		if peers[a] == nil {
			peers[a] = make(map[string]bool)
		}
		peers[a][b] = true
	}
	for _, d := range devices {
		if d.NeighborObservation.Completeness != domain.Complete {
			continue
		}
		for _, n := range d.Neighbors {
			if n.Evidence.ObservationID == "" || n.Evidence.ObservationID != d.NeighborObservation.ID || n.Evidence.Line < 1 {
				continue
			}
			a := domain.Endpoint{DeviceID: d.ID, Interface: n.LocalInterface}
			b := domain.Endpoint{DeviceID: names[n.RemoteName], Interface: n.RemoteInterface}
			if b.DeviceID == "" {
				b.ObservedName = n.RemoteName
			}
			forward := a.Key() < b.Key()
			if !forward {
				a, b = b, a
			}
			id := a.Key() + "--" + b.Key()
			c := candidates[id]
			if c == nil {
				c = &candidate{link: domain.Link{ID: id, A: a, B: b, Evidence: []domain.EvidenceRef{}}}
				candidates[id] = c
			}
			if forward {
				c.forward = true
			} else {
				c.reverse = true
			}
			c.link.Evidence = append(c.link.Evidence, n.Evidence)
			addPeer(a.Key(), b.Key())
			addPeer(b.Key(), a.Key())
		}
	}
	for _, c := range candidates {
		link := c.link
		switch {
		case len(peers[link.A.Key()]) > 1 || len(peers[link.B.Key()]) > 1 || (link.A.DeviceID != "" && link.A.DeviceID == link.B.DeviceID):
			link.Status = domain.Conflicting
		case link.A.DeviceID == "" || link.B.DeviceID == "":
			link.Status = domain.UnknownEndpoint
		case c.forward && c.reverse:
			link.Status = domain.Confirmed
		default:
			link.Status = domain.OneSided
		}
		sort.Slice(link.Evidence, func(i, j int) bool {
			a, b := link.Evidence[i], link.Evidence[j]
			if a.ObservationID == b.ObservationID {
				return a.Line < b.Line
			}
			return a.ObservationID < b.ObservationID
		})
		graph.Links = append(graph.Links, link)
	}
	sort.Strings(graph.Nodes)
	sort.Slice(graph.Links, func(i, j int) bool { return graph.Links[i].ID < graph.Links[j].ID })
	return graph
}
