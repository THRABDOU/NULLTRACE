package discovery

import (
	"context"
	"net"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
	"strconv"
	"testing"
	"time"
)

type testProbe struct{ calls int }

type probeFunc func(context.Context, domain.Scope, Target) (bool, error)

func (f probeFunc) Check(ctx context.Context, s domain.Scope, target Target) (bool, error) {
	return f(ctx, s, target)
}

func (p *testProbe) Check(_ context.Context, s domain.Scope, t Target) (bool, error) {
	if _, e := s.Authorize(t.Address); e != nil {
		return false, e
	}
	p.calls++
	return true, nil
}
func testLimits() jobs.Limits {
	return jobs.Limits{Workers: 1, Queue: 1, Rate: 20, Timeout: time.Second}
}
func TestPreviewScopeAndApproval(t *testing.T) {
	site := inventory.Site{Name: "synthetic", Scopes: []string{"192.0.2.0/29"}}
	p, e := Preview(site, []string{"192.0.2.0/29", "192.0.2.1"}, 22, testLimits())
	if e != nil || len(p.Targets) != 6 {
		t.Fatal(e, p)
	}
	probe := &testProbe{}
	for _, scope := range [][]string{{"198.51.100.1"}, {"192.0.2.0/28"}, {"neighbor.invalid"}, {"::ffff:192.0.2.1"}, {"192.0.2.1/29"}} {
		if _, e = Run(context.Background(), site, scope, 22, testLimits(), p.Approval, true, probe); e == nil {
			t.Fatal("unexpected scope accepted")
		}
	}
	if _, e = Run(context.Background(), site, p.Scope, 22, testLimits(), p.Approval, false, probe); e == nil {
		t.Fatal("missing authorization")
	}
	if _, e = Run(context.Background(), site, p.Scope, 23, testLimits(), p.Approval, true, probe); e == nil {
		t.Fatal("changed port accepted")
	}
	if probe.calls != 0 {
		t.Fatal("out-of-scope probe occurred")
	}
}
func TestLoopbackTCPAndHybridInventory(t *testing.T) {
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	_, portText, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	site := inventory.Site{Name: "loopback", Scopes: []string{"127.0.0.1"}}
	p, e := Preview(site, site.Scopes, uint16(port), testLimits())
	if e != nil {
		t.Fatal(e)
	}
	r, e := Run(context.Background(), site, p.Scope, uint16(port), testLimits(), p.Approval, true, TCP{})
	if e != nil || r.Checks[0].Status != "reachable" {
		t.Fatal(r, e)
	}
	merged, e := Merge(site, r)
	if e != nil || len(merged.Devices) != 1 || merged.Devices[0].Vendor != "unverified" {
		t.Fatal("vendor inferred", e)
	}
	r.Checks[0].Target.Address = "198.51.100.1"
	if _, e = Merge(site, r); e == nil {
		t.Fatal("tampered result adopted")
	}
	scope, _ := domain.NewScope([]string{"192.0.2.1"})
	if _, e = (TCP{}).Check(context.Background(), scope, Target{Address: "127.0.0.1", Port: uint16(port)}); e == nil {
		t.Fatal("probe transport bypassed scope")
	}
}
func TestCanceledDiscoveryUnknown(t *testing.T) {
	site := inventory.Site{Name: "synthetic", Scopes: []string{"192.0.2.1"}}
	p, _ := Preview(site, site.Scopes, 22, testLimits())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	probe := &testProbe{}
	r, e := Run(ctx, site, p.Scope, 22, testLimits(), p.Approval, true, probe)
	if e == nil || r.Status != "canceled" || r.Checks[0].Status != "unverified" || probe.calls != 0 {
		t.Fatal("canceled probe", r, e)
	}
}

func TestCancellationRetainsEarlierProbe(t *testing.T) {
	site := inventory.Site{Name: "synthetic", Scopes: []string{"192.0.2.0/29"}}
	p, _ := Preview(site, site.Scopes, 22, testLimits())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	fake := probeFunc(func(ctx context.Context, _ domain.Scope, _ Target) (bool, error) {
		calls++
		if calls == 1 {
			return true, nil
		}
		cancel()
		return false, ctx.Err()
	})
	r, e := Run(ctx, site, p.Scope, 22, testLimits(), p.Approval, true, fake)
	if e == nil || r.Status != "canceled" || r.Checks[0].Status != "reachable" || r.Checks[0].ObservedAt.IsZero() || calls != 2 {
		t.Fatal("completed probe lost", r, e)
	}
	for _, c := range r.Checks[1:] {
		if c.Status != "unverified" {
			t.Fatal("canceled evidence claimed a result")
		}
	}
}
func FuzzPreview(f *testing.F) {
	f.Add("192.0.2.1")
	f.Add("neighbor.invalid")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 256 {
			t.Skip()
		}
		site := inventory.Site{Name: "synthetic", Scopes: []string{"192.0.2.0/24"}}
		p, e := Preview(site, []string{s}, 22, testLimits())
		if e == nil {
			allowed, _ := domain.NewScope(site.Scopes)
			for _, target := range p.Targets {
				if _, e := allowed.Authorize(target.Address); e != nil {
					t.Fatal("scope escape")
				}
			}
			if len(p.Targets) > 256 {
				t.Fatal("scope limit")
			}
		}
	})
}
