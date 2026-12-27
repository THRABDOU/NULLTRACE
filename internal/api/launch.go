package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

// A launch code can establish one browser session. Neither value is the
// operator's API key. A server that never calls LaunchCode has neither.
type browserLogin struct {
	mu        sync.Mutex
	code      string
	until     time.Time
	session   string
	reconnect string
}

func randomHex() string {
	var b [32]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

const LaunchLifetime = time.Minute

func (s *Server) LaunchCode() string {
	b := &s.browser
	b.mu.Lock()
	defer b.mu.Unlock()
	b.code = randomHex()
	b.until = time.Now().Add(LaunchLifetime)
	return b.code
}

func (b *browserLogin) authorized(header string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.session != "" && subtle.ConstantTimeCompare([]byte(header), []byte("Bearer "+b.session)) == 1
}

func (s *Server) browserSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.URL.RawQuery != "" || r.Header.Get("Origin") != "http://"+s.host || len(r.Header.Values("X-NetDoctor-CSRF")) != 1 || r.Header.Get("X-NetDoctor-CSRF") != "1" || len(r.Header.Values("Authorization")) != 1 {
		problem(w, 403)
		return
	}
	var body struct{}
	if !decode(w, r, &body) {
		return
	}
	b := &s.browser
	b.mu.Lock()
	defer b.mu.Unlock()
	matches := func(secret string) bool {
		return secret != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+secret)) == 1
	}
	switch r.URL.Path {
	case "/api/v1/session/disconnect":
		if !matches(b.session) {
			problem(w, 401)
			return
		}
		// Revoke API access immediately. Only the session exchange can use this grant.
		s.team.Stop()
		b.session = ""
		b.reconnect = randomHex()
		send(w, 200, map[string]string{"reconnect": b.reconnect})
	case "/api/v1/session/end":
		if !matches(b.session) && !matches(b.reconnect) {
			problem(w, 401)
			return
		}
		s.team.Stop()
		b.session, b.reconnect, b.code = "", "", ""
		b.until = time.Time{}
		send(w, 200, struct{}{})
	case "/api/v1/session":
		launch := time.Now().Before(b.until) && matches(b.code)
		if !launch && !matches(b.reconnect) {
			problem(w, 401)
			return
		}
		b.code, b.reconnect = "", ""
		b.session = randomHex()
		send(w, 200, map[string]string{"session": b.session})
	}
}
