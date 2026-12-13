package transport

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"nulltrace/internal/adapters/ciscoios"
	"nulltrace/internal/domain"
)

// All server data/credentials/host keys in this test are synthetic, ephemeral,
// and restricted to a listener on the IPv4 loopback interface.
func testServer(t *testing.T, mode string) (Options, <-chan string) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	commands := make(chan string, 10)
	var wg sync.WaitGroup
	done := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(4 * time.Second))
		cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			if c.User() != "lab" || string(p) != "synthetic-password" {
				return nil, errors.New("synthetic authentication rejected")
			}
			return nil, nil
		}}
		cfg.AddHostKey(signer)
		server, channels, reqs, err := ssh.NewServerConn(conn, cfg)
		if err != nil {
			return
		}
		defer server.Close()
		go ssh.DiscardRequests(reqs)
		for incoming := range channels {
			if incoming.ChannelType() != "session" {
				incoming.Reject(ssh.UnknownChannelType, "unsupported")
				continue
			}
			ch, requests, err := incoming.Accept()
			if err != nil {
				return
			}
			defer ch.Close()
			for req := range requests {
				switch req.Type {
				case "pty-req":
					req.Reply(true, nil)
				case "shell":
					req.Reply(true, nil)
					if mode == "bad-prompt" {
						io.WriteString(ch, "router(config)#\n")
						continue
					}
					io.WriteString(ch, "Synthetic test banner\r\nlab#")
					reader := bufio.NewReader(ch)
					for {
						command, e := reader.ReadString('\n')
						if e != nil {
							return
						}
						command = strings.TrimSpace(command)
						commands <- command
						switch mode {
						case "disconnect":
							return
						case "timeout":
							<-time.After(time.Second)
							return
						case "oversize":
							io.WriteString(ch, strings.Repeat("X", MaxOutput+1))
							continue
						case "unsupported":
							io.WriteString(ch, command+"\r\n% Invalid input detected\r\nlab#")
							continue
						case "secret":
							io.WriteString(ch, command+"\r\npassword synthetic-never-export\r\nlab#")
							continue
						}
						file := "trunk-a.txt"
						if command == "show cdp neighbors" {
							file = "neighbors-a.txt"
						}
						data, e := os.ReadFile(filepath.Join("..", "app", "testdata", "ciscoios", file))
						if e != nil {
							return
						}
						io.WriteString(ch, command+"\r\n")
						if mode == "paged" {
							split := strings.IndexByte(string(data), '\n') + 1
							ch.Write(data[:split])
							io.WriteString(ch, "--More--")
							b, e := reader.ReadByte()
							if e != nil || b != ' ' {
								return
							}
							ch.Write(data[split:])
						} else {
							ch.Write(data)
						}
						io.WriteString(ch, "lab#")
					}
				default:
					req.Reply(false, nil)
				}
			}
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("test server did not shut down")
		}
		wg.Wait()
	})
	path := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(path, []byte(knownhosts.Line([]string{ln.Addr().String()}, signer.PublicKey())+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return Options{Address: ln.Addr().String(), User: "lab", Password: []byte("synthetic-password"), KnownHosts: path, Timeout: 2 * time.Second}, commands
}
func localScope(t *testing.T) domain.Scope {
	t.Helper()
	s, e := domain.NewScope([]string{"127.0.0.1"})
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestSSHCollection(t *testing.T) {
	for _, mode := range []string{"normal", "paged", "unsupported", "secret"} {
		t.Run(mode, func(t *testing.T) {
			options, commands := testServer(t, mode)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			s, err := Open(ctx, localScope(t), options)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			d, err := ciscoios.Collect(ctx, s, "sw-a", "SW-A", "controlled_ssh_test")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "normal" || mode == "paged" {
				if d.Trunks.Completeness != domain.Complete || d.NeighborObservation.Completeness != domain.Complete || len(d.Interfaces) != 1 {
					t.Fatalf("not parsed: %+v", d)
				}
			} else {
				if d.Trunks.Completeness == domain.Complete || len(d.Interfaces) != 0 {
					t.Fatal("unsafe evidence accepted")
				}
			}
			if <-commands != "show interfaces trunk" || <-commands != "show cdp neighbors" {
				t.Fatal("unexpected command")
			}
			if _, err := s.Run(ctx, "configure terminal"); err != ErrCommand {
				t.Fatal("write command accepted")
			}
			if strings.Contains(d.Trunks.Reason, "synthetic-never-export") {
				t.Fatal("secret leaked")
			}
		})
	}
}
func TestSSHFailures(t *testing.T) {
	for _, mode := range []string{"wrong-password", "wrong-key", "unknown-key", "disconnect", "oversize", "timeout", "cancel", "bad-prompt"} {
		t.Run(mode, func(t *testing.T) {
			serverMode := mode
			if mode == "cancel" {
				serverMode = "timeout"
			}
			o, _ := testServer(t, serverMode)
			if mode == "wrong-password" {
				o.Password = []byte("wrong-synthetic-password")
			}
			if mode == "wrong-key" || mode == "unknown-key" {
				data := []byte{}
				if mode == "wrong-key" {
					_, k, _ := ed25519.GenerateKey(rand.Reader)
					signer, _ := ssh.NewSignerFromKey(k)
					data = []byte(knownhosts.Line([]string{o.Address}, signer.PublicKey()) + "\n")
				}
				if err := os.WriteFile(o.KnownHosts, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "timeout" || mode == "bad-prompt" {
				o.Timeout = 200 * time.Millisecond
			}
			s, err := Open(ctx, localScope(t), o)
			if mode == "bad-prompt" {
				if err != context.DeadlineExceeded {
					t.Fatalf("malformed prompt: %v", err)
				}
				return
			}
			if mode == "wrong-password" {
				if err != ErrAuthentication {
					t.Fatalf("auth: %v", err)
				}
				return
			}
			if mode == "wrong-key" || mode == "unknown-key" {
				if err != ErrHostKey {
					t.Fatalf("key: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if mode == "cancel" {
				time.AfterFunc(50*time.Millisecond, cancel)
			}
			_, err = s.Run(ctx, "show interfaces trunk")
			if err == nil {
				t.Fatal("failure accepted")
			}
			if mode == "oversize" && err != ErrLimit {
				t.Fatalf("limit: %v", err)
			}
			if mode == "cancel" && err != context.Canceled {
				t.Fatalf("cancel: %v", err)
			}
			if mode == "timeout" && err != context.DeadlineExceeded {
				t.Fatalf("timeout: %v", err)
			}
			if strings.Contains(err.Error(), "synthetic-password") {
				t.Fatal("secret in error")
			}
		})
	}
}
func TestRejectScopeBeforeNetwork(t *testing.T) {
	for _, address := range []string{"example.invalid:22", "192.0.2.1:22", "[::ffff:127.0.0.1]:22"} {
		if _, err := Open(context.Background(), localScope(t), Options{Address: address, User: "lab", Password: []byte("synthetic"), Timeout: time.Second}); err == nil {
			t.Fatal("out-of-scope target accepted")
		}
	}
}
