package storage

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"nulltrace/internal/api"
	"nulltrace/internal/app"
	"nulltrace/internal/discovery"
	"nulltrace/internal/domain"
	"nulltrace/internal/jobs"
	"os"
	"strings"
	"testing"
	"time"
)

type blockedProbe struct{ started chan struct{} }

func (p blockedProbe) Check(ctx context.Context, _ domain.Scope, _ discovery.Target) (bool, error) {
	close(p.started)
	<-ctx.Done()
	return false, ctx.Err()
}
func TestAPIIntegration(t *testing.T) {
	dsn := os.Getenv("NETDOCTOR_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("dedicated PostgreSQL test URL unset")
	}
	if !TestDatabaseURL(dsn) {
		t.Fatal("invalid test database")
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
	const host = "127.0.0.1:8080"
	key := strings.Repeat("c", 64)
	s, e := api.New(host, key, db, app.LiveAccess{})
	if e != nil {
		t.Fatal(e)
	}
	call := func(method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		r.Host = host
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("X-NetDoctor-CSRF", "1")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	var info app.SiteInfo
	if json.Unmarshal([]byte(call("POST", "/sites", `{"name":"api-`+app.UUID()+`","scopes":["192.0.2.0/29"]}`, 201)), &info) != nil {
		t.Fatal("site response")
	}
	id := info.ID
	defer cleanupSite(t, db, id)
	defer s.Close()
	base := "/sites/" + id
	call("GET", "/sites?limit=1", "", 200)
	for i, k := range []string{"sw-a", "sw-b"} {
		address := []string{"192.0.2.1", "192.0.2.2"}[i]
		call("POST", base+"/devices", `{"id":"`+k+`","address":"`+address+`","vendor":"cisco-ios","port":22}`, 201)
	}
	call("GET", base+"/devices?limit=1", "", 200)
	call("POST", base+"/devices", `{"id":"bad","address":"198.51.100.2","vendor":"cisco-ios","port":22}`, 400)
	call("POST", base+"/collect/preview", `{"devices":["sw-a"]}`, 200)
	r, _ := app.RunOffline(ctx, "native-mismatch")
	r.Description = "<script>alert(1)</script>"
	source, e := db.Save(ctx, id, r)
	if e != nil {
		t.Fatal(e)
	}
	call("GET", "/jobs/"+source+"/report?site="+app.UUID(), "", 404)
	html := call("GET", "/jobs/"+source+"/report?format=html&site="+id, "", 200)
	if strings.Contains(html, "<script>") || !strings.Contains(html, "OFFLINE") {
		t.Fatal("unsafe report")
	}
	var queued map[string]string
	if json.Unmarshal([]byte(call("POST", base+"/audit", `{"source_job":"`+source+`"}`, 202)), &queued) != nil {
		t.Fatal("job response")
	}
	wait := func(job, want string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			var state app.ExecutionState
			if json.Unmarshal([]byte(call("GET", "/jobs/"+job+"?site="+id, "", 200)), &state) != nil {
				t.Fatal("invalid status")
			}
			if state.Status == want {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("job did not reach", want)
	}
	audit := queued["job_id"]
	wait(audit, "completed")
	call("GET", base+"/jobs", "", 200)
	call("GET", base+"/topology?job="+audit, "", 200)
	if !strings.Contains(call("GET", base+"/findings?job="+audit+"&limit=1&offset=1", "", 200), "VLAN-002") {
		t.Fatal("missing finding")
	}
	var snaps []domain.Snapshot
	if json.Unmarshal([]byte(call("GET", base+"/snapshots", "", 200)), &snaps) != nil || len(snaps) != 2 {
		t.Fatal("audit duplicated snapshots")
	}
	call("POST", base+"/snapshots/compare", `{"from":"`+snaps[0].ID+`","to":"`+snaps[1].ID+`"}`, 200)
	s.Close()
	site, _ := db.Inventory(ctx, id)
	p, _ := discovery.Preview(site, []string{"192.0.2.1"}, 22, jobs.Limits{Workers: 4, Queue: 16, Rate: 4, Timeout: 2 * time.Second})
	probe := blockedProbe{make(chan struct{})}
	s, e = api.New(host, key, db, app.LiveAccess{Site: id, Approval: p.Approval, Probe: probe})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if json.Unmarshal([]byte(call("POST", base+"/discover", `{"scope":["192.0.2.1"],"approval":"`+p.Approval+`","authorized":true}`, 202)), &queued) != nil {
		t.Fatal("discovery queue")
	}
	select {
	case <-probe.started:
	case <-time.After(3 * time.Second):
		t.Fatal("probe not started")
	}
	job := queued["job_id"]
	call("POST", "/jobs/"+job+"/cancel?site="+app.UUID(), "{}", 409)
	call("POST", "/jobs/"+job+"/cancel?site="+id, "{}", 202)
	wait(job, "canceled")
	call("POST", base+"/discover", `{"scope":["192.0.2.1"],"approval":"`+p.Approval+`","authorized":true}`, 403)
}
