//go:build dashboard

package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"nulltrace/internal/app"
	"regexp"
	"strings"
	"testing"
)

func TestEmbeddedDashboard(t *testing.T) {
	var handler *Server
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	var err error
	handler, err = New(srv.Listener.Addr().String(), key, fake{}, app.LiveAccess{})
	if err != nil {
		t.Fatal(err)
	}
	defer handler.Close()
	srv.Start()
	defer srv.Close()
	get := func(path, origin string, status int, mime string) string {
		t.Helper()
		req, err := http.NewRequest("GET", srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status || !strings.HasPrefix(res.Header.Get("Content-Type"), mime) {
			t.Fatalf("%s returned %d %v", path, res.StatusCode, err)
		}
		if status == 200 && !strings.Contains(res.Header.Get("Content-Security-Policy"), "script-src 'self'") {
			t.Fatal("missing dashboard CSP")
		}
		return string(b)
	}
	index := get("/", "", 200, "text/html")
	credits := get("/assets/licenses.txt", "", 200, "text/plain")
	for _, credit := range []string{"Space Grotesk", "IBM Corp.", "The Oxanium Project Authors", "Lucide Icons", "Cole Bemis", "Meta Platforms", "VoidZero", "Leonxlnx"} {
		if !strings.Contains(credits, credit) {
			t.Errorf("missing embedded attribution for %s", credit)
		}
	}
	paths := regexp.MustCompile(`/assets/[^"]+\.(js|css)`).FindAllStringSubmatch(index, -1)
	if len(paths) < 2 {
		t.Fatal("missing production scripts/styles")
	}
	for _, m := range paths {
		mime := "text/css"
		if m[1] == "js" {
			mime = "text/javascript"
		}
		if get(m[0], "", 200, mime) == "" {
			t.Fatal("empty asset")
		}
	}
	get("/", "https://other.invalid", 403, "application/json")
	for _, path := range []string{"/api/v1/sites", "/assets/../index.html", "/assets/", "/src/main.tsx", "/assets/no.js"} {
		get(path, "", 401, "application/json")
	}
}
