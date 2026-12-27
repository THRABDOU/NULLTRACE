package team

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Manager, *room) {
	t.Helper()
	r := &room{lease: time.Now().Add(time.Minute), id: "room", scope: "site/a", server: &http.Server{}, timer: time.NewTimer(time.Hour), until: time.Now().Add(time.Hour), guests: map[string]*guest{}, revision: 1, data: []byte(`{"nodes":2}`)}
	m := &Manager{current: r, subnet: netip.MustParsePrefix("127.0.0.0/8")}
	t.Cleanup(m.Stop)
	return m, r
}
func command(t *testing.T, m *Manager, action, id string) State {
	t.Helper()
	s, err := m.Apply(Command{Action: action, Session: "room", Viewer: id})
	if err != nil {
		t.Fatal(action, err)
	}
	return s
}
func invite(t *testing.T, m *Manager) string {
	t.Helper()
	s := command(t, m, "invite", "")
	_, code, ok := strings.Cut(s.Link, "#")
	if !ok || len(code) != 64 || m.Status().Link != "" {
		t.Fatal("invalid invitation")
	}
	return code
}
func TestOneTime(t *testing.T) {
	m, r := fixture(t)
	first := invite(t, m)
	code := invite(t, m)
	if m.join(r, first) != nil {
		t.Fatal("replaced link accepted")
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() { m.join(r, code) })
	}
	wg.Wait()
	s := m.Status()
	if len(s.Viewers) != 1 || s.Viewers[0].Approved || s.InviteUntil != 0 {
		t.Fatal("invitation reused or auto-approved")
	}
	command(t, m, "revoke", s.Viewers[0].ID)
	if len(m.Status().Viewers) != 0 {
		t.Fatal("denial failed")
	}
	code = invite(t, m)
	command(t, m, "cancel-invite", "")
	if m.join(r, code) != nil {
		t.Fatal("canceled invitation accepted")
	}
}
func TestExpiryAndIsolation(t *testing.T) {
	m, r := fixture(t)
	code := invite(t, m)
	r.inviteUntil = time.Now().Add(-time.Second)
	if m.join(r, code) != nil {
		t.Fatal("expired invitation accepted")
	}
	g := m.join(r, invite(t, m))
	g.until = time.Now().Add(-time.Second)
	if _, err := m.Apply(Command{Session: r.id, Action: "approve", Viewer: g.ID}); err != ErrConflict {
		t.Fatal("approved expired viewer")
	}
	if _, err := m.Apply(Command{Session: "old", Action: "stop"}); err != ErrConflict {
		t.Fatal("stale session affected current room")
	}
	snap := Snapshot{Progress: "Reviewing", Source: "Audit topology", Evidence: "Recorded audit", Connections: []Connection{}}
	if _, err := m.Apply(Command{Session: r.id, Action: "publish", Scope: "site/b", Snapshot: &snap}); err != ErrConflict {
		t.Fatal("scope changed")
	}
	r.until = time.Now().Add(-time.Second)
	if m.Status().Session != "" {
		t.Fatal("expired session remained open")
	}
}
func TestViewerSurface(t *testing.T) {
	m, r := fixture(t)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) { m.serve(r, w, q) }))
	m.address = srv.Listener.Addr().String()
	srv.StartTLS()
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 4 * time.Second
	send := func(path, origin, body string, status int) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "text/plain")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			res.Body.Close()
			t.Fatalf("%s: got %d want %d", path, res.StatusCode, status)
		}
		return res
	}
	code := invite(t, m)
	send("/api/v1/sites", srv.URL, code, 404).Body.Close()
	send("/join", "https://unrelated.invalid", code, 403).Body.Close()
	send("/join?other=1", srv.URL, code, 403).Body.Close()
	resp := send("/join", srv.URL, code, 200)
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	event := func(kind string) string {
		t.Helper()
		header, _ := reader.ReadString('\n')
		data, _ := reader.ReadString('\n')
		blank, _ := reader.ReadString('\n')
		if header != "event: "+kind+"\n" || blank != "\n" {
			t.Fatal("unexpected event", header)
		}
		return strings.TrimSpace(strings.TrimPrefix(data, "data: "))
	}
	id := event("pending")
	if len(id) != 10 || reader.Buffered() != 0 {
		t.Fatal("unexpected pending data")
	}
	send("/join", srv.URL, code, 403).Body.Close()
	command(t, m, "approve", id)
	if event("snapshot") != string(r.data) {
		t.Fatal("unexpected initial snapshot")
	}
	snap := Snapshot{Source: "Audit topology", Progress: "Review complete", Evidence: "Synthetic audit", Connections: []Connection{}}
	if _, err := m.Apply(Command{Action: "publish", Session: r.id, Scope: r.scope, Snapshot: &snap}); err != nil {
		t.Fatal(err)
	}
	data := event("snapshot")
	if !strings.Contains(data, "Review complete") || strings.Contains(data, r.scope) {
		t.Fatal("incorrect viewer update")
	}
	command(t, m, "revoke", id)
	if _, err := reader.ReadByte(); err != io.EOF {
		t.Fatal("viewer stream still open", err)
	}
}
func TestRejectPrivateDataAndUnsafeBinding(t *testing.T) {
	for _, address := range []string{"0.0.0.0:9443", "127.0.0.1:9443", "example.org:9443", "[::]:9443", "192.0.2.1:9443"} {
		var m Manager
		m.Configure(address, "file", "key")
		if m.address != "" {
			t.Fatal(address)
		}
	}
	base := Snapshot{Source: "GNS3 wiring", Progress: "Reviewing", Evidence: "Recorded audit", Nodes: 2, Connections: []Connection{{A: 1, B: 2, Observed: true, Checks: []Check{{Rule: "Allowed VLANs", Outcome: "FAIL"}}}}}
	if !base.valid() {
		t.Fatal("valid snapshot rejected")
	}
	for _, change := range []func(*Snapshot){
		func(s *Snapshot) { s.Progress = "private" },
		func(s *Snapshot) { s.Source = "private" },
		func(s *Snapshot) { s.Evidence = "private" },
		func(s *Snapshot) { s.Nodes = 1 },
	} {
		v := base
		change(&v)
		if v.valid() {
			t.Fatal("invalid snapshot accepted")
		}
	}
	base.Connections[0].Checks[0].Outcome = "unsafe text"
	if base.valid() {
		t.Fatal("arbitrary outcome accepted")
	}
}

func TestOperatorLease(t *testing.T) {
	m, r := fixture(t)
	command(t, m, "heartbeat", "")
	if time.Until(r.lease) < time.Minute || r.lease.After(r.until) {
		t.Fatal("invalid renewed lease")
	}
	r.lease = time.Now().Add(-time.Second)
	if m.Status().Session != "" {
		t.Fatal("no operator heartbeat but listener remained active")
	}
}
