//go:build dashboard

package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"nulltrace/internal/team"
)

func TestDemoOnly(t *testing.T) {
	const host = "127.0.0.1:23456"
	const origin = "http://" + host
	pings, exits := 0, 0
	h := demoHandler(host, "sample", func() { pings++ }, func() { exits++ }, &team.Manager{})
	for _, tc := range []struct {
		method, path, origin, id string
		status                   int
	}{
		{"GET", "/", "", "", 302},
		{"GET", "/?demo=1&desktop=sample", "", "", 200},
		{"GET", "/launch", "", "", 404},
		{"GET", "/api/v1/sites", "", "", 404},
		{"GET", "/api/v1/team", "", "", 404},
		{"GET", "/demo/team", origin, "sample", 403},
		{"POST", "/demo/team", origin, "stale", 403},
		{"POST", "/demo/team", "https://example.org", "sample", 403},
		{"GET", "/demo/exit", origin, "sample", 403},
		{"POST", "/demo/exit", "https://example.org", "sample", 403},
		{"POST", "/demo/exit", origin, "previous", 403},
		{"POST", "/demo/exit", "", "", 403},
		{"POST", "/demo/ping", origin, "sample", 204},
		{"POST", "/demo/exit", origin, "sample", 204},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Host = host
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-Nulltrace-Demo", tc.id)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("%s %s: %d", tc.method, tc.path, w.Code)
		}
		if w.Code == 200 && (!strings.Contains(w.Body.String(), "NULLTRACE") || w.Header().Get("Content-Security-Policy") == "") {
			t.Fatal("missing dashboard or policy")
		}
	}
	for _, hdr := range []string{"host", "site"} {
		r := httptest.NewRequest("POST", "/demo/exit", nil)
		r.Host = host
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Nulltrace-Demo", "sample")
		if hdr == "host" {
			r.Host = "example.org"
		} else {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("unexpected origin allowed")
		}
	}
	if pings != 1 || exits != 1 {
		t.Fatalf("%d pings and %d exits", pings, exits)
	}
}

func TestDemoLifecycle(t *testing.T) {
	for _, mode := range []string{"exit", "idle", "interrupt"} {
		t.Run(mode, func(t *testing.T) {
			l, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			ready := make(chan string, 1)
			done := make(chan error, 1)
			idle := time.Minute
			if mode == "idle" {
				idle = 50 * time.Millisecond
			}
			go func() { done <- serveDemo(ctx, l, idle, func(address string) { ready <- address }) }()
			u, err := url.Parse(<-ready)
			if err != nil || u.Host != l.Addr().String() || u.Query().Get("demo") != "1" || u.Query().Get("desktop") == "" {
				t.Fatal("invalid demo launch address")
			}
			if mode == "interrupt" {
				cancel()
			}
			if mode == "exit" {
				origin := "http://" + u.Host
				client := &http.Client{Timeout: 3 * time.Second}
				for _, action := range []string{"ping", "exit"} {
					req, err := http.NewRequest("POST", origin+"/demo/"+action, nil)
					if err != nil {
						t.Fatal(err)
					}
					req.Header.Set("Origin", origin)
					req.Header.Set("X-Nulltrace-Demo", u.Query().Get("desktop"))
					resp, err := client.Do(req)
					if err != nil {
						t.Fatal(err)
					}
					resp.Body.Close()
					if resp.StatusCode != 204 {
						t.Fatal(resp.Status)
					}
				}
			}
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("demo did not exit")
			}
			if conn, err := net.DialTimeout("tcp", u.Host, time.Second); err == nil {
				conn.Close()
				t.Fatal("demo still listening")
			}
		})
	}
}

func TestDemoTeamControl(t *testing.T) {
	const host = "127.0.0.1:23456"
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	h := demoHandler(host, "test", func() {}, func() {}, &team.Manager{})
	for body, expected := range map[string]int{
		`{"action":"status"}`:                                         200,
		`{"action":"setup"}`:                                          200,
		`{"action":"setup","path":"unknown"}`:                         400,
		`{"action":"start","snapshot":{"evidence":"Recorded audit"}}`: 400,
	} {
		r := httptest.NewRequest("POST", "/demo/team", strings.NewReader(body))
		r.Host = host
		r.Header.Set("Origin", "http://"+host)
		r.Header.Set("X-Nulltrace-Demo", "test")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != expected {
			t.Errorf("%s: %d", body, w.Code)
		}
	}
}
