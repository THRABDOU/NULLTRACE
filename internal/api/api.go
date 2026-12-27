// Package api exposes the single-operator loopback REST API.
package api

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"nulltrace/internal/app"
	"nulltrace/internal/domain"
	"nulltrace/internal/gns3"
	"nulltrace/internal/inventory"
	"nulltrace/internal/team"
	"nulltrace/web"
)

type Server struct {
	browser    browserLogin
	controller *gns3.Controller
	team       team.Manager
	repo       app.Repository
	ops        *app.Operations
	host, auth string
	router     *chi.Mux
	slots      chan struct{}
}

func New(host, token string, repo app.Repository, access app.LiveAccess) (*Server, error) {
	addr, e := netip.ParseAddrPort(host)
	if e != nil || !addr.Addr().IsLoopback() || addr.Addr().Zone() != "" || addr.Addr().Is4In6() || addr.Port() == 0 || addr.String() != host || !regexp.MustCompile("^[a-fA-F0-9]{64}$").MatchString(token) || repo == nil {
		return nil, errors.New("expected canonical loopback address, database and 32-byte hex token")
	}
	m := chi.NewRouter()
	s := &Server{repo: repo, ops: app.NewOperations(repo, access), host: host, auth: "Bearer " + token, router: m, slots: make(chan struct{}, 8)}
	m.NotFound(func(w http.ResponseWriter, _ *http.Request) { problem(w, 404) })
	m.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) { problem(w, 405) })
	m.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { send(w, 200, map[string]string{"status": "ok"}) })
	m.Route("/api/v1", func(r chi.Router) {
		r.Get("/team", s.teamView)
		r.Post("/team", s.teamView)
		r.Get("/gns3/projects", s.gns3Projects)
		r.Get("/gns3/projects/{project}", s.gns3Projects)
		r.Get("/sites", s.catalog)
		r.Post("/sites", s.catalog)
		r.Route("/sites/{site}", func(r chi.Router) {
			r.Get("/devices", s.catalog)
			r.Post("/devices", s.catalog)
			r.Get("/jobs", s.catalog)
			r.Get("/snapshots", s.catalog)
			r.Post("/snapshots/compare", s.compare)
			r.Get("/topology", s.evidence)
			r.Get("/findings", s.evidence)
			for path, kind := range map[string]string{"discover": "discovery", "collect": "collection", "audit": "audit"} {
				r.Post("/"+path, s.operation(kind, false))
				if kind != "audit" {
					r.Post("/"+path+"/preview", s.operation(kind, true))
				}
			}
		})
		r.Get("/jobs/{job}", s.job)
		r.Post("/jobs/{job}/cancel", s.job)
		r.Get("/jobs/{job}/report", s.evidence)
	})
	return s, nil
}
func (s *Server) Close() { s.team.Stop(); s.ops.Close() }
func problem(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(status)})
}
func sensitive(b []byte) bool {
	value := strings.ToLower(string(b))
	for _, marker := range []string{"password", "private key", "authorization:", "secret", "community", "token"} {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
}
func send(w http.ResponseWriter, status int, v any) {
	b, e := json.Marshal(v)
	if e != nil || sensitive(b) {
		problem(w, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; sandbox")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Host != s.host || r.URL.IsAbs() || r.URL.RawPath != "" {
		problem(w, 403)
		return
	}
	origins := r.Header.Values("Origin")
	if len(origins) > 1 || len(origins) == 1 && origins[0] != "http://"+s.host {
		problem(w, 403)
		return
	}
	// A private local HTML file can navigate to this public static document.
	// Only the subsequent same-origin POST can redeem a code.
	if r.Method == "GET" && r.URL.Path == "/launch" && r.URL.RawQuery == "" && r.Header.Get("Sec-Fetch-Mode") == "navigate" && web.Serve(w, r) {
		return
	}
	if fetch := r.Header.Get("Sec-Fetch-Site"); fetch != "" && fetch != "same-origin" && fetch != "none" {
		problem(w, 403)
		return
	}
	if web.Serve(w, r) {
		return
	}
	login := r.URL.Path == "/api/v1/session" || r.URL.Path == "/api/v1/session/end" || r.URL.Path == "/api/v1/session/disconnect"
	if !login && r.URL.Path != "/healthz" {
		if len(r.Header.Values("Authorization")) != 1 || (subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(s.auth)) != 1 && !s.browser.authorized(r.Header.Get("Authorization"))) {
			problem(w, 401)
			return
		}
		if r.Method == "POST" && r.Header.Get("X-NetDoctor-CSRF") != "1" {
			problem(w, 403)
			return
		}
	}
	q, e := url.ParseQuery(r.URL.RawQuery)
	if e != nil || len(r.URL.RawQuery) > 1024 {
		problem(w, 400)
		return
	}
	for _, vs := range q {
		if len(vs) != 1 || vs[0] == "" {
			problem(w, 400)
			return
		}
	}
	if r.ContentLength > 65536 {
		problem(w, 413)
		return
	}
	if r.Method == "GET" && r.ContentLength != 0 {
		problem(w, 400)
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		problem(w, 429)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if login {
		s.browserSession(w, r.WithContext(ctx))
		return
	}
	s.router.ServeHTTP(w, r.WithContext(ctx))
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	media, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || media != "application/json" || r.Header.Get("Content-Encoding") != "" {
		problem(w, 415)
		return false
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
	if e != nil {
		var big *http.MaxBytesError
		if errors.As(e, &big) {
			problem(w, 413)
		} else {
			problem(w, 400)
		}
		return false
	}
	b = bytes.TrimSpace(b)
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if len(b) == 0 || b[0] != '{' || !utf8.Valid(b) || !inventory.UniqueJSON(b) || hasNull(b) || d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		problem(w, 400)
		return false
	}
	normalized, _ := json.Marshal(v)
	if sensitive(normalized) {
		problem(w, 400)
		return false
	}
	return true
}

func hasNull(b []byte) bool {
	d := json.NewDecoder(bytes.NewReader(b))
	for {
		t, e := d.Token()
		if e == io.EOF {
			return false
		}
		if e != nil || t == nil {
			return true
		}
	}
}

var uuid = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func validQuery(r *http.Request, allowed ...string) bool {
	for key := range r.URL.Query() {
		ok := false
		for _, a := range allowed {
			if a == key {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return true
}
func page(r *http.Request) (int, int, bool) {
	limit, offset := 25, 0
	q := r.URL.Query()
	var e error
	if q.Has("limit") {
		limit, e = strconv.Atoi(q.Get("limit"))
		if e != nil {
			return 0, 0, false
		}
	}
	if q.Has("offset") {
		offset, e = strconv.Atoi(q.Get("offset"))
	}
	return limit, offset, e == nil && limit >= 1 && limit <= 100 && offset >= 0 && offset <= 100000
}
func window[T any](list []T, n, start int) []T {
	if start >= len(list) {
		return []T{}
	}
	return list[start:min(len(list), start+n)]
}
func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "site")
	ctx := r.Context()
	if id != "" && !uuid.MatchString(id) {
		problem(w, 400)
		return
	}
	if r.Method == "POST" {
		if !validQuery(r) {
			problem(w, 400)
			return
		}
		if id == "" {
			var in struct {
				Name   string   `json:"name"`
				Scopes []string `json:"scopes"`
			}
			if !decode(w, r, &in) {
				return
			}
			v := inventory.Site{Name: in.Name, Scopes: in.Scopes}
			if v.Validate() != nil {
				problem(w, 400)
				return
			}
			key, e := s.repo.CreateSite(ctx, v)
			if e != nil {
				problem(w, 409)
				return
			}
			send(w, 201, app.SiteInfo{ID: key, Name: v.Name, Scopes: v.Scopes})
			return
		}
		var device inventory.Device
		if !decode(w, r, &device) {
			return
		}
		if e := s.repo.AddDevice(ctx, id, device); e != nil {
			if errors.Is(e, inventory.ErrInvalid) {
				problem(w, 400)
			} else {
				problem(w, 404)
			}
			return
		}
		send(w, 201, device)
		return
	}
	n, start, ok := page(r)
	if !ok || !validQuery(r, "limit", "offset") {
		problem(w, 400)
		return
	}
	var value any
	var e error
	switch {
	case id == "":
		value, e = s.repo.Sites(ctx, n, start)
	case strings.HasSuffix(r.URL.Path, "/devices"):
		var v inventory.Site
		v, e = s.repo.Inventory(ctx, id)
		value = window(v.Devices, n, start)
	case strings.HasSuffix(r.URL.Path, "/jobs"):
		value, e = s.repo.Jobs(ctx, id, n, start)
	default:
		value, e = s.repo.Snapshots(ctx, id, n, start)
	}
	if e != nil {
		problem(w, 404)
		return
	}
	send(w, 200, value)
}
func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "site")
	if !uuid.MatchString(id) || !validQuery(r) {
		problem(w, 400)
		return
	}
	var in struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !uuid.MatchString(in.From) || !uuid.MatchString(in.To) {
		problem(w, 400)
		return
	}
	a, e := s.repo.Snapshot(r.Context(), id, in.From)
	if e != nil {
		problem(w, 404)
		return
	}
	b, e := s.repo.Snapshot(r.Context(), id, in.To)
	if e != nil {
		problem(w, 404)
		return
	}
	send(w, 200, domain.CompareSnapshots(a, b))
}
func (s *Server) operation(kind string, preview bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "site")
		if !uuid.MatchString(id) || !validQuery(r) {
			problem(w, 400)
			return
		}
		var in app.Operation
		if !decode(w, r, &in) {
			return
		}
		if kind == "audit" && !uuid.MatchString(in.SourceJob) || preview && (in.Authorized || in.Approval != "") {
			problem(w, 400)
			return
		}
		value, e := s.ops.Submit(r.Context(), id, kind, in, preview)
		switch e {
		case nil:
			if preview {
				send(w, 200, value)
			} else {
				send(w, 202, value)
			}
		case app.ErrApproval:
			problem(w, 403)
		case app.ErrBusy:
			problem(w, 409)
		case app.ErrHistory:
			problem(w, 404)
		default:
			problem(w, 400)
		}
	}
}
func (s *Server) job(w http.ResponseWriter, r *http.Request) {
	id, site := chi.URLParam(r, "job"), r.URL.Query().Get("site")
	if !uuid.MatchString(id) || !uuid.MatchString(site) || !validQuery(r, "site") {
		problem(w, 400)
		return
	}
	if r.Method == "POST" {
		if !decode(w, r, &struct{}{}) {
			return
		}
		if s.repo.RequestCancel(r.Context(), site, id) != nil {
			problem(w, 409)
			return
		}
		send(w, 202, map[string]bool{"cancel_requested": true})
		return
	}
	v, e := s.repo.Execution(r.Context(), site, id)
	if e != nil || v.SiteID != site || v.ID != id {
		problem(w, 404)
		return
	}
	send(w, 200, v)
}
func (s *Server) evidence(w http.ResponseWriter, r *http.Request) {
	site, id := chi.URLParam(r, "site"), chi.URLParam(r, "job")
	q := r.URL.Query()
	isReport := id != ""
	if isReport {
		site = q.Get("site")
		if !validQuery(r, "site", "format") {
			problem(w, 400)
			return
		}
	} else {
		id = q.Get("job")
		if !validQuery(r, "job", "limit", "offset") {
			problem(w, 400)
			return
		}
	}
	n, start, ok := page(r)
	if !ok || !uuid.MatchString(site) || !uuid.MatchString(id) {
		problem(w, 400)
		return
	}
	j, e := s.repo.Job(r.Context(), site, id)
	if e != nil || j.SiteID != site || j.ID != id || app.ValidateStoredReport(j.Report) != nil {
		problem(w, 404)
		return
	}
	if !isReport {
		if strings.HasSuffix(r.URL.Path, "/findings") {
			send(w, 200, window(j.Report.Findings, n, start))
		} else {
			send(w, 200, j.Report.Graph)
		}
		return
	}
	format := q.Get("format")
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "html" {
		problem(w, 400)
		return
	}
	var b bytes.Buffer
	if app.ExportReport(&b, format, j) != nil {
		problem(w, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if format == "html" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	_, _ = w.Write(b.Bytes())
}
