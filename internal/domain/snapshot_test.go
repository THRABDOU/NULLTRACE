package domain

import (
	"testing"
	"time"
)

func snapshotDevice() Device {
	return Device{ID: "a", Trunks: Observation{ID: "t", Completeness: Complete, SourceKind: "synthetic_fixture", ParserVersion: "v1", ObservedAt: time.Now()}, NeighborObservation: Observation{Completeness: Complete}, Interfaces: []Interface{{Name: "Gi1", Mode: "trunk", AllowedVLANs: []uint16{20, 10, 20}}}}
}
func TestSnapshots(t *testing.T) {
	d := snapshotDevice()
	a := NewSnapshot(d)
	d.Interfaces[0].AllowedVLANs = []uint16{10, 20}
	d.Trunks.ObservedAt = time.Now().Add(time.Hour)
	b := NewSnapshot(d)
	if a.Fingerprint != b.Fingerprint || len(CompareSnapshots(a, b).Changes) != 0 {
		t.Fatal("set order or time produced change")
	}
	d.Interfaces[0].AllowedVLANs = []uint16{20, 30}
	b = NewSnapshot(d)
	diff := CompareSnapshots(a, b)
	if !diff.Comparable || len(diff.Changes) != 1 || diff.Changes[0].AddedVLANs[0] != 30 || diff.Changes[0].RemovedVLANs[0] != 10 {
		t.Fatal(diff)
	}
	for _, change := range []func(*Snapshot){func(s *Snapshot) { s.Complete = false; s.Interfaces = nil }, func(s *Snapshot) { s.DeviceID = "b" }, func(s *Snapshot) { s.Schema = "v2" }, func(s *Snapshot) { s.SourceKind = "live_ssh" }, func(s *Snapshot) { s.ParserVersion = "v2" }} {
		c := b
		change(&c)
		r := CompareSnapshots(a, c)
		if r.Comparable || len(r.Changes) != 0 {
			t.Fatal("incompatible snapshot inferred changes")
		}
	}
	if d.Interfaces[0].AllowedVLANs[0] != 20 {
		t.Fatal("mutated input")
	}
}

func FuzzSnapshotSetOrder(f *testing.F) {
	f.Add([]byte{20, 10, 20})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 128 {
			t.Skip()
		}
		d := snapshotDevice()
		values := make([]uint16, len(data))
		for i, v := range data {
			values[i] = uint16(v) + 1
		}
		d.Interfaces[0].AllowedVLANs = values
		a := NewSnapshot(d)
		for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
			values[i], values[j] = values[j], values[i]
		}
		b := NewSnapshot(d)
		if a.Fingerprint != b.Fingerprint || len(CompareSnapshots(a, b).Changes) != 0 {
			t.Fatal("order affected semantic snapshot")
		}
	})
}
