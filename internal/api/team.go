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
	applyTeam(w, &s.team, cmd)
}

// DemoTeam handles only per-instance, same-origin requests admitted by the
// standalone loopback handler. The demo has no operator session or database.
func DemoTeam(w http.ResponseWriter, r *http.Request, manager *team.Manager) {
	var cmd team.Command
	if !decode(w, r, &cmd) {
		return
	}
	if cmd.Action == "status" {
		send(w, 200, manager.Status())
		return
	}
	if cmd.Snapshot != nil && cmd.Snapshot.Evidence == "Recorded audit" {
		problem(w, 400)
		return
	}
	applyTeam(w, manager, cmd)
}

func applyTeam(w http.ResponseWriter, manager *team.Manager, cmd team.Command) {
	state, err := manager.Apply(cmd)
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
