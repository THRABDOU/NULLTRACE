package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// The worker signals readiness only after the real rate limiter admits a task.
// Report cancellation separately from admission and setup time.
func BenchmarkCancelBatch(b *testing.B) {
	for _, workers := range []int{1, 4} {
		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			pool, err := New[int](Limits{Workers: workers, Queue: 8, Rate: 20, Timeout: time.Second})
			if err != nil {
				b.Fatal(err)
			}
			batch := tasks(256)
			var total time.Duration
			for b.Loop() {
				ctx, cancel := context.WithCancel(b.Context())
				var active atomic.Int32
				var start time.Time
				results, err := pool.Run(ctx, batch, func(taskCtx context.Context, task Task) (int, error) {
					if active.Add(1) == int32(workers) {
						start = time.Now()
						cancel()
					}
					<-taskCtx.Done()
					return 0, taskCtx.Err()
				})
				elapsed := time.Since(start)
				cancel()
				if start.IsZero() || !errors.Is(err, context.Canceled) || len(results) != len(batch) {
					b.Fatal("batch did not cancel", err)
				}
				total += elapsed
				for _, r := range results {
					if r.Status != "canceled" {
						b.Fatal(r.Status)
					}
				}
			}
			b.ReportMetric(float64(total.Nanoseconds())/float64(b.N), "cancel-ns/op")
		})
	}
}

// A fixed delay models cooperative I/O without opening a network connection.
func BenchmarkSyntheticBatch(b *testing.B) {
	for _, workers := range []int{1, 4} {
		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			pool, err := New[int](Limits{Workers: workers, Queue: 8, Rate: 20, Timeout: time.Second})
			if err != nil {
				b.Fatal(err)
			}
			batch := tasks(8)
			for b.Loop() {
				results, err := pool.Run(b.Context(), batch, func(ctx context.Context, t Task) (int, error) {
					select {
					case <-ctx.Done():
						return 0, ctx.Err()
					case <-time.After(150 * time.Millisecond):
						return t.Index, nil
					}
				})
				if err != nil || len(results) != len(batch) {
					b.Fatal("incomplete batch", err)
				}
				for i, r := range results {
					if r.Status != "completed" || r.Value != i {
						b.Fatalf("task %d: %s", i, r.Status)
					}
				}
			}
		})
	}
}
