package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"time"

	"golang.org/x/term"
	"nulltrace/internal/api"
	"nulltrace/internal/app"
	"nulltrace/internal/config"
	"nulltrace/internal/discovery"
	"nulltrace/internal/storage"
	"nulltrace/web"
)

func serve(args []string, out, stderr io.Writer) int {
	fail := func(msg string) int { fmt.Fprintln(stderr, msg); return 1 }
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	open := fs.Bool("open", false, "open the embedded dashboard with automatic sign-in")
	supervised := fs.Bool("watch-stdin", false, "stop when the desktop launcher closes its pipe")
	addr := fs.String("listen", "", "numeric loopback address")
	liveSite := fs.String("live-site", "", "approved site UUID")
	approval := fs.String("approval", "", "approved preview hash")
	user := fs.String("user", "", "SSH username")
	hosts := fs.String("known-hosts", "", "verified host keys")
	if fs.Parse(args) != nil || fs.NArg() != 0 || (*user == "") != (*hosts == "") || (*liveSite == "") != (*approval == "") || (*user != "" && *liveSite == "") || (*liveSite != "" && (!storage.ValidID(*liveSite) || !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(*approval))) {
		fmt.Fprintln(stderr, "invalid server arguments")
		return 2
	}
	token := setting("API_TOKEN")
	auto := *open || (web.Embedded && token == "")
	if *open && !web.Embedded {
		return fail("--open requires a dashboard build")
	}
	if auto && token == "" {
		var key [32]byte
		rand.Read(key[:])
		token = hex.EncodeToString(key[:])
	}
	if *addr == "" {
		cfg, e := config.Load("")
		if e != nil {
			return fail("cannot load server settings")
		}
		*addr = cfg.ListenAddress
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *supervised {
		go func() {
			_, _ = io.Copy(io.Discard, os.Stdin)
			stop()
		}()
	}
	db, e := storage.Open(ctx, setting("DATABASE_URL"))
	if e != nil {
		return fail("cannot open local database")
	}
	defer db.Close()
	access := app.LiveAccess{Site: *liveSite, Approval: *approval}
	if *liveSite != "" {
		if _, e = db.Inventory(ctx, *liveSite); e != nil {
			return fail("approved site unavailable")
		}
		if *user == "" {
			access.Probe = discovery.TCP{}
		} else {
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return fail("SSH credentials require a terminal")
			}
			fmt.Fprint(stderr, "Session SSH password (hidden): ")
			password, e := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(stderr)
			defer clear(password)
			if e != nil || len(password) == 0 {
				return fail("could not read session password")
			}
			access.Collector = app.SSHCollector{User: *user, KnownHosts: *hosts, Password: password}
		}
	}
	handler, e := api.New(*addr, token, db, access)
	if e != nil {
		return fail(e.Error())
	}
	defer handler.Close()
	handler.ConfigureTeam(os.Getenv("NULLTRACE_TEAM_ADDR"), os.Getenv("NULLTRACE_TEAM_CERT"), os.Getenv("NULLTRACE_TEAM_KEY"))
	if e = handler.ConfigureGNS3(os.Getenv("NULLTRACE_GNS3_URL"), os.Getenv("NULLTRACE_GNS3_AUTH")); e != nil {
		return fail(e.Error())
	}
	listener, e := net.Listen("tcp", *addr)
	if e != nil {
		return fail("cannot bind local API")
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16384, ErrorLog: log.New(io.Discard, "", 0)}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	fmt.Fprintln(out, "Local NULLTRACE API listening on", listener.Addr())
	if auto {
		launchCtx, cancel := context.WithCancel(ctx)
		finished := make(chan struct{})
		go func() { defer close(finished); openDashboard(launchCtx, *addr, handler, stderr) }()
		defer func() { cancel(); <-finished }()
	}
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if server.Shutdown(shutdown) != nil {
			server.Close()
		}
		e = <-done
	case e = <-done:
	}
	if e != nil && !errors.Is(e, http.ErrServerClosed) {
		return fail("local API stopped unexpectedly")
	}
	return 0
}
