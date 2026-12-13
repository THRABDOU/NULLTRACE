// Package jobs runs bounded, cancelable work without retaining credentials.
package jobs

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Limits struct {
	Workers int           `json:"workers"`
	Queue   int           `json:"queue"`
	Rate    int           `json:"starts_per_second"`
	Timeout time.Duration `json:"task_timeout_ns"`
}

func (l Limits) Validate() error {
	if l.Workers < 1 || l.Workers > 8 || l.Queue < 1 || l.Queue > 32 || l.Rate < 1 || l.Rate > 20 || l.Timeout < time.Millisecond || l.Timeout > time.Minute {
		return errors.New("invalid worker limits")
	}
	return nil
}

type Task struct {
	Key   string
	Index int
}
type Result[T any] struct {
	Value      T
	Status     string
	StartedAt  time.Time
	FinishedAt time.Time
}
type Pool[T any] struct {
	limits Limits
	mu     sync.Mutex
	busy   bool
}

func New[T any](l Limits) (*Pool[T], error) {
	if e := l.Validate(); e != nil {
		return nil, e
	}
	return &Pool[T]{limits: l}, nil
}

// Run admits one batch per pool; unique keys prevent duplicate device sessions.
// Work must honor context. A fixed worker count and buffered queue bound resources.
func (p *Pool[T]) Run(ctx context.Context, tasks []Task, work func(context.Context, Task) (T, error)) ([]Result[T], error) {
	if len(tasks) == 0 || len(tasks) > 4096 || work == nil {
		return nil, errors.New("invalid job tasks")
	}
	seen := map[string]bool{}
	for _, t := range tasks {
		if t.Key == "" || seen[t.Key] {
			return nil, errors.New("duplicate or empty target")
		}
		seen[t.Key] = true
	}
	p.mu.Lock()
	if p.busy {
		p.mu.Unlock()
		return nil, errors.New("worker pool is busy")
	}
	p.busy = true
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.busy = false; p.mu.Unlock() }()
	results := make([]Result[T], len(tasks))
	for i := range results {
		results[i].Status = "canceled"
	}
	queue := make(chan int, p.limits.Queue)
	ticker := time.NewTicker(time.Second / time.Duration(p.limits.Rate))
	defer ticker.Stop()
	var wg sync.WaitGroup
	for worker := 0; worker < p.limits.Workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range queue {
				if ctx.Err() != nil {
					continue
				}
				select {
				case <-ctx.Done():
					continue
				case <-ticker.C:
				}
				if ctx.Err() != nil {
					continue
				}
				started := time.Now().UTC()
				taskCtx, cancel := context.WithTimeout(ctx, p.limits.Timeout)
				value, err := work(taskCtx, tasks[i])
				expired := taskCtx.Err()
				cancel()
				status := "completed"
				if err != nil || expired != nil {
					status = "failed"
				}
				if ctx.Err() != nil {
					status = "canceled"
				}
				results[i] = Result[T]{Value: value, Status: status, StartedAt: started, FinishedAt: time.Now().UTC()}
			}
		}()
	}
enqueue:
	for i := range tasks {
		select {
		case <-ctx.Done():
			break enqueue
		case queue <- i:
		}
	}
	close(queue)
	wg.Wait()
	return results, ctx.Err()
}
