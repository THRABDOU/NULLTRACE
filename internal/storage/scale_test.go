package storage

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"nulltrace/internal/app"
	"nulltrace/internal/inventory"
)

// Run separately in a fresh test database so relation growth is meaningful.
func TestHistoryScale(t *testing.T) {
	if os.Getenv("NULLTRACE_SCALE_TEST") != "1" {
		t.Skip("opt in with NULLTRACE_SCALE_TEST=1")
	}
	dsn := os.Getenv("NETDOCTOR_TEST_DATABASE_URL")
	if !TestDatabaseURL(dsn) {
		t.Fatal("use a disposable loopback *_test database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	if err := Migrate(ctx, dsn); err != nil {
		t.Fatal(err)
	}
	db, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	site, err := db.ImportSite(ctx, inventory.Site{Name: "scale-" + app.UUID(), Scopes: []string{"192.0.2.0/29"}, Devices: []inventory.Device{
		{ID: "sw-a", Address: "192.0.2.1", Port: 22, Vendor: "cisco-ios"},
		{ID: "sw-b", Address: "192.0.2.2", Port: 22, Vendor: "cisco-ios"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupSite(t, db, site)
	r, err := app.RunOffline(ctx, "mismatch")
	if err != nil {
		t.Fatal(err)
	}
	size := func() int64 {
		var n int64
		if err := db.db.QueryRowContext(ctx, `SELECT sum(pg_total_relation_size(oid))::bigint FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind='r'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	baseline := size()
	median := func(read func()) time.Duration {
		read()
		var samples []time.Duration
		for range 11 {
			start := time.Now()
			read()
			samples = append(samples, time.Since(start))
		}
		slices.Sort(samples)
		return samples[len(samples)/2]
	}
	var elapsed time.Duration
	for i := 1; i <= 1000; i++ {
		start := time.Now()
		id, err := db.Save(ctx, site, r)
		elapsed += time.Since(start)
		if err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
		if i != 10 && i != 100 && i != 1000 {
			continue
		}
		for _, check := range []struct {
			query string
			want  int
		}{
			{"SELECT count(*) FROM collection_jobs WHERE site_id=$1", i},
			{"SELECT count(*) FROM snapshots WHERE site_id=$1", 2 * i},
		} {
			var n int
			if err := db.db.QueryRowContext(ctx, check.query, site).Scan(&n); err != nil || n != check.want {
				t.Fatalf("count %d want %d: %v", n, check.want, err)
			}
		}
		jobs := median(func() {
			rows, err := db.Jobs(ctx, site, 10, 0)
			if err != nil || len(rows) != 10 {
				t.Fatalf("jobs: %v", err)
			}
		})
		snapshots := median(func() {
			rows, err := db.Snapshots(ctx, site, 10, 0)
			if err != nil || len(rows) != 10 {
				t.Fatalf("snapshots: %v", err)
			}
		})
		report := median(func() {
			saved, err := db.Job(ctx, site, id)
			if err != nil || saved.ID != id || saved.Report.Assessment != r.Assessment || len(saved.Report.Findings) != len(r.Findings) {
				t.Fatalf("report: %v", err)
			}
		})
		t.Logf("jobs=%d snapshots=%d growth_bytes=%d save_total=%v jobs_page=%v snapshots_page=%v report=%v", i, 2*i, size()-baseline, elapsed, jobs, snapshots, report)
	}
}
