package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"time"
)

// Snapshot keeps evidence separate from the configuration fingerprint.
type Snapshot struct {
	ID            string        `json:"id"`
	DeviceID      string        `json:"device_id"`
	Schema        string        `json:"schema"`
	SourceKind    string        `json:"source_kind"`
	ParserVersion string        `json:"parser_version"`
	ObservedAt    time.Time     `json:"observed_at"`
	Complete      bool          `json:"complete"`
	Fingerprint   string        `json:"fingerprint"`
	Interfaces    []Interface   `json:"interfaces"`
	Evidence      []Observation `json:"evidence"`
	Baseline      string        `json:"baseline,omitempty"`
}

func NewSnapshot(d Device) Snapshot {
	s := Snapshot{DeviceID: d.ID, Schema: "trunks-v1", SourceKind: d.Trunks.SourceKind, ParserVersion: d.Trunks.ParserVersion, ObservedAt: d.Trunks.ObservedAt.UTC(), Complete: d.Trunks.Completeness == Complete && d.NeighborObservation.Completeness == Complete, Evidence: []Observation{d.Trunks, d.NeighborObservation}, Interfaces: make([]Interface, 0, len(d.Interfaces))}
	s.Schema = "trunks-v2"
	for _, p := range d.Interfaces {
		if p.NativeVLAN == 0 {
			s.Schema = "trunks-v1"
		}
		p.AllowedVLANs = slices.Clone(p.AllowedVLANs)
		slices.Sort(p.AllowedVLANs)
		p.AllowedVLANs = slices.Compact(p.AllowedVLANs)
		p.Evidence = slices.Clone(p.Evidence)
		s.Interfaces = append(s.Interfaces, p)
	}
	slices.SortFunc(s.Interfaces, func(a, b Interface) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
	canonical := slices.Clone(s.Interfaces)
	for i := range canonical {
		canonical[i].Evidence = nil
	}
	b, _ := json.Marshal(canonical)
	sum := sha256.Sum256(b)
	s.Fingerprint = hex.EncodeToString(sum[:])
	return s
}

type InterfaceChange struct {
	Name         string     `json:"name"`
	Before       *Interface `json:"before"`
	After        *Interface `json:"after"`
	AddedVLANs   []uint16   `json:"added_vlans"`
	RemovedVLANs []uint16   `json:"removed_vlans"`
}
type SnapshotDiff struct {
	Comparable bool              `json:"comparable"`
	Reason     string            `json:"reason"`
	From       Snapshot          `json:"from"`
	To         Snapshot          `json:"to"`
	Changes    []InterfaceChange `json:"changes"`
}

func CompareSnapshots(a, b Snapshot) SnapshotDiff {
	r := SnapshotDiff{From: a, To: b, Changes: []InterfaceChange{}, Reason: "Detection times do not establish change time or causation."}
	if !a.Complete || !b.Complete || a.DeviceID != b.DeviceID || a.Schema != b.Schema || a.SourceKind != b.SourceKind || a.ParserVersion != b.ParserVersion {
		r.Reason = "UNKNOWN: incomplete evidence or incompatible identity, schema, source or parser capability"
		return r
	}
	r.Comparable = true
	old, next := map[string]Interface{}, map[string]Interface{}
	names := []string{}
	for _, p := range a.Interfaces {
		old[p.Name] = p
		names = append(names, p.Name)
	}
	for _, p := range b.Interfaces {
		next[p.Name] = p
		names = append(names, p.Name)
	}
	slices.Sort(names)
	names = slices.Compact(names)
	for _, n := range names {
		x, xok := old[n]
		y, yok := next[n]
		if xok && yok && x.Mode == y.Mode && x.NativeVLAN == y.NativeVLAN && slices.Equal(x.AllowedVLANs, y.AllowedVLANs) {
			continue
		}
		c := InterfaceChange{Name: n, AddedVLANs: []uint16{}, RemovedVLANs: []uint16{}}
		if xok {
			c.Before = &x
		}
		if yok {
			c.After = &y
		}
		for _, v := range y.AllowedVLANs {
			if !slices.Contains(x.AllowedVLANs, v) {
				c.AddedVLANs = append(c.AddedVLANs, v)
			}
		}
		for _, v := range x.AllowedVLANs {
			if !slices.Contains(y.AllowedVLANs, v) {
				c.RemovedVLANs = append(c.RemovedVLANs, v)
			}
		}
		r.Changes = append(r.Changes, c)
	}
	return r
}
