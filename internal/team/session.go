// Package team owns an optional, short-lived HTTPS listener for a redacted
// investigation. It has no reference to the operator API, storage or credentials.
package team

import (
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"sync"
	"time"
)

type Check struct {
	Rule    string `json:"rule"`
	Outcome string `json:"outcome"`
}
type Connection struct {
	A         int     `json:"a"`
	B         int     `json:"b"`
	Observed  bool    `json:"observed"`
	Suspended bool    `json:"suspended"`
	Checks    []Check `json:"checks"`
}
type Snapshot struct {
	Progress    string       `json:"progress"`
	Source      string       `json:"source"`
	Evidence    string       `json:"evidence"`
	Partial     bool         `json:"partial"`
	Nodes       int          `json:"nodes"`
	Connections []Connection `json:"connections"`
}

func (s Snapshot) valid() bool {
	switch s.Progress {
	case "Reviewing", "Investigating", "Review complete":
	default:
		return false
	}
	if (s.Source != "GNS3 wiring" && s.Source != "Audit topology") || s.Nodes < 0 || s.Nodes > 4096 || s.Connections == nil || len(s.Connections) > 512 {
		return false
	}
	switch s.Evidence {
	case "Synthetic audit", "Recorded audit":
	case "Wiring only":
		if s.Source != "GNS3 wiring" || s.Partial {
			return false
		}
	default:
		return false
	}
	for _, c := range s.Connections {
		if c.A < 0 || c.A > s.Nodes || c.B < 0 || c.B > s.Nodes || c.Checks == nil || len(c.Checks) > 2 {
			return false
		}
		if s.Evidence == "Wiring only" && (c.Observed || len(c.Checks) != 0) {
			return false
		}
		if s.Source == "GNS3 wiring" && (!c.Observed && len(c.Checks) > 0 || c.A == 0 || c.B == 0) {
			return false
		}
		for _, v := range c.Checks {
			if v.Rule != "Allowed VLANs" && v.Rule != "Native VLAN" {
				return false
			}
			switch v.Outcome {
			case "PASS", "FAIL", "UNKNOWN", "EXCEPTED":
			default:
				return false
			}
		}
	}
	return true
}

type Command struct {
	IP       string    `json:"ip,omitempty"`
	Port     uint16    `json:"port,omitempty"`
	Scope    string    `json:"scope"`
	Action   string    `json:"action"`
	Session  string    `json:"session"`
	Viewer   string    `json:"viewer"`
	Snapshot *Snapshot `json:"snapshot,omitempty"`
}
type Viewer struct {
	ID       string `json:"id"`
	Approved bool   `json:"approved"`
}
type State struct {
	Setup       *Setup   `json:"setup,omitempty"`
	Progress    string   `json:"progress"`
	Scope       string   `json:"scope"`
	Address     string   `json:"address"`
	Session     string   `json:"session"`
	Expires     int64    `json:"expires"`
	InviteUntil int64    `json:"inviteUntil"`
	Link        string   `json:"link,omitempty"`
	Viewers     []Viewer `json:"viewers"`
	Revision    int      `json:"revision"`
}
type guest struct {
	Viewer
	until time.Time
	wake  chan struct{}
}
type room struct {
	progress    string
	lease       time.Time
	scope       string
	id          string
	server      *http.Server
	until       time.Time
	timer       *time.Timer
	invite      string
	inviteUntil time.Time
	guests      map[string]*guest
	data        []byte
	revision    int
}
type Manager struct {
	mu                sync.Mutex
	address           string
	subnet            netip.Prefix
	certFile, keyFile string
	managed           bool
	current           *room
}

var ErrInvalid = errors.New("invalid Team View data")
var ErrConflict = errors.New("Team View changed")
var ErrUnavailable = errors.New("Team View requires a trusted certificate and available local address")

