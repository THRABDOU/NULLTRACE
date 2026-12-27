package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"nulltrace/internal/app"
	"nulltrace/internal/inventory"
	"strings"
	"testing"
)

func TestLoopbackHTTP(t *testing.T) {
	var handler *Server
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	var e error
	handler, e = New(srv.Listener.Addr().String(), key, fake{}, app.LiveAccess{})
	if e != nil {
		t.Fatal(e)
	}
	defer handler.Close()
	srv.Start()
	defer srv.Close()
	client := srv.Client()
	for _, tc := range []struct {
		path string
		code int
	}{{"/healthz", 200}, {"/api/v1/sites", 401}} {
		resp, e := client.Get(srv.URL + tc.path)
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		if e != nil || resp.StatusCode != tc.code || !json.Valid(b) {
			t.Fatal(tc, e)
		}
	}
}

const host = "127.0.0.1:8080"

var key = strings.Repeat("a", 64)

type fake struct{ app.Repository }

func (fake) Inventory(context.Context, string) (inventory.Site, error) {
	return inventory.Site{Name: "lab", Scopes: []string{"192.0.2.0/29"}}, nil
}
func (fake) Sites(context.Context, int, int) ([]app.SiteInfo, error) {
	return nil, errors.New("synthetic-secret")
}
func request(method, path, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = host
	r.Header.Set("Authorization", "Bearer "+key)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-NetDoctor-CSRF", "1")
	return r
}
func TestSecurity(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:8080", "localhost:8080", "[::]:8080", "127.0.0.1:0"} {
		if _, e := New(addr, key, fake{}, app.LiveAccess{}); e == nil {
			t.Fatal(addr)
		}
	}
	if _, e := New(host, "", fake{}, app.LiveAccess{}); e == nil {
		t.Fatal("missing token accepted")
	}
	s, e := New(host, key, fake{}, app.LiveAccess{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	path := "/api/v1/sites"
	for _, tc := range []struct {
		header, value string
		status        int
	}{{"Origin", "null", 403}, {"Origin", "https://other.invalid", 403}, {"Sec-Fetch-Site", "cross-site", 403}, {"Authorization", "Bearer synthetic-secret", 401}, {"X-NetDoctor-CSRF", "", 403}, {"Content-Type", "text/plain", 415}, {"Host", "example.invalid", 403}} {
		r := request("POST", path, "{}")
		if tc.header == "Host" {
			r.Host = tc.value
		} else {
			r.Header.Set(tc.header, tc.value)
		}
		check(t, s, r, tc.status)
	}
	check(t, s, request("GET", path, ""), 404)
	check(t, s, request("GET", path+"?limit=101", ""), 400)
	check(t, s, request("GET", path+"?limit=1&limit=2", ""), 400)
	check(t, s, request("DELETE", path, ""), 405)
	r := request("GET", "/healthz", "")
	r.Header.Del("Authorization")
	check(t, s, r, 200)
	for _, body := range []string{`{"name":"lab","Name":"other"}`, `{}{}`, `{"password":"synthetic-secret"}`, `null`, `{"scopes":["192.0.2.0/12"]}`} {
		check(t, s, request("POST", path, body), 400)
	}
	large := request("POST", path, strings.Repeat(" ", 65537))
	large.ContentLength = -1
	check(t, s, large, 413)
	base := path + "/" + app.UUID() + "/discover"
	check(t, s, request("POST", base+"/preview", `{"scope":["192.0.2.1"],"port":null}`), 400)
	check(t, s, request("POST", base+"/preview", `{"scope":["198.51.100.1"]}`), 400)
	check(t, s, request("POST", base+"/preview", `{"scope":["192.0.2.1"]}`), 200)
	check(t, s, request("POST", base, `{"scope":["192.0.2.1"],"authorized":true,"approval":"bogus"}`), 403)
}
func check(t *testing.T, s *Server, r *http.Request, status int) {
	t.Helper()
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != status || !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), "synthetic-secret") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(r.URL.Path, w.Code, w.Body.String())
	}
}
func FuzzSiteBody(f *testing.F) {
	f.Add(`{"name":"lab","scopes":["192.0.2.1"]}`)
	f.Add(`{"Name":"a","name":"b"}`)
	f.Fuzz(func(t *testing.T, b string) {
		if len(b) > 70000 {
			t.Skip()
		}
		r := request("POST", "/api/v1/sites", b)
		var v inventory.Site
		w := httptest.NewRecorder()
		if decode(w, r, &v) && (!json.Valid([]byte(b)) || len(b) > 65536) {
			t.Fatal("invalid body accepted")
		}
	})
}

func TestGNS3Projects(t *testing.T) {
	s, e := New(host, key, fake{}, app.LiveAccess{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const path = "/api/v1/gns3/projects"
	r := request("GET", path, "")
	r.Header.Del("Authorization")
	check(t, s, r, 401)
	check(t, s, request("GET", path, ""), 503)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Basic synthetic-secret" {
			t.Error("unexpected credential")
		}
		w.Write([]byte("[]"))
	}))
	defer srv.Close()
	if e = s.ConfigureGNS3(srv.URL+"/v2", "Basic synthetic-secret"); e != nil {
		t.Fatal(e)
	}
	check(t, s, request("GET", path, ""), 200)
	check(t, s, request("GET", path+"?url=other", ""), 400)
	check(t, s, request("GET", path+"/aaaaaaaa-1234-4567-89ab-0123456789ab", ""), 200)
}

func TestTeamOperatorGate(t *testing.T) {
	s, err := New(host, key, fake{}, app.LiveAccess{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const path = "/api/v1/team"
	const start = `{"action":"start","scope":"site/a","snapshot":{"source":"Audit topology","progress":"Reviewing","evidence":"Recorded audit","nodes":2,"connections":[]}}`
	check(t, s, request("GET", path, ""), 200)
	r := request("GET", path, "")
	r.Header.Del("Authorization")
	check(t, s, r, 401)
	r = request("POST", path, start)
	r.Header.Del("X-NetDoctor-CSRF")
	check(t, s, r, 403)
	check(t, s, request("POST", path, start), 503)
	check(t, s, request("POST", path, strings.Replace(start, `"nodes"`, `"credentials":"example","nodes"`, 1)), 400)
	check(t, s, request("POST", path, strings.Replace(start, `"nodes"`, `"nodes":3,"nodes"`, 1)), 400)
}
