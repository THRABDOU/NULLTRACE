package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"nulltrace/internal/discovery"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
)

type SiteInfo struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}
type JobInfo struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Source    string    `json:"source_kind"`
}
type Repository interface {
	History
	Executions
	Sites(context.Context, int, int) ([]SiteInfo, error)
	CreateSite(context.Context, inventory.Site) (string, error)
	Inventory(context.Context, string) (inventory.Site, error)
	AddDevice(context.Context, string, inventory.Device) error
	Jobs(context.Context, string, int, int) ([]JobInfo, error)
}
type Operation struct {
	Scope      []string `json:"scope,omitempty"`
	Port       uint16   `json:"port,omitempty"`
	Devices    []string `json:"devices,omitempty"`
	SourceJob  string   `json:"source_job,omitempty"`
	Approval   string   `json:"approval,omitempty"`
	Authorized bool     `json:"authorized,omitempty"`
}
type LiveAccess struct {
	Site, Approval string
	Collector      Collector
	Probe          discovery.Probe
}

var ErrApproval = errors.New("live operation unavailable or approval mismatch")
var ErrBusy = errors.New("operation could not be admitted")

// Operations owns background work independently of individual HTTP requests.
type Operations struct {
	repo     Repository
	access   LiveAccess
	root     context.Context
	cancel   context.CancelFunc
	slots    chan struct{}
	mu       sync.Mutex
	closed   bool
	liveUsed bool
	wg       sync.WaitGroup
}

func NewOperations(repo Repository, access LiveAccess) *Operations {
	ctx, cancel := context.WithCancel(context.Background())
	return &Operations{repo: repo, access: access, root: ctx, cancel: cancel, slots: make(chan struct{}, 2)}
}
func (o *Operations) Close() { o.mu.Lock(); o.closed = true; o.cancel(); o.mu.Unlock(); o.wg.Wait() }

type plan struct {
	request ExecutionRequest
	preview any
	run     func(context.Context, ExecutionLease)
}

func (o *Operations) prepare(ctx context.Context, id, kind string, in Operation) (plan, error) {
	site, e := o.repo.Inventory(ctx, id)
	if e != nil {
		return plan{}, ErrHistory
	}
	req := ExecutionRequest{Kind: kind, Scope: site.Scopes}
	limits := jobs.Limits{Workers: 4, Queue: 16, Rate: 4, Timeout: 2 * time.Second}
	switch kind {
	case "discovery":
		if len(in.Devices) > 0 || in.SourceJob != "" {
			return plan{}, inventory.ErrInvalid
		}
		if in.Port == 0 {
			in.Port = 22
		}
		p, e := discovery.Preview(site, in.Scope, in.Port, limits)
		if e != nil {
			return plan{}, inventory.ErrInvalid
		}
		req.Approval = p.Approval
		req.Scope = p.Scope
		for _, t := range p.Targets {
			req.Targets = append(req.Targets, ExecutionTarget{ID: t.InventoryID, Address: t.Address, Port: t.Port})
		}
		return plan{req, p, func(ctx context.Context, l ExecutionLease) {
			work, stop := WatchCancellation(ctx, l)
			r, _ := discovery.Run(work, site, p.Scope, in.Port, limits, in.Approval, in.Authorized, o.access.Probe)
			stop()
			if r.Mode != "" {
				_ = l.FinishDiscovery(context.Background(), r)
			}
		}}, nil
	case "collection":
		if len(in.Scope) > 0 || in.Port != 0 || in.SourceJob != "" {
			return plan{}, inventory.ErrInvalid
		}
		limits.Timeout = 30 * time.Second
		p, e := PreviewCollection(site, in.Devices, limits)
		if e != nil {
			return plan{}, inventory.ErrInvalid
		}
		req.Approval = p.Approval
		for _, key := range p.IDs {
			t, _, _ := site.Target(key)
			req.Targets = append(req.Targets, ExecutionTarget{ID: key, Address: t.Address, Port: t.Port})
		}
		return plan{req, p, func(ctx context.Context, l ExecutionLease) {
			service, _ := NewCollectionService(limits)
			work, stop := WatchCancellation(ctx, l)
			r, _ := service.Collect(work, p, in.Authorized, o.access.Collector)
			stop()
			if r.Mode != "" {
				_ = l.FinishCollection(context.Background(), r)
			}
		}}, nil
	case "audit":
		if len(in.Scope) > 0 || len(in.Devices) > 0 || in.Port != 0 || in.Approval != "" || in.Authorized || in.SourceJob == "" {
			return plan{}, inventory.ErrInvalid
		}
		source, e := o.repo.Job(ctx, id, in.SourceJob)
		if e != nil || source.SiteID != id || ValidateStoredReport(source.Report) != nil {
			return plan{}, ErrHistory
		}
		req.SourceJob = source.ID
		return plan{req, nil, func(ctx context.Context, l ExecutionLease) {
			work, stop := WatchCancellation(ctx, l)
			r, e := AuditSaved(work, source.Report)
			stop()
			if e == nil {
				_ = l.FinishCollection(context.Background(), r)
			}
		}}, nil
	}
	return plan{}, inventory.ErrInvalid
}
func (o *Operations) Submit(ctx context.Context, id, kind string, in Operation, preview bool) (any, error) {
	p, e := o.prepare(ctx, id, kind, in)
	if e != nil {
		return nil, e
	}
	if preview {
		return p.preview, nil
	}
	if kind != "audit" && (!in.Authorized || in.Approval == "" || id != o.access.Site || in.Approval != o.access.Approval || in.Approval != p.request.Approval || kind == "collection" && o.access.Collector == nil || kind == "discovery" && o.access.Probe == nil) {
		return nil, ErrApproval
	}
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return nil, ErrBusy
	}
	if kind != "audit" && o.liveUsed {
		o.mu.Unlock()
		return nil, ErrApproval
	}
	select {
	case o.slots <- struct{}{}:
	default:
		o.mu.Unlock()
		return nil, ErrBusy
	}
	o.wg.Add(1)
	if kind != "audit" {
		o.liveUsed = true
	}
	o.mu.Unlock()
	release := func() { <-o.slots; o.wg.Done() }
	lease, e := o.repo.BeginExecution(ctx, id, p.request)
	if e != nil {
		if kind != "audit" {
			o.mu.Lock()
			o.liveUsed = false
			o.mu.Unlock()
		}
		release()
		return nil, ErrBusy
	}
	jobID := lease.ID()
	go func() {
		defer release()
		defer lease.Close()
		job, cancel := context.WithTimeout(o.root, 10*time.Minute)
		defer cancel()
		if lease.Start(job) == nil {
			p.run(job, lease)
		}
	}()
	return map[string]string{"job_id": jobID, "site_id": id}, nil
}
