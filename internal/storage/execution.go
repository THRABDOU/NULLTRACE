package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"net/netip"
	"nulltrace/internal/app"
	"nulltrace/internal/discovery"
	"nulltrace/internal/domain"
	"strings"
	"sync"
	"time"
)

var _ app.Executions = (*Store)(nil)

type lease struct {
	store     *Store
	conn      *sql.Conn
	id, site  string
	request   app.ExecutionRequest
	closeOnce sync.Once
	closeErr  error
}

func (l *lease) ID() string { return l.id }

// Hold a dedicated PostgreSQL session lock for the entire site operation. This
// conservatively prevents overlapping device sessions across CLI processes.
func (s *Store) lockSite(ctx context.Context, site string) (*sql.Conn, error) {
	if !ValidID(site) {
		return nil, app.ErrHistory
	}
	conn, e := s.db.Conn(ctx)
	if e != nil {
		return nil, app.ErrHistory
	}
	var locked bool
	if conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,7341))`, site).Scan(&locked) != nil {
		conn.Raw(func(any) error { return driver.ErrBadConn })
		conn.Close()
		return nil, app.ErrHistory
	}
	if !locked {
		conn.Close()
		return nil, app.ErrHistory
	}
	return conn, nil
}
func unlock(conn *sql.Conn, site string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, e := conn.ExecContext(ctx, `SELECT pg_advisory_unlock(hashtextextended($1,7341))`, site); e != nil {
		conn.Raw(func(any) error { return driver.ErrBadConn })
	}
	conn.Close()
}
func (s *Store) Recover(ctx context.Context, site string) error {
	ctx, cancel := bound(ctx)
	defer cancel()
	c, e := s.lockSite(ctx, site)
	if e != nil {
		return e
	}
	defer unlock(c, site)
	_, e = c.ExecContext(ctx, `UPDATE collection_jobs SET status='interrupted',finished_at=now() WHERE site_id=$1 AND status IN ('queued','running')`, site)
	if e != nil {
		return app.ErrHistory
	}
	return nil
}
func (s *Store) BeginExecution(ctx context.Context, site string, r app.ExecutionRequest) (app.ExecutionLease, error) {
	r.Scope = append([]string{}, r.Scope...)
	r.Targets = append([]app.ExecutionTarget{}, r.Targets...)
	if r.Kind == "audit" {
		if !ValidID(r.SourceJob) || len(r.Targets) != 0 {
			return nil, app.ErrHistory
		}
	} else if r.SourceJob != "" || (r.Kind != "collection" && r.Kind != "discovery") || len(r.Targets) == 0 || len(r.Targets) > 4096 || len(r.Approval) != 64 {
		return nil, app.ErrHistory
	}
	requested, e := domain.NewScope(r.Scope)
	if e != nil {
		return nil, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	conn, e := s.lockSite(ctx, site)
	if e != nil {
		return nil, e
	}
	success := false
	defer func() {
		if !success {
			unlock(conn, site)
		}
	}()
	var raw []byte
	if conn.QueryRowContext(ctx, `SELECT scopes FROM sites WHERE id=$1`, site).Scan(&raw) != nil {
		return nil, app.ErrHistory
	}
	var entries []string
	if json.Unmarshal(raw, &entries) != nil {
		return nil, app.ErrHistory
	}
	allowed, e := domain.NewScope(entries)
	if e != nil {
		return nil, app.ErrHistory
	}
	seen := map[string]bool{}
	for _, t := range r.Targets {
		a, e := allowed.Authorize(t.Address)
		if e != nil || t.Port == 0 || seen[a.String()] {
			return nil, app.ErrHistory
		}
		if _, e = requested.Authorize(t.Address); e != nil {
			return nil, app.ErrHistory
		}
		seen[a.String()] = true
		if r.Kind == "collection" {
			var address, vendor string
			var port int
			if conn.QueryRowContext(ctx, `SELECT host(address),port,vendor FROM devices WHERE site_id=$1 AND inventory_key=$2`, site, t.ID).Scan(&address, &port, &vendor) != nil || address != a.String() || port != int(t.Port) || vendor != "cisco-ios" {
				return nil, app.ErrHistory
			}
		}
	}
	// The full requested CIDR must fit the stored authorization, even if callers
	// try supplying only an in-scope subset of its targets.
	for _, entry := range r.Scope {
		p, e := netip.ParsePrefix(entry)
		if e != nil {
			a, _ := netip.ParseAddr(entry)
			p = netip.PrefixFrom(a, a.BitLen())
		}
		n := 1 << (p.Addr().BitLen() - p.Bits())
		for i, a := 0, p.Addr(); i < n; i, a = i+1, a.Next() {
			if _, e := allowed.Authorize(a.String()); e != nil {
				return nil, app.ErrHistory
			}
		}
	}
	tx, e := conn.BeginTx(ctx, nil)
	if e != nil {
		return nil, app.ErrHistory
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `UPDATE collection_jobs SET status='interrupted',finished_at=now() WHERE site_id=$1 AND status IN ('queued','running')`, site); e != nil {
		return nil, app.ErrHistory
	}
	id := app.UUID()
	source := "live_ssh"
	if r.Kind == "discovery" {
		source = "live_tcp"
	}
	b, _ := json.Marshal(r)
	if r.Kind == "audit" {
		if tx.QueryRowContext(ctx, `SELECT source_kind FROM collection_jobs WHERE site_id=$1 AND id=$2 AND report IS NOT NULL AND job_type IN ('legacy','collection') FOR SHARE`, site, r.SourceJob).Scan(&source) != nil {
			return nil, app.ErrHistory
		}
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO collection_jobs(id,site_id,status,created_at,source_kind,job_type,request,source_job) VALUES($1,$2,'queued',now(),$3,$4,$5,NULLIF($6,'')::uuid)`, id, site, source, r.Kind, b, r.SourceJob); e != nil {
		return nil, app.ErrHistory
	}
	if tx.Commit() != nil {
		return nil, app.ErrHistory
	}
	success = true
	return &lease{store: s, conn: conn, id: id, site: site, request: r}, nil
}
func (l *lease) Start(ctx context.Context) error {
	ctx, cancel := bound(ctx)
	defer cancel()
	result, e := l.conn.ExecContext(ctx, `UPDATE collection_jobs SET status='running',started_at=now() WHERE site_id=$1 AND id=$2 AND status='queued' AND NOT cancel_requested`, l.site, l.id)
	if e != nil {
		return app.ErrHistory
	}
	n, e := result.RowsAffected()
	if e != nil || n != 1 {
		return app.ErrHistory
	}
	return nil
}
func (l *lease) CancellationRequested(ctx context.Context) (bool, error) {
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	// Canceling a pgx query can discard its connection. Join this short bounded
	// query on normal watcher shutdown so the session lock survives finalization.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	var requested bool
	if l.conn.QueryRowContext(ctx, `SELECT cancel_requested FROM collection_jobs WHERE site_id=$1 AND id=$2`, l.site, l.id).Scan(&requested) != nil {
		return false, app.ErrHistory
	}
	return requested, nil
}
func (l *lease) FinishCollection(ctx context.Context, r app.Report) error {
	if l.request.Kind == "audit" {
		_, e := l.store.save(ctx, l.site, r, l.id, l.conn)
		return e
	}
	if l.request.Kind != "collection" || len(r.Devices) != len(l.request.Targets) {
		return app.ErrHistory
	}
	for i, d := range r.Devices {
		if d.ID != l.request.Targets[i].ID {
			return app.ErrHistory
		}
	}
	_, e := l.store.save(ctx, l.site, r, l.id, l.conn)
	return e
}
func (l *lease) FinishDiscovery(ctx context.Context, r discovery.Report) error {
	if l.request.Kind != "discovery" || r.SourceKind != "live_tcp" || r.Mode != "LIVE" || r.Plan.Approval != l.request.Approval || len(r.Checks) != len(l.request.Targets) {
		return app.ErrHistory
	}
	if r.Status != "completed" && r.Status != "partial" && r.Status != "canceled" {
		return app.ErrHistory
	}
	for i, c := range r.Checks {
		t := l.request.Targets[i]
		if t.Address != c.Target.Address || t.Port != c.Target.Port {
			return app.ErrHistory
		}
		if c.Status != "reachable" && c.Status != "unreachable_by_probe" && c.Status != "unverified" {
			return app.ErrHistory
		}
	}
	b, e := json.Marshal(r)
	if e != nil || len(b) > 4<<20 {
		return app.ErrHistory
	}
	for _, marker := range []string{"password", "secret", "community", "private key", "token"} {
		if strings.Contains(strings.ToLower(string(b)), marker) {
			return app.ErrHistory
		}
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	result, e := l.conn.ExecContext(ctx, `UPDATE collection_jobs SET status=CASE WHEN cancel_requested THEN 'canceled' ELSE $3 END,discovery=$4,finished_at=now() WHERE site_id=$1 AND id=$2 AND status='running'`, l.site, l.id, r.Status, b)
	if e != nil {
		return app.ErrHistory
	}
	n, e := result.RowsAffected()
	if e != nil || n != 1 {
		return app.ErrHistory
	}
	return nil
}
func (l *lease) Close() error {
	l.closeOnce.Do(func() { l.closeErr = l.close() })
	return l.closeErr
}
func (l *lease) close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, e := l.conn.ExecContext(ctx, `UPDATE collection_jobs SET status=CASE WHEN cancel_requested THEN 'canceled' ELSE 'interrupted' END,finished_at=now() WHERE site_id=$1 AND id=$2 AND status IN ('queued','running')`, l.site, l.id)
	unlock(l.conn, l.site)
	if e != nil {
		return app.ErrHistory
	}
	return nil
}
func (s *Store) RequestCancel(ctx context.Context, site, id string) error {
	if !ValidID(site) || !ValidID(id) {
		return app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	r, e := s.db.ExecContext(ctx, `UPDATE collection_jobs SET cancel_requested=true WHERE site_id=$1 AND id=$2 AND status IN ('queued','running')`, site, id)
	if e != nil {
		return app.ErrHistory
	}
	n, e := r.RowsAffected()
	if e != nil || n != 1 {
		return app.ErrHistory
	}
	return nil
}
func (s *Store) Execution(ctx context.Context, site, id string) (app.ExecutionState, error) {
	var v app.ExecutionState
	if !ValidID(site) || !ValidID(id) {
		return v, app.ErrHistory
	}
	ctx, cancel := bound(ctx)
	defer cancel()
	var raw, discoveryJSON []byte
	e := s.db.QueryRowContext(ctx, `SELECT id,site_id,job_type,status,created_at,started_at,finished_at,cancel_requested,request,discovery FROM collection_jobs WHERE site_id=$1 AND id=$2`, site, id).Scan(&v.ID, &v.SiteID, &v.Kind, &v.Status, &v.CreatedAt, &v.StartedAt, &v.FinishedAt, &v.CancelRequested, &raw, &discoveryJSON)
	if e != nil || json.Unmarshal(raw, &v.Request) != nil {
		return app.ExecutionState{}, app.ErrHistory
	}
	if len(discoveryJSON) > 0 {
		if json.Unmarshal(discoveryJSON, &v.Discovery) != nil {
			return app.ExecutionState{}, app.ErrHistory
		}
	}
	return v, nil
}
