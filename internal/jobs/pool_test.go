package jobs

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func tasks(n int) []Task {
	r := make([]Task, n)
	for i := range r {
		r[i] = Task{Key: string(rune('a' + i)), Index: i}
	}
	return r
}
func TestPoolLimitsAndRate(t *testing.T) {
	p, _ := New[int](Limits{Workers: 3, Queue: 2, Rate: 20, Timeout: time.Second})
	var active, peak atomic.Int32
	var mu sync.Mutex
	starts := []time.Time{}
	results, e := p.Run(context.Background(), tasks(8), func(ctx context.Context, task Task) (int, error) {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); n > old; old = peak.Load() {
			if peak.CompareAndSwap(old, n) {
				break
			}
		}
		mu.Lock()
		starts = append(starts, time.Now())
		mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(180 * time.Millisecond):
			return task.Index, nil
		}
	})
	if e != nil || len(results) != 8 || peak.Load() > 3 || peak.Load() < 2 {
		t.Fatal("concurrency", e, peak.Load())
	}
	if starts[len(starts)-1].Sub(starts[0]) < 300*time.Millisecond {
		t.Fatal("rate cap bypassed")
	}
	for i, r := range results {
		if r.Status != "completed" || r.Value != i {
			t.Fatal("lost ordered result")
		}
	}
}
func TestPoolCancellationAndBusy(t *testing.T) {
	p, _ := New[int](Limits{Workers: 2, Queue: 1, Rate: 20, Timeout: time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{}, 2)
	done := make(chan struct{})
	go func() {
		defer close(done)
		r, e := p.Run(ctx, tasks(10), func(ctx context.Context, _ Task) (int, error) {
			started <- struct{}{}
			<-ctx.Done()
			return 7, ctx.Err()
		})
		if e == nil || len(r) != 10 {
			t.Error("cancellation result missing")
		}
	}()
	<-started
	if _, e := p.Run(ctx, tasks(1), func(context.Context, Task) (int, error) { t.Error("overlap"); return 0, nil }); e == nil {
		t.Fatal("busy pool accepted batch")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancellation leaked workers")
	}
}
func TestPoolRejectsDuplicateAndDeadline(t *testing.T) {
	p, _ := New[int](Limits{Workers: 1, Queue: 1, Rate: 20, Timeout: 20 * time.Millisecond})
	if _, e := p.Run(context.Background(), []Task{{Key: "same"}, {Key: "same"}}, func(context.Context, Task) (int, error) { t.Fatal("duplicate invoked"); return 0, nil }); e == nil {
		t.Fatal("duplicate accepted")
	}
	r, e := p.Run(context.Background(), tasks(1), func(ctx context.Context, _ Task) (int, error) { <-ctx.Done(); return 0, ctx.Err() })
	if e != nil || r[0].Status != "failed" {
		t.Fatal("deadline ignored")
	}
	for _, l := range []Limits{{Workers: 9, Queue: 1, Rate: 1, Timeout: time.Second}, {Workers: 1, Queue: 33, Rate: 1, Timeout: time.Second}, {Workers: 1, Queue: 1, Rate: 21, Timeout: time.Second}} {
		if _, e := New[int](l); e == nil {
			t.Fatal("unbounded limits")
		}
	}
}
