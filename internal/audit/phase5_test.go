package audit

import (
	"context"
	"nulltrace/internal/domain"
	"testing"
	"time"
)

func TestNativeVLAN(t *testing.T) {
	d, g := model([]uint16{1}, []uint16{1})
	d[0].Interfaces[0].NativeVLAN = 1
	for _, tc := range []struct {
		n    uint16
		want domain.Outcome
	}{{1, domain.Pass}, {30, domain.Fail}, {0, domain.Unknown}, {4095, domain.Unknown}} {
		d[1].Interfaces[0].NativeVLAN = tc.n
		f, e := EvaluateNative(context.Background(), d, g, nil)
		if e != nil || len(f) != 1 || f[0].Outcome != tc.want {
			t.Fatal(tc, f, e)
		}
	}
}
func TestInterfaceState(t *testing.T) {
	up, unused := true, false
	for _, tc := range []struct {
		intent      *bool
		admin, oper string
		want        domain.Outcome
	}{{&up, "up", "up", domain.Pass}, {&up, "up", "down", domain.Fail}, {&up, "down", "down", domain.Fail}, {nil, "up", "down", domain.Unknown}, {&unused, "down", "down", domain.Unknown}, {&up, "", "up", domain.Unknown}} {
		f, _ := EvaluatePort(PortEvidence{IntendedUp: tc.intent, Admin: tc.admin, Oper: tc.oper, StateAt: time.Unix(100, 0)})
		if f[0].Outcome != tc.want {
			t.Fatal(tc, f)
		}
	}
}
func count(n uint64) *uint64 { return &n }
func TestTimedRates(t *testing.T) {
	a := Sample{At: time.Unix(100, 0), Epoch: 1, Errors: count(5), Octets: count(0), SpeedBPS: 1000}
	b := Sample{At: time.Unix(110, 0), Epoch: 1, Errors: count(10), Octets: count(625), SpeedBPS: 1000}
	f, r := EvaluatePort(PortEvidence{Samples: []Sample{a, b}})
	if f[1].Outcome != domain.Fail || *r.ErrorsPerSecond != 0.5 || *r.IngressPercent != 50 || r.DropsPerSecond != nil {
		t.Fatal(f, r)
	}
	f, _ = EvaluatePort(PortEvidence{Samples: []Sample{a, {At: b.At, Epoch: 1, Errors: a.Errors}}})
	if f[1].Outcome != domain.Pass {
		t.Fatal(f)
	}
	for _, pair := range [][]Sample{{a}, {b, a}, {a, a}, {a, {At: b.At, Epoch: 2, Errors: b.Errors}}, {a, {At: b.At, Epoch: 1, Errors: count(1)}}, {a, {At: b.At, Epoch: 1}}, {a, {At: b.At.Add(time.Hour), Epoch: 1, Errors: b.Errors}}} {
		f, r = EvaluatePort(PortEvidence{Samples: pair})
		if f[1].Outcome != domain.Unknown || r.ErrorsPerSecond != nil {
			t.Fatal("invalid interval passed", pair)
		}
	}
	b.SpeedBPS = 2000
	if Measure([]Sample{a, b}).IngressPercent != nil {
		t.Fatal("speed changed")
	}
}
