package storage

import (
	"context"
	"nulltrace/internal/app"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearPGEnv(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(key), "PG") {
			// Setenv registers restoration. Even an empty value trips the guard.
			t.Setenv(key, "")
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestConnectionGuard(t *testing.T) {
	clearPGEnv(t)
	for _, dsn := range []string{"", "postgres://u:p@example.com/db?sslmode=disable", "postgres://u:p@127.0.0.1/db?sslmode=disable&host=example.com", "postgres://u@127.0.0.1/db?sslmode=disable", "postgres://u:p@127.0.0.1/db"} {
		if _, e := connection(dsn); e == nil {
			t.Fatal("accepted unsafe configuration")
		}
	}
	if !TestDatabaseURL("postgres://u:p@127.0.0.1/netdoctor_test?sslmode=disable") {
		t.Fatal("rejected dedicated test database")
	}
	if TestDatabaseURL("postgres://u:p@127.0.0.1/netdoctor_dev?sslmode=disable") {
		t.Fatal("accepted development database")
	}
}

func TestAmbientPGRejected(t *testing.T) {
	clearPGEnv(t)
	for _, key := range []string{"PGSERVICE", "PGROOT"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "unexpected")
			if _, e := connection("postgres://u:p@127.0.0.1/db?sslmode=disable"); e == nil {
				t.Fatalf("accepted ambient %s", key)
			}
		})
	}
}

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("NETDOCTOR_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("NETDOCTOR_TEST_DATABASE_URL unset; PostgreSQL integration NOT run")
	}
	if !TestDatabaseURL(dsn) {
		t.Fatal("requires numeric loopback URL and dedicated *_test database")
	}
	ctx := context.Background()
	if e := Migrate(ctx, dsn); e != nil {
		t.Fatal(e)
	}
	if e := Migrate(ctx, dsn); e != nil {
		t.Fatal("migration not idempotent", e)
	}
	db, e := Open(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { db.Close() }()
	r, e := app.RunOffline(ctx, "matching")
	if e != nil {
		t.Fatal(e)
	}
	v := inventory.Site{Name: "test-" + app.UUID(), Scopes: []string{"192.0.2.0/29"}}
	for i, d := range r.Devices {
		address := "192.0.2.1"
		if i == 1 {
			address = "192.0.2.2"
		}
		v.Devices = append(v.Devices, inventory.Device{ID: d.ID, Address: address, Port: 22, Vendor: "cisco-ios"})
	}
	site, e := db.ImportSite(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { cleanupSite(t, db, site) }()
	v.Name = "test-" + app.UUID()
	other, e := db.ImportSite(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { cleanupSite(t, db, other) }()
	job, e := db.Save(ctx, site, r)
	if e != nil {
		t.Fatal(e)
	}
	db.Close()
	db, e = Open(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	if j, e := db.Job(ctx, site, job); e != nil || j.Report.Assessment != domain.Pass {
		t.Fatal("restart persistence", e)
	}
	in, e := app.LoadIncident(filepath.Join("..", "..", "docs", "examples", "slow.json"))
	if e != nil {
		t.Fatal(e)
	}
	in.Job = job
	incident, _, e := db.Investigate(ctx, site, in)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Incident(ctx, other, incident); e == nil {
		t.Fatal("cross-site incident")
	}
	if saved, e := db.Incident(ctx, site, incident); e != nil || saved.Input.Job != job || *saved.Rates.IngressPercent != 60 {
		t.Fatal("incident persistence", e)
	}
	if _, e := db.Job(ctx, other, job); e == nil {
		t.Fatal("cross-site job read")
	}
	snaps, e := db.Snapshots(ctx, site, 100, 0)
	if e != nil || len(snaps) != len(r.Devices) {
		t.Fatal("snapshot persistence", e)
	}
	for _, s := range snaps {
		if s.Baseline != "" {
			t.Fatal("automatic baseline")
		}
	}
	a := snaps[0]
	if db.Baseline(ctx, other, a.ID, "wrong") == nil {
		t.Fatal("cross-site baseline")
	}
	if e = db.Baseline(ctx, site, a.ID, "approved"); e != nil {
		t.Fatal(e)
	}
	if db.DeleteJob(ctx, site, job) == nil {
		t.Fatal("deleted baseline")
	}
	if db.DeleteJob(ctx, other, job) == nil {
		t.Fatal("cross-site delete")
	}
	broken := r
	broken.Devices = append([]domain.Device{}, r.Devices...)
	broken.Devices[1].ID = "absent"
	broken.Devices[1].Trunks.DeviceID = "absent"
	broken.Devices[1].NeighborObservation.DeviceID = "absent"
	if _, e = db.Save(ctx, site, broken); e == nil {
		t.Fatal("missing device accepted")
	}
	var count int
	if db.db.QueryRowContext(ctx, `SELECT count(*) FROM collection_jobs WHERE site_id=$1`, site).Scan(&count) != nil || count != 1 {
		t.Fatal("failed transaction left job")
	}
	partial := r
	partial.Devices = append([]domain.Device{}, r.Devices...)
	partial.Devices[0].Trunks.Completeness = domain.Partial
	partial.Complete = false
	partial.Assessment = domain.Unknown
	partialJob, e := db.Save(ctx, site, partial)
	if e != nil {
		t.Fatal(e)
	}
	all, e := db.Snapshots(ctx, site, 100, 0)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, s := range all {
		if !s.Complete {
			found = true
			if db.Baseline(ctx, site, s.ID, "bad") == nil {
				t.Fatal("incomplete baseline")
			}
			if domain.CompareSnapshots(a, s).Comparable {
				t.Fatal("incomplete diff")
			}
		}
	}
	if !found {
		t.Fatal("missing partial snapshot")
	}
	if e = db.DeleteJob(ctx, site, partialJob); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Job(ctx, site, partialJob); e == nil {
		t.Fatal("delete not persisted")
	}
	changed := r
	changed.Devices = append([]domain.Device{}, r.Devices...)
	for i := range changed.Devices {
		changed.Devices[i].Interfaces = append([]domain.Interface{}, r.Devices[i].Interfaces...)
		changed.Devices[i].Interfaces[0].AllowedVLANs = []uint16{4094}
	}
	newJob, e := db.Save(ctx, site, changed)
	if e != nil {
		t.Fatal(e)
	}
	all, e = db.Snapshots(ctx, site, 100, 0)
	if e != nil {
		t.Fatal(e)
	}
	found = false
	for _, s := range all {
		if s.DeviceID == a.DeviceID && s.ID != a.ID {
			found = true
			diff := domain.CompareSnapshots(a, s)
			if !diff.Comparable || len(diff.Changes) == 0 {
				t.Fatal("stored semantic diff")
			}
			if e = db.Baseline(ctx, site, s.ID, "replacement"); e != nil {
				t.Fatal(e)
			}
		}
	}
	if !found {
		t.Fatal("replacement missing")
	}
	old, e := db.Snapshot(ctx, site, a.ID)
	if e != nil || old.Baseline != "" {
		t.Fatal("old baseline not cleared")
	}
	if e = db.DeleteJob(ctx, site, job); e != nil {
		t.Fatal("old baseline retention", e)
	}
	if _, e = db.Incident(ctx, site, incident); e == nil {
		t.Fatal("incident survived source deletion")
	}
	if _, e = db.Job(ctx, site, newJob); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Snapshot(ctx, other, a.ID); e == nil {
		t.Fatal("cross-site snapshot")
	}
}
