//go:build dashboard

package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nulltrace/internal/api"
	"nulltrace/internal/app"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
)

// TestConnectedDashboard exercises the embedded production bundle with a real
// repository. Opt in separately from the database-only suite, which needs no Node.
func TestConnectedDashboard(t *testing.T) {
	if os.Getenv("NULLTRACE_BROWSER_TEST") != "1" {
		t.Skip("set NULLTRACE_BROWSER_TEST=1 for connected browser checks")
	}
	dsn := os.Getenv("NETDOCTOR_TEST_DATABASE_URL")
	if !TestDatabaseURL(dsn) {
		t.Fatal("a dedicated loopback *_test database is required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	if err := Migrate(ctx, dsn); err != nil {
		t.Fatal(err)
	}
	db, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	site, err := db.ImportSite(ctx, inventory.Site{Name: "timeline-" + app.UUID(), Scopes: []string{"192.0.2.0/29"}, Devices: []inventory.Device{
		{ID: "sw-a", Address: "192.0.2.1", Port: 22, Vendor: "cisco-ios"},
		{ID: "sw-b", Address: "192.0.2.2", Port: 22, Vendor: "cisco-ios"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupSite(t, db, site)

	// Preserve the mismatch timestamp so the recorded incident samples align.
	for _, scenario := range []string{"matching", "mismatch"} {
		r, err := app.RunOffline(ctx, scenario)
		if err != nil {
			t.Fatal(err)
		}
		if scenario == "matching" {
			for i := range r.Devices {
				d := &r.Devices[i]
				d.Trunks.ObservedAt = d.Trunks.ObservedAt.Add(-time.Hour)
				d.NeighborObservation.ObservedAt = d.NeighborObservation.ObservedAt.Add(-time.Hour)
			}
		}
		job, err := db.Save(ctx, site, r)
		if err != nil {
			t.Fatal(err)
		}
		if scenario == "mismatch" {
			checkRecordedIncident(t, ctx, db, site, job, "connectivity", "IF-001")
			checkRecordedIncident(t, ctx, db, site, job, "slow", "IF-002")
			runConnectedBrowser(t, ctx, db, site, job)
		}
	}
	snaps, err := db.Snapshots(ctx, site, 10, 0)
	if err != nil || len(snaps) != 4 {
		t.Fatalf("expected four snapshots after re-audit, got %d (%v)", len(snaps), err)
	}
}

func checkRecordedIncident(t *testing.T, ctx context.Context, db *Store, site, job, name, rule string) {
	t.Helper()
	in, err := app.LoadIncident(filepath.Join("..", "..", "docs", "examples", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	in.Job = job
	id, _, err := db.Investigate(ctx, site, in)
	if err != nil {
		t.Fatal(name, err)
	}
	saved, err := db.Incident(ctx, site, id)
	if err != nil || saved.Input.Job != job {
		t.Fatal("incident readback failed", name, err)
	}
	if name == "slow" {
		r := saved.Rates
		if r.Seconds != 10 || r.ErrorDelta == nil || *r.ErrorDelta != 5 || r.DropsPerSecond == nil || *r.DropsPerSecond != 0.2 || r.IngressPercent == nil || *r.IngressPercent != 60 {
			t.Fatal("unexpected stored ingress measurements")
		}
	}
	for _, f := range saved.Findings {
		if f.RuleID == rule && f.Outcome == domain.Fail {
			return
		}
	}
	t.Fatalf("expected %s in saved %s investigation", rule, name)
}

func runConnectedBrowser(t *testing.T, ctx context.Context, db *Store, site, job string) {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	var secret [32]byte
	rand.Read(secret[:])
	token := hex.EncodeToString(secret[:])
	handler, err := api.New(srv.Listener.Addr().String(), token, db, app.LiveAccess{})
	if err != nil {
		t.Fatal(err)
	}
	defer handler.Close()
	if os.Getenv("NULLTRACE_TEST_TEAM_PIN") != "" {
		handler.ConfigureTeam(os.Getenv("NULLTRACE_TEAM_ADDR"), os.Getenv("NULLTRACE_TEAM_CERT"), os.Getenv("NULLTRACE_TEAM_KEY"))
	}
	srv.Config.Handler = handler
	srv.Start()
	defer srv.Close()
	cmd := exec.CommandContext(ctx, "node", filepath.Join("..", "..", "web", "connected.mjs"), srv.URL, site, job)
	code := handler.LaunchCode()
	cmd.Stdin = strings.NewReader(token + "\n" + code)
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "TEMP", "TMP", "SystemRoot", "USERPROFILE", "LOCALAPPDATA", "CHROME_PATH", "PLAYWRIGHT_BROWSERS_PATH", "SHOTS", "NULLTRACE_TEST_TEAM_PIN"} {
		if val, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+val)
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser: %v\n%s", err, strings.NewReplacer(token, "[redacted]", code, "[redacted]").Replace(string(out)))
	}
}
