package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"nulltrace/internal/gns3"
)

// ConfigureGNS3 runs before serving. Browser requests cannot select a host or supply credentials.
func (s *Server) ConfigureGNS3(base, auth string) error {
	c, err := gns3.New(base, auth)
	if err == nil {
		s.controller = c
	}
	return err
}
func (s *Server) gns3Projects(w http.ResponseWriter, r *http.Request) {
	if s.controller == nil {
		problem(w, 503)
		return
	}
	if r.URL.RawQuery != "" {
		problem(w, 400)
		return
	}
	var data any
	var err error
	if id := chi.URLParam(r, "project"); id != "" {
		data, err = s.controller.Topology(r.Context(), id)
	} else {
		data, err = s.controller.Projects(r.Context())
	}
	if err == gns3.ErrAccess {
		problem(w, 403)
		return
	}
	if err != nil {
		problem(w, 502)
		return
	}
	send(w, 200, data)
}
