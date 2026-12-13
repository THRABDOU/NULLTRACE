package app

import (
	"context"
	"errors"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
	"sync/atomic"
	"testing"
	"time"
)

type fixtureCollector struct {
	report Report
	fail   string
	calls  atomic.Int32
}

func (*fixtureCollector) SourceKind() string { return "synthetic_fixture" }
func (c *fixtureCollector) Collect(ctx context.Context, _ inventory.Site, id string) (Collection, error) {
	c.calls.Add(1)
	if id == c.fail {
		return Collection{}, errors.New("synthetic failure")
	}
	for _, d := range c.report.Devices {
		if d.ID == id {
			return Collection{Mode: "OFFLINE", Status: "complete", Device: d}, nil
		}
	}
	return Collection{}, errors.New("unknown fixture")
}
func batchFixture(t *testing.T) (inventory.Site, *fixtureCollector, jobs.Limits) {
	t.Helper()
	r, e := RunOffline(context.Background(), "matching")
	if e != nil {
		t.Fatal(e)
	}
	site := inventory.Site{Name: "fixture", Scopes: []string{"192.0.2.0/29"}, Devices: []inventory.Device{{ID: "sw-a", Address: "192.0.2.1", Port: 22, Vendor: "cisco-ios", TopologyName: "SW-A"}, {ID: "sw-b", Address: "192.0.2.2", Port: 22, Vendor: "cisco-ios", TopologyName: "SW-B"}}}
	return site, &fixtureCollector{report: r}, jobs.Limits{Workers: 2, Queue: 1, Rate: 20, Timeout: time.Second}
}
func TestBatchTopologyPartialAndCanceled(t *testing.T) {
	site, c, l := batchFixture(t)
	p, _ := PreviewCollection(site, []string{"sw-a", "sw-b"}, l)
	service, _ := NewCollectionService(l)
	r, e := service.Collect(context.Background(), p, true, c)
	if e != nil || r.CollectionStatus != "complete" || r.Mode != "OFFLINE" || len(r.Graph.Links) != 1 || r.Graph.Links[0].Status != domain.Confirmed {
		t.Fatal(r, e)
	}
	if e = ValidateStoredReport(r); e != nil {
		t.Fatal(e)
	}
	c.fail = "sw-b"
	r, e = service.Collect(context.Background(), p, true, c)
	if e != nil || r.CollectionStatus != "partial" || r.Graph.Links[0].Status != domain.OneSided {
		t.Fatal("partial", r, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, e = service.Collect(ctx, p, true, c)
	if e == nil || r.CollectionStatus != "canceled" || len(r.Devices) != 2 {
		t.Fatal("canceled", r, e)
	}
	if e = ValidateStoredReport(r); e != nil {
		t.Fatal(e)
	}
}
func TestBatchDoesNotInferOrExpandIdentity(t *testing.T) {
	site, c, l := batchFixture(t)
	site.Devices[1].TopologyName = ""
	p, _ := PreviewCollection(site, []string{"sw-a", "sw-b"}, l)
	service, _ := NewCollectionService(l)
	r, e := service.Collect(context.Background(), p, true, c)
	if e != nil || len(r.Graph.Links) == 0 || c.calls.Load() != 2 {
		t.Fatal(e)
	}
	for _, link := range r.Graph.Links {
		if link.Status == domain.Confirmed {
			t.Fatal("inferred identity")
		}
	}
	p.Site.Devices[0].Address = "198.51.100.1"
	if _, e = service.Collect(context.Background(), p, true, c); e == nil || c.calls.Load() != 2 {
		t.Fatal("tampered plan reached transport")
	}
	site.Devices[0].Vendor = "unverified"
	if _, e = PreviewCollection(site, []string{"sw-a"}, l); e == nil {
		t.Fatal("unverified device accepted")
	}
}
