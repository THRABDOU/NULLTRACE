// Package transport provides a bounded SSH shell. All errors are safe fixed
// messages: server banners, credentials and raw device replies never enter errors.
package transport

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"nulltrace/internal/domain"
)

var (
	ErrHostKey        = errors.New("SSH host key unknown, changed, or revoked")
	ErrAuthentication = errors.New("SSH authentication or negotiation failed")
	ErrConnection     = errors.New("SSH connection failed or disconnected")
	ErrProtocol       = errors.New("unsupported SSH CLI prompt or response")
	ErrLimit          = errors.New("SSH output or pagination limit exceeded")
	ErrCommand        = errors.New("command is not in the read-only profile")
)

const MaxOutput = 64 * 1024

type Options struct {
	Address    string
	User       string
	Password   []byte
	KnownHosts string
	Timeout    time.Duration
}
type Session struct {
	client   *ssh.Client
	session  *ssh.Session
	conn     net.Conn
	input    io.WriteCloser
	output   io.Reader
	prompt   string
	stop     func() bool
	mu       sync.Mutex
	deadline time.Time
}

var promptPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}[>#]$`)

func Open(ctx context.Context, scope domain.Scope, o Options) (*Session, error) {
	host, port, e := net.SplitHostPort(o.Address)
	if e != nil || port == "" {
		return nil, ErrConnection
	}
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	if portErr != nil || portNumber == 0 {
		return nil, ErrConnection
	}
	address, e := scope.Authorize(host)
	if e != nil {
		return nil, e
	}
	if o.Timeout <= 0 || o.Timeout > time.Minute || len(o.User) == 0 || len(o.User) > 64 || len(o.Password) == 0 || len(o.Password) > 1024 {
		return nil, ErrAuthentication
	}
	for _, c := range o.User {
		if c < 33 || c > 126 {
			return nil, ErrAuthentication
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	verify, e := knownhosts.New(o.KnownHosts)
	if e != nil {
		return nil, ErrHostKey
	}
	checkedHostKey := false
	keyFailed := false
	cfg := &ssh.ClientConfig{User: o.User, Auth: []ssh.AuthMethod{ssh.Password(string(o.Password))}, HostKeyCallback: func(h string, a net.Addr, k ssh.PublicKey) error {
		checkedHostKey = true
		if err := verify(h, a, k); err != nil {
			keyFailed = true
			return ErrHostKey
		}
		return nil
	}}
	algorithms := ssh.SupportedAlgorithms()
	cfg.Config = ssh.Config{KeyExchanges: algorithms.KeyExchanges, Ciphers: algorithms.Ciphers, MACs: algorithms.MACs}
	cfg.HostKeyAlgorithms = algorithms.HostKeys
	dialer := net.Dialer{Timeout: o.Timeout}
	conn, e := dialer.DialContext(ctx, "tcp", net.JoinHostPort(address.String(), port))
	if e != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrConnection
	}
	deadline := time.Now().Add(o.Timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	sc, ch, requests, e := ssh.NewClientConn(conn, o.Address, cfg)
	if e != nil {
		stop()
		conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !time.Now().Before(deadline) {
			return nil, context.DeadlineExceeded
		}
		if keyFailed {
			return nil, ErrHostKey
		}
		if ne, ok := e.(net.Error); ok && ne.Timeout() {
			return nil, context.DeadlineExceeded
		}
		if checkedHostKey {
			return nil, ErrAuthentication
		}
		return nil, ErrConnection
	}
	client := ssh.NewClient(sc, ch, requests)
	session, e := client.NewSession()
	if e != nil {
		stop()
		client.Close()
		return nil, ErrConnection
	}
	s := &Session{client: client, session: session, conn: conn, stop: stop, deadline: deadline}
	s.input, e = session.StdinPipe()
	if e != nil {
		s.Close()
		return nil, ErrConnection
	}
	s.output, e = session.StdoutPipe()
	if e != nil {
		s.Close()
		return nil, ErrConnection
	}
	session.Stderr = rejectWriter{}
	if e = session.RequestPty("vt100", 24, 160, ssh.TerminalModes{ssh.ECHO: 0}); e != nil {
		s.Close()
		return nil, ErrProtocol
	}
	if e = session.Shell(); e != nil {
		s.Close()
		return nil, ErrProtocol
	}
	_, e = s.readFrame(ctx, true)
	if e != nil {
		s.Close()
		return nil, e
	}
	return s, nil
}

type rejectWriter struct{}

func (rejectWriter) Write(p []byte) (int, error) { return 0, ErrProtocol }
func (s *Session) Close() error                  { s.stop(); return s.client.Close() }

// Run is intentionally an allowlist, not an arbitrary CLI execution facility.
func (s *Session) Run(ctx context.Context, command string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if command != "show interfaces trunk" && command != "show cdp neighbors" {
		return "", ErrCommand
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	stop := context.AfterFunc(ctx, func() { s.conn.Close() })
	defer stop()
	if _, err := io.WriteString(s.input, command+"\n"); err != nil {
		return "", ErrConnection
	}
	output, err := s.readFrame(ctx, false)
	if err != nil {
		s.Close()
		return "", err
	}
	output = strings.TrimPrefix(output, command+"\n")
	return output, nil
}
func (s *Session) readFrame(ctx context.Context, initial bool) (string, error) {
	var out bytes.Buffer
	pages := 0
	received := 0
	var one [1]byte
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := s.output.Read(one[:])
		if n > 0 {
			received += n
			if received > MaxOutput {
				return "", ErrLimit
			}
			c := one[0]
			if c == '\r' {
				continue
			}
			if c < 32 && c != '\n' && c != '\t' && c != 8 {
				return "", ErrProtocol
			}
			if c == 8 {
				continue
			} // Common pager erase sequences; any residue fails parsing.
			out.WriteByte(c)
			if out.Len() > MaxOutput {
				return "", ErrLimit
			}
			b := out.Bytes()
			if bytes.HasSuffix(b, []byte("--More--")) {
				pages++
				if initial || pages > 32 {
					return "", ErrLimit
				}
				out.Truncate(out.Len() - len("--More--"))
				if _, e := io.WriteString(s.input, " "); e != nil {
					return "", ErrConnection
				}
				continue
			}
			if c == '#' || c == '>' {
				line := strings.TrimSpace(string(b[bytes.LastIndexByte(b, '\n')+1:]))
				if initial && promptPattern.MatchString(line) {
					s.prompt = line
					return "", nil
				}
				if !initial && line == s.prompt {
					end := bytes.LastIndexByte(b, '\n')
					if end < 0 {
						return "", nil
					}
					return strings.TrimLeft(string(b[:end+1]), "\n"), nil
				}
			}
		}
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			if !s.deadline.IsZero() && !time.Now().Before(s.deadline) {
				return "", context.DeadlineExceeded
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return "", context.DeadlineExceeded
			}
			return "", ErrConnection
		}
	}
}
