package team

import (
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

//go:embed viewer.html
var page string

func (m *Manager) serve(r *room, w http.ResponseWriter, q *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	m.mu.Lock()
	address, subnet := m.address, m.subnet
	m.mu.Unlock()
	peer, err := netip.ParseAddrPort(q.RemoteAddr)
	if err != nil || !subnet.Contains(peer.Addr()) || q.Host != address || q.TLS == nil || q.URL.IsAbs() || q.URL.RawQuery != "" || q.URL.RawPath != "" {
		w.WriteHeader(403)
		return
	}
	if q.Method == "GET" && q.URL.Path == "/" {
		nonce := random(16)
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'nonce-"+nonce+"'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, strings.ReplaceAll(page, "NONCE_VALUE", nonce))
		return
	}
	if q.Method != "POST" || q.URL.Path != "/join" {
		w.WriteHeader(404)
		return
	}
	if q.Header.Get("Origin") != "https://"+address || q.Header.Get("Content-Type") != "text/plain" {
		w.WriteHeader(403)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, q.Body, 64))
	if err != nil || len(b) != 64 {
		w.WriteHeader(403)
		return
	}
	g := m.join(r, string(b))
	if g == nil {
		w.WriteHeader(403)
		return
	}
	defer func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if r.guests[g.ID] == g {
			delete(r.guests, g.ID)
		}
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	ctrl := http.NewResponseController(w)
	if ctrl.SetReadDeadline(time.Time{}) != nil {
		return
	}
	write := func(format string, args ...any) bool {
		if ctrl.SetWriteDeadline(time.Now().Add(5*time.Second)) != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			return false
		}
		return ctrl.Flush() == nil && ctrl.SetWriteDeadline(time.Time{}) == nil
	}
	if !write("event: pending\ndata: %s\n\n", g.ID) {
		return
	}
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	sent := 0
	for {
		select {
		case <-q.Context().Done():
			return
		case _, ok := <-g.wake:
			if !ok {
				return
			}
		case <-tick.C:
		}
		m.mu.Lock()
		m.prune(time.Now())
		valid := m.current == r && r.guests[g.ID] == g
		approved, revision, data := g.Approved, r.revision, r.data
		m.mu.Unlock()
		if !valid {
			return
		}
		if approved && sent != revision {
			if !write("event: snapshot\ndata: %s\n\n", data) {
				return
			}
			sent = revision
		} else if !write(": keepalive\n\n") {
			return
		}
	}
}
