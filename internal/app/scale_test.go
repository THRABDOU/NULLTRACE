package app

import (
	"fmt"
	"strings"
	"testing"

	"nulltrace/internal/adapters/ciscoios"
	"nulltrace/internal/domain"
)

// Each synthetic switch reports exactly one reciprocal neighbor. Keep parsing
// outside the timed audit so the measured cost is graph building and rules.
func scaleInventory(t testing.TB, count int) []domain.Device {
	t.Helper()
	read := func(file string) string {
		raw, err := fixtures.ReadFile("testdata/ciscoios/" + file)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	trunk, neighbor := read("trunk-a.txt"), read("neighbors-a.txt")
	devices := make([]domain.Device, count)
	for i := range devices {
		id := fmt.Sprintf("SW-%04d", i)
		obs := func(suffix string) domain.Observation {
			return domain.Observation{ID: id + "/" + suffix, DeviceID: id, SourceKind: "synthetic_fixture", Completeness: domain.Complete}
		}
		d := domain.Device{ID: id, Name: id}
		d.Trunks, d.Interfaces = ciscoios.ParseTrunks(trunk, obs("trunks"))
		// Flipping the low bit pairs 0 with 1, 2 with 3, and so on.
		raw := strings.Replace(neighbor, "SW-B   ", fmt.Sprintf("SW-%04d", i^1), 1)
		d.NeighborObservation, d.Neighbors = ciscoios.ParseNeighbors(raw, obs("neighbors"))
		devices[i] = d
	}
	return devices
}

func checkScaleAudit(t testing.TB, devices []domain.Device) {
	t.Helper()
	r, err := AuditOffline(t.Context(), devices, nil)
	if err != nil || !r.Complete || r.Assessment != domain.Pass || len(r.Graph.Links) != len(devices)/2 || len(r.Findings) != len(devices) {
		t.Fatalf("devices=%d links=%d findings=%d assessment=%s complete=%t err=%v", len(devices), len(r.Graph.Links), len(r.Findings), r.Assessment, r.Complete, err)
	}
}

func TestScaleInventory(t *testing.T) { checkScaleAudit(t, scaleInventory(t, 32)) }

func BenchmarkOfflineAudit(b *testing.B) {
	for _, count := range []int{16, 64, 256, 1024} {
		b.Run(fmt.Sprintf("devices=%d", count), func(b *testing.B) {
			devices := scaleInventory(b, count)
			checkScaleAudit(b, devices)
			b.ReportAllocs()
			for b.Loop() {
				checkScaleAudit(b, devices)
			}
			b.ReportMetric(float64(count)*float64(b.N)/b.Elapsed().Seconds(), "devices/s")
		})
	}
}

// Use the same embedded inputs as the offline report, with no fixture I/O in the timer.
func BenchmarkParseSwitch(b *testing.B) {
	read := func(name string) string {
		data, err := fixtures.ReadFile("testdata/ciscoios/" + name)
		if err != nil {
			b.Fatal(err)
		}
		return string(data)
	}
	trunks, neighbors := read("trunk-a.txt"), read("neighbors-a.txt")
	obs := domain.Observation{ID: "synthetic", SourceKind: "synthetic_fixture", Completeness: domain.Complete}
	b.SetBytes(int64(len(trunks) + len(neighbors)))
	b.ReportAllocs()
	for b.Loop() {
		a, ports := ciscoios.ParseTrunks(trunks, obs)
		n, peers := ciscoios.ParseNeighbors(neighbors, obs)
		if a.Completeness != domain.Complete || n.Completeness != domain.Complete || len(ports) != 1 || len(peers) != 1 {
			b.Fatal("unexpected parsed evidence")
		}
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "switches/s")
}

func scaleRing(t testing.TB, count int, partial bool) []domain.Device {
	devices := scaleInventory(t, count)
	for i := range devices {
		d := &devices[i]
		second := d.Interfaces[0]
		second.Name = "GigabitEthernet1/0/2"
		d.Interfaces = append(d.Interfaces, second)
		left, right := d.Neighbors[0], d.Neighbors[0]
		left.RemoteName = devices[(i+count-1)%count].Name
		left.RemoteInterface = second.Name
		right.LocalInterface = second.Name
		right.RemoteName = devices[(i+1)%count].Name
		d.Neighbors = []domain.Neighbor{left, right}
		if partial && i%8 == 0 {
			d.Trunks.Completeness = domain.Partial
			d.Interfaces = nil
		}
	}
	return devices
}

func checkRing(t testing.TB, devices []domain.Device, partial bool) {
	t.Helper()
	r, err := AuditOffline(t.Context(), devices, nil)
	expected := domain.Pass
	unknown := 0
	if partial {
		expected = domain.Unknown
		unknown = len(devices) / 2
	}
	if err != nil || len(r.Graph.Links) != len(devices) || len(r.Findings) != 2*len(devices) || r.Complete == partial || r.Assessment != expected {
		t.Fatalf("ring links=%d results=%d assessment=%s complete=%t err=%v", len(r.Graph.Links), len(r.Findings), r.Assessment, r.Complete, err)
	}
	for _, f := range r.Findings {
		if f.Outcome == domain.Unknown {
			unknown--
		} else if f.Outcome != domain.Pass {
			t.Fatal(f.Outcome)
		}
	}
	if unknown != 0 {
		t.Fatal("unexpected unknown count")
	}
}
func TestScaleRing(t *testing.T) {
	for _, partial := range []bool{false, true} {
		checkRing(t, scaleRing(t, 32, partial), partial)
	}
}
func BenchmarkRingAudit(b *testing.B) {
	for _, partial := range []bool{false, true} {
		b.Run(fmt.Sprintf("partial=%t", partial), func(b *testing.B) {
			devices := scaleRing(b, 1024, partial)
			for b.Loop() {
				checkRing(b, devices, partial)
			}
		})
	}
}
