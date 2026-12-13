package app

import (
	"context"
	"nulltrace/internal/discovery"
	"time"
)

type ExecutionTarget struct {
	ID      string `json:"id,omitempty"`
	Address string `json:"address"`
	Port    uint16 `json:"port"`
}
type ExecutionRequest struct {
	SourceJob string            `json:"source_job,omitempty"`
	Kind      string            `json:"kind"`
	Scope     []string          `json:"scope"`
	Targets   []ExecutionTarget `json:"targets"`
	Approval  string            `json:"approval"`
}
type ExecutionState struct {
	ID              string            `json:"id"`
	SiteID          string            `json:"site_id"`
	Kind            string            `json:"kind"`
	Status          string            `json:"status"`
	CreatedAt       time.Time         `json:"created_at"`
	StartedAt       *time.Time        `json:"started_at"`
	FinishedAt      *time.Time        `json:"finished_at"`
	CancelRequested bool              `json:"cancel_requested"`
	Request         ExecutionRequest  `json:"request"`
	Discovery       *discovery.Report `json:"discovery,omitempty"`
}
type ExecutionLease interface {
	ID() string
	Start(context.Context) error
	CancellationRequested(context.Context) (bool, error)
	FinishCollection(context.Context, Report) error
	FinishDiscovery(context.Context, discovery.Report) error
	Close() error
}
type Executions interface {
	BeginExecution(context.Context, string, ExecutionRequest) (ExecutionLease, error)
	Execution(context.Context, string, string) (ExecutionState, error)
	RequestCancel(context.Context, string, string) error
	Recover(context.Context, string) error
}

// WatchCancellation provides the same persistent cancellation path for CLI/API.
// Stop must be called to join the watcher before closing its execution lease.
func WatchCancellation(ctx context.Context, lease ExecutionLease) (context.Context, func()) {
	child, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-child.Done():
				return
			case <-ticker.C:
				requested, e := lease.CancellationRequested(child)
				if e != nil || requested {
					cancel()
					return
				}
			}
		}
	}()
	return child, func() { cancel(); <-done }
}
