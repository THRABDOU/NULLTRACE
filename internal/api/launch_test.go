package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nulltrace/internal/app"
)

func TestBrowserLogin(t *testing.T) {
	s, err := New(host, key, fake{}, app.LiveAccess{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const path = "/api/v1/session"
	post := func(path, code string) *http.Request {
		r := request("POST", path, "{}")
		r.Header.Set("Origin", "http://"+host)
		r.Header.Set("Authorization", "Bearer "+code)
		return r
	}
	check(t, s, post(path, key), 401)
	expired := s.LaunchCode()
	s.browser.until = time.Now().Add(-time.Second)
	check(t, s, post(path, expired), 401)
	code := s.LaunchCode()
	check(t, s, post(path, key), 401)
	for header, value := range map[string]string{"Origin": "https://example.invalid", "Sec-Fetch-Site": "cross-site", "X-NetDoctor-CSRF": "", "Content-Type": "text/plain"} {
		r := post(path, code)
		r.Header.Set(header, value)
		want := 403
		if header == "Content-Type" {
			want = 415
		}
		check(t, s, r, want)
	}
	bad := post(path, code)
	bad.Host = "example.invalid"
	check(t, s, bad, 403)
	check(t, s, post(path+"?q=1", code), 403)
	check(t, s, post("/api/v1/sites", code), 401)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, post(path, code))
	var result struct{ Session string }
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Session) != 64 || result.Session == key || result.Session == code || strings.Contains(w.Body.String(), key) {
		t.Fatal("invalid session exchange")
	}
	check(t, s, post(path, code), 401)
	if !s.browser.authorized("Bearer " + result.Session) {
		t.Fatal("session unavailable")
	}
	check(t, s, post(path+"/end", key), 401)
	disconnect := func(session string) string {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, post(path+"/disconnect", session))
		var grant struct{ Reconnect string }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &grant) != nil || len(grant.Reconnect) != 64 || grant.Reconnect == session {
			t.Fatal("disconnect did not rotate credentials")
		}
		return grant.Reconnect
	}
	grant := disconnect(result.Session)
	check(t, s, post("/api/v1/sites", result.Session), 401)
	check(t, s, post("/api/v1/sites", grant), 401)
	check(t, s, post(path+"/disconnect", result.Session), 401)
	w = httptest.NewRecorder()
	s.ServeHTTP(w, post(path, grant))
	old := result.Session
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Session == old || !s.browser.authorized("Bearer "+result.Session) {
		t.Fatal("reconnect failed")
	}
	check(t, s, post(path, grant), 401)
	grant = disconnect(result.Session)
	pending := s.LaunchCode()
	check(t, s, post(path+"/end", grant), 200)
	check(t, s, post(path, pending), 401)
	check(t, s, post(path+"/end", grant), 401)
	check(t, s, post(path, grant), 401)
	check(t, s, post("/api/v1/sites", result.Session), 401)
}
