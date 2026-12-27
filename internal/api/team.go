package api

import (
	"crypto/subtle"
	"net/http"

	"nulltrace/internal/team"
)

func (s *Server) ConfigureTeam(address, cert, key string) {
	s.team.Configure(address, cert, key)
}
func (s *Server) teamView(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" {
		problem(w, 400)
		return
	}
	if r.Method == "GET" {
		send(w, 200, s.team.Status())
		return
	}
	var cmd team.Command
	if !decode(w, r, &cmd) {
		return
	}
	// Decoding can overlap browser logout. Recheck a desktop grant while
	// holding the same lock used to revoke it and stop its viewer session.
	auth := r.Header.Get("Authorization")
	if subtle.ConstantTimeCompare([]byte(auth), []byte(s.auth)) != 1 {
		s.browser.mu.Lock()
		defer s.browser.mu.Unlock()
		if s.browser.session == "" || subtle.ConstantTimeCompare([]byte(auth), []byte("Bearer "+s.browser.session)) != 1 {
			problem(w, 401)
			return
		}
	}
	state, err := s.team.Apply(cmd)
	switch err {
	case nil:
		send(w, 200, state)
	case team.ErrUnavailable:
		problem(w, 503)
	case team.ErrConflict:
		problem(w, 409)
	default:
		problem(w, 400)
	}
}
