package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"nulltrace/internal/api"
	"nulltrace/internal/team"
	"nulltrace/web"
)

// The standalone demo has only lifecycle and redacted Team View controls.
// It never constructs the operator API or reads a database URL.
func demoHandler(host, instance string, ping, stop func(), sharing *team.Manager) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if r.Host != host || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/demo/ping", "/demo/exit", "/demo/team":
			if r.URL.IsAbs() || r.URL.RawPath != "" || r.URL.RawQuery != "" || r.Method != http.MethodPost || len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-Nulltrace-Demo") != instance {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if r.URL.Path == "/demo/team" {
				api.DemoTeam(w, r, sharing)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			if r.URL.Path == "/demo/exit" {
				stop()
			} else {
				ping()
			}
			return
		case "/":
			if r.Method == http.MethodGet && r.URL.RawQuery != "demo=1&desktop="+instance {
				http.Redirect(w, r, "/?demo=1&desktop="+instance, http.StatusFound)
				return
			}
		case "/launch":
			http.NotFound(w, r)
			return
		}
		if !web.Serve(w, r) {
			http.NotFound(w, r)
		}
	})
}

func demo(out, stderr io.Writer) int {
	if !web.Embedded {
		fmt.Fprintln(stderr, "The demo needs a dashboard build. From the source folder run node scripts/launcher.mjs demo.")
		return 2
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(stderr, "Cannot start the demo. Check that local connections are allowed.")
		return 1
	}
	err = serveDemo(ctx, listener, 3*time.Minute, func(url string) {
		fmt.Fprintln(out, "NULLTRACE demo:", url)
		fmt.Fprintln(out, "Choose Exit demo in the browser or press Ctrl+C here to stop.")
		go func() {
			if err := browserCommand(url).Run(); err != nil {
				fmt.Fprintln(stderr, "Open the demo address above in your browser.")
			}
		}()
	})
	if err != nil {
		fmt.Fprintln(stderr, "The local demo stopped unexpectedly:", err)
		return 1
	}
	return 0
}

func serveDemo(ctx context.Context, listener net.Listener, idle time.Duration, launch func(string)) error {
	host := listener.Addr().String()
	instance := rand.Text()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	alive := make(chan struct{}, 1)
	ping := func() {
		select {
		case alive <- struct{}{}:
		default:
		}
	}
	var sharing team.Manager
	sharing.Configure(os.Getenv("NULLTRACE_TEAM_ADDR"), os.Getenv("NULLTRACE_TEAM_CERT"), os.Getenv("NULLTRACE_TEAM_KEY"))
	defer sharing.Stop()
	server := &http.Server{
		Handler:           demoHandler(host, instance, ping, stop, &sharing),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second,
		MaxHeaderBytes: 16384,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	timer := time.NewTimer(idle)
	defer timer.Stop()
	launch("http://" + host + "/?demo=1&desktop=" + instance)
	for {
		select {
		case <-alive:
			timer.Reset(idle)
			continue
		case err := <-done:
			return err
		case <-timer.C:
		case <-ctx.Done():
		}
		// Let the exit request finish before closing the browser connection.
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			server.Close()
		}
		err := <-done
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
