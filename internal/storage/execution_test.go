package storage

import (
	"context"
	"nulltrace/internal/app"
	"nulltrace/internal/discovery"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
	"os"
	"strings"
	"testing"
	"time"
)

func TestExecutionIntegration(t *testing.T) {
	dsn := os.Getenv("NETDOCTOR_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("NETDOCTOR_TEST_DATABASE_URL unset; execution integration NOT run")
	}
	if !TestDatabaseURL(dsn) {
		t.Fatal("dedicated test database required")
	}
	ctx := context.Background()
	if e := Migrate(ctx, dsn); e != nil {
		t.Fatal(e)
	}
	db, e := Open(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	site := inventory.Site{Name: "exec-" + app.UUID(), Scopes: []string{"192.0.2.0/29"}, Devices: []inventory.Device{{ID: "sw-a", Address: "192.0.2.1", Port: 22, Vendor: "cisco-ios"}, {ID: "sw-b", Address: "192.0.2.2", Port: 22, Vendor: "cisco-ios"}}}
	siteID, e := db.ImportSite(ctx, site)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { cleanupSite(t, db, siteID) }()
	request := app.ExecutionRequest{Kind: "collection", Scope: site.Scopes, Approval: strings.Repeat("a", 64), Targets: []app.ExecutionTarget{{ID: "sw-a", Address: "192.0.2.1", Port: 22}, {ID: "sw-b", Address: "192.0.2.2", Port: 22}}}
	leaseValue, e := db.BeginExecution(ctx, siteID, request)
	if e != nil {
		t.Fatal(e)
	}
	l := leaseValue.(*lease)
	defer l.Close()
	if v, e := db.Execution(ctx, siteID, l.ID()); e != nil || v.Status != "queued" {
		t.Fatal("queue", v, e)
	}
	if _, e = db.BeginExecution(ctx, siteID, request); e == nil {
		t.Fatal("overlapping site run")
	}
	if db.Recover(ctx, siteID) == nil {
		t.Fatal("recovered active owner")
	}
	if db.DeleteJob(ctx, siteID, l.ID()) == nil {
		t.Fatal("deleted active job")
	}
	if e = l.Start(ctx); e != nil {
		t.Fatal(e)
	}
	other := app.UUID()
	if db.RequestCancel(ctx, other, l.ID()) == nil {
		t.Fatal("cross-site cancel")
	}
	if _, e = db.Execution(ctx, other, l.ID()); e == nil {
		t.Fatal("cross-site state")
	}
	watch, stop := app.WatchCancellation(ctx, l)
	if e = db.RequestCancel(ctx, siteID, l.ID()); e != nil {
		t.Fatal(e)
	}
	select {
	case <-watch.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("cancel watcher ignored request")
	}
	stop()
	r, _ := app.RunOffline(ctx, "matching")
	r.Mode = "LIVE"
	r.SourceKind = "live_ssh"
	r.Description = "Synthetic execution test double; no device contacted"
	r.CollectionStatus = "canceled"
	for i := range r.Devices {
		r.Devices[i].Trunks.SourceKind = "live_ssh"
		r.Devices[i].NeighborObservation.SourceKind = "live_ssh"
	}
	// Fail after the first collection is written, proving terminal status and all
	// child rows roll back atomically with a failed second device lookup.
	if _, e = db.db.ExecContext(ctx, `UPDATE devices SET inventory_key='temporarily-absent' WHERE site_id=$1 AND inventory_key='sw-b'`, siteID); e != nil {
		t.Fatal(e)
	}
	if l.FinishCollection(ctx, r) == nil {
		t.Fatal("failed transaction accepted")
	}
	var n int
	if db.db.QueryRowContext(ctx, `SELECT count(*) FROM collections WHERE job_id=$1`, l.ID()).Scan(&n) != nil || n != 0 {
		t.Fatal("partial children persisted")
	}
	if v, e := db.Execution(ctx, siteID, l.ID()); e != nil || v.Status != "running" {
		t.Fatal("terminal status escaped rollback", e)
	}
	if _, e = db.db.ExecContext(ctx, `UPDATE devices SET inventory_key='sw-b' WHERE site_id=$1 AND inventory_key='temporarily-absent'`, siteID); e != nil {
		t.Fatal(e)
	}
	if e = l.FinishCollection(ctx, r); e != nil {
		t.Fatal(e)
	}
	if e = l.Close(); e != nil {
		t.Fatal(e)
	}
	if v, e := db.Execution(ctx, siteID, l.ID()); e != nil || v.Status != "canceled" || v.FinishedAt == nil {
		t.Fatal("canceled terminal state", e)
	}
	if _, e = db.Job(ctx, siteID, l.ID()); e != nil {
		t.Fatal("report not linked to execution", e)
	}
	abandoned, e := db.BeginExecution(ctx, siteID, request)
	if e != nil {
		t.Fatal(e)
	}
	if e = abandoned.Start(ctx); e != nil {
		t.Fatal(e)
	}
	// Release the session without graceful finalization to model process loss.
	rawLease := abandoned.(*lease)
	unlock(rawLease.conn, siteID)
	if e = db.Recover(ctx, siteID); e != nil {
		t.Fatal(e)
	}
	if v, e := db.Execution(ctx, siteID, abandoned.ID()); e != nil || v.Status != "interrupted" {
		t.Fatal("restart reconciliation", e)
	}
	plan, e := discovery.Preview(site, []string{"192.0.2.1"}, 22, jobs.Limits{Workers: 1, Queue: 1, Rate: 1, Timeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	dr := app.ExecutionRequest{Kind: "discovery", Scope: plan.Scope, Approval: plan.Approval, Targets: []app.ExecutionTarget{{Address: "192.0.2.1", Port: 22}}}
	dl, e := db.BeginExecution(ctx, siteID, dr)
	if e != nil {
		t.Fatal(e)
	}
	defer dl.Close()
	if e = dl.Start(ctx); e != nil {
		t.Fatal(e)
	}
	watchDiscovery, stopDiscovery := app.WatchCancellation(ctx, dl)
	// Exercise normal watcher shutdown at the same time as its periodic query.
	select {
	case <-watchDiscovery.Done():
		t.Fatal("unexpected cancel")
	case <-time.After(250 * time.Millisecond):
	}
	stopDiscovery()
	discoveryReport := discovery.Report{Mode: "LIVE", SourceKind: "live_tcp", Plan: plan, Status: "partial", Checks: []discovery.Check{{Target: plan.Targets[0], Status: "unreachable_by_probe", ObservedAt: time.Now().UTC()}}, Limitations: []string{"Synthetic database test; no probe was performed."}}
	if e = dl.FinishDiscovery(ctx, discoveryReport); e != nil {
		t.Fatal(e)
	}
	if v, e := db.Execution(ctx, siteID, dl.ID()); e != nil || v.Discovery == nil || v.Status != "partial" {
		t.Fatal("discovery persistence", e)
	}
}

func cleanupSite(t *testing.T, db *Store, id string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, e := db.db.BeginTx(ctx, nil)
	if e != nil {
		t.Error("test cleanup could not start")
		return
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `DELETE FROM collection_jobs WHERE site_id=$1`, id); e != nil {
		t.Error("test job cleanup failed")
		return
	}
	if _, e = tx.ExecContext(ctx, `DELETE FROM sites WHERE id=$1`, id); e != nil {
		t.Error("test site cleanup failed")
		return
	}
	if tx.Commit() != nil {
		t.Error("test cleanup commit failed")
	}
}