// Configure only records the operator-selected bind address. All interfaces,
// public addresses and hostnames are excluded. No socket opens at startup.
func (m *Manager) Configure(address, cert, key string) {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || !ap.Addr().Is4() || !ap.Addr().IsPrivate() || ap.Port() < 1024 || cert == "" || key == "" {
		return
	}
	if subnet, ok := privateInterfaces()[ap.Addr().String()]; ok {
		m.managed = false
		m.address, m.subnet, m.certFile, m.keyFile = address, subnet, cert, key
	}
}
func (m *Manager) certificate() (tls.Certificate, error) {
	if m.managed && (!privateFile(m.keyFile) || !regularFile(m.certFile)) {
		return tls.Certificate{}, ErrUnavailable
	}
	pair, err := tls.LoadX509KeyPair(m.certFile, m.keyFile)
	if err != nil {
		return pair, ErrUnavailable
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return pair, ErrUnavailable
	}
	intermediates := x509.NewCertPool()
	for _, der := range pair.Certificate[1:] {
		c, e := x509.ParseCertificate(der)
		if e != nil {
			return pair, ErrUnavailable
		}
		intermediates.AddCert(c)
	}
	host, _, _ := net.SplitHostPort(m.address)
	if _, err = leaf.Verify(x509.VerifyOptions{DNSName: host, Intermediates: intermediates}); err != nil || time.Until(leaf.NotAfter) < 30*time.Minute {
		return pair, ErrUnavailable
	}
	return pair, nil
}
func random(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

func (m *Manager) start(data []byte) error {
	host, _, _ := net.SplitHostPort(m.address)
	if m.address == "" || privateInterfaces()[host] != m.subnet {
		return ErrUnavailable
	}
	pair, err := m.certificate()
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp4", m.address)
	if err != nil {
		return ErrUnavailable
	}
	r := &room{
		lease: time.Now().Add(90 * time.Second), id: random(16),
		until: time.Now().Add(30 * time.Minute), guests: make(map[string]*guest),
		data: data, revision: 1,
	}
	r.server = &http.Server{
		Handler:           http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) { m.serve(r, w, q) }),
		ReadHeaderTimeout: 4 * time.Second,
		ReadTimeout:       6 * time.Second,
		IdleTimeout:       10 * time.Second,
		MaxHeaderBytes:    8192,
		ErrorLog:          log.New(io.Discard, "", 0),
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{pair}},
	}
	// Keep each pending request and stream on a separate bounded connection.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	r.server.Protocols = protocols
	m.current = r
	r.timer = time.AfterFunc(time.Until(r.lease), func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.current != r {
			return
		}
		m.prune(time.Now())
		if m.current == r {
			r.timer.Reset(time.Until(r.lease))
		}
	})
	go func() {
		_ = r.server.ServeTLS(&viewerListener{Listener: ln, subnet: m.subnet, slots: make(chan struct{}, 32)}, "", "")
		m.stop(r)
	}()
	return nil
}
func (m *Manager) stop(target *room) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current != nil && (target == nil || m.current == target) {
		m.stopLocked()
	}
}
func (m *Manager) Stop() { m.stop(nil) }
func (m *Manager) stopLocked() {
	r := m.current
	m.current = nil
	r.timer.Stop()
	for _, g := range r.guests {
		close(g.wake)
	}
	_ = r.server.Close()
}
func (m *Manager) prune(now time.Time) {
	r := m.current
	if r == nil {
		return
	}
	if !now.Before(r.until) || !now.Before(r.lease) {
		m.stopLocked()
		return
	}
	if !now.Before(r.inviteUntil) {
		r.invite = ""
	}
	for id, g := range r.guests {
		if !g.Approved && !now.Before(g.until) {
			delete(r.guests, id)
			close(g.wake)
		}
	}
}
func (m *Manager) state() State {
	s := State{Address: m.address, Viewers: []Viewer{}}
	if r := m.current; r != nil {
		s.Scope = r.scope
		s.Progress = r.progress
		s.Session, s.Expires, s.Revision = r.id, r.until.Unix(), r.revision
		if r.invite != "" {
			s.InviteUntil = r.inviteUntil.Unix()
		}
		for _, g := range r.guests {
			s.Viewers = append(s.Viewers, g.Viewer)
		}
		sort.Slice(s.Viewers, func(i, j int) bool { return s.Viewers[i].ID < s.Viewers[j].ID })
	}
	return s
}
func (m *Manager) Status() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prune(time.Now())
	return m.state()
}
func (m *Manager) Apply(cmd Command) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prune(time.Now())
	switch cmd.Action {
	case "setup", "request-certificate", "check-certificate":
		return m.setup(cmd)
	}
	r := m.current
	// A stale tab must learn that its session ended without reviving it.
	if cmd.Action == "heartbeat" && (r == nil || r.id != cmd.Session) {
		return m.state(), nil
	}
	if cmd.Action == "start" {
		if r != nil || cmd.Session != "" {
			return State{}, ErrConflict
		}
	} else if r == nil || cmd.Session != r.id {
		return State{}, ErrConflict
	}
	switch cmd.Action {
	case "start", "publish":
		if cmd.Scope == "" || len(cmd.Scope) > 160 || cmd.Snapshot == nil || !cmd.Snapshot.valid() {
			return State{}, ErrInvalid
		}
		data, err := json.Marshal(cmd.Snapshot)
		if err != nil || len(data) > 65536 {
			return State{}, ErrInvalid
		}
		if r == nil {
			if err = m.start(data); err != nil {
				return State{}, err
			}
			m.current.scope = cmd.Scope
		} else {
			if r.scope != cmd.Scope {
				return State{}, ErrConflict
			}
			r.data = data
			r.revision++
			for _, g := range r.guests {
				if g.Approved {
					select {
					case g.wake <- struct{}{}:
					default:
					}
				}
			}
		}
		m.current.progress = cmd.Snapshot.Progress
	case "heartbeat":
		r.lease = time.Now().Add(90 * time.Second)
		if r.lease.After(r.until) {
			r.lease = r.until
		}
	case "invite":
		if len(r.guests) >= 12 {
			return State{}, ErrConflict
		}
		r.invite = random(32)
		r.inviteUntil = time.Now().Add(2 * time.Minute)
		if r.until.Before(r.inviteUntil) {
			r.inviteUntil = r.until
		}
		s := m.state()
		s.Link = "https://" + m.address + "/#" + r.invite
		return s, nil
	case "cancel-invite":
		r.invite = ""
	case "approve", "revoke":
		g := r.guests[cmd.Viewer]
		if g == nil {
			return State{}, ErrConflict
		}
		if cmd.Action == "revoke" {
			delete(r.guests, cmd.Viewer)
			close(g.wake)
		} else if !g.Approved {
			g.Approved = true
			g.wake <- struct{}{}
		}
	case "stop":
		m.stopLocked()
	default:
		return State{}, ErrInvalid
	}
	return m.state(), nil
}
func (m *Manager) join(r *room, invite string) *guest {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prune(time.Now())
	if m.current != r || r.invite == "" || subtle.ConstantTimeCompare([]byte(r.invite), []byte(invite)) != 1 || len(r.guests) >= 12 {
		return nil
	}
	r.invite = ""
	g := &guest{Viewer: Viewer{ID: random(5)}, until: time.Now().Add(2 * time.Minute), wake: make(chan struct{}, 1)}
	r.guests[g.ID] = g
	return g
}
