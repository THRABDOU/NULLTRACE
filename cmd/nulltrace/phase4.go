package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"golang.org/x/term"
	"io"
	"nulltrace/internal/app"
	"nulltrace/internal/discovery"
	"nulltrace/internal/inventory"
	"nulltrace/internal/jobs"
	"nulltrace/internal/storage"
	"os"
	"os/signal"
	"strings"
	"time"
)

func phase4(args []string, out, stderr io.Writer) (int, bool) {
	if len(args) == 0 || (args[0] != "discover" && args[0] != "collect-site" && args[0] != "jobs") {
		return 0, false
	}
	fail := func(e error, code int) (int, bool) { fmt.Fprintln(stderr, "error:", e); return code, true }
	bad := errors.New("invalid Phase 4 arguments; see docs/DISCOVERY.md")
	emit := func(v any) (int, bool) {
		if json.NewEncoder(out).Encode(v) != nil {
			return fail(errors.New("cannot write result"), 1)
		}
		return 0, true
	}
	if len(args) == 2 && args[0] == "discover" && args[1] == "suggest" {
		v, e := discovery.Suggestions()
		if e != nil {
			return fail(e, 1)
		}
		return emit(v)
	}
	if len(args) < 2 {
		return fail(bad, 2)
	}
	command := args[0] + " " + args[1]
	fs := flag.NewFlagSet("phase4", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("file", "", "inventory")
	scope := fs.String("scope", "", "explicit requested scope")
	port := fs.Uint("port", 22, "one approved TCP port")
	workers := fs.Int("workers", 4, "maximum concurrency")
	rate := fs.Int("rate", 4, "starts per second")
	queue := fs.Int("queue", 16, "queue capacity")
	approval := fs.String("approval", "", "preview fingerprint")
	authorized := fs.Bool("authorized", false, "owner approves these targets, profile and current time window")
	siteID := fs.String("site", "", "database site UUID")
	ids := fs.String("devices", "", "explicit inventory keys")
	user := fs.String("user", "", "SSH user")
	hosts := fs.String("known-hosts", "", "verified keys")
	output := fs.String("inventory-out", "", "new merged inventory file")
	id := fs.String("id", "", "job UUID")
	common := "file workers rate queue"
	allowed := map[string]string{"discover preview": common + " scope port", "discover run": common + " scope port approval authorized site inventory-out", "collect-site preview": common + " devices", "collect-site run": common + " devices approval authorized site user known-hosts", "jobs show": "site id", "jobs cancel": "site id", "jobs recover": "site"}
	flags, ok := allowed[command]
	if !ok || fs.Parse(args[2:]) != nil || fs.NArg() != 0 {
		return fail(bad, 2)
	}
	valid := true
	fs.Visit(func(f *flag.Flag) {
		found := false
		for _, n := range strings.Fields(flags) {
			if n == f.Name {
				found = true
			}
		}
		if !found {
			valid = false
		}
	})
	if !valid {
		return fail(bad, 2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if args[0] == "jobs" {
		if !storage.ValidID(*siteID) || (args[1] != "recover" && !storage.ValidID(*id)) {
			return fail(bad, 2)
		}
		db, e := storage.Open(ctx, setting("DATABASE_URL"))
		if e != nil {
			return fail(e, 1)
		}
		defer db.Close()
		switch args[1] {
		case "show":
			v, e := db.Execution(ctx, *siteID, *id)
			if e != nil {
				return fail(e, 1)
			}
			return emit(v)
		case "cancel":
			e = db.RequestCancel(ctx, *siteID, *id)
		case "recover":
			e = db.Recover(ctx, *siteID)
		}
		if e != nil {
			return fail(e, 1)
		}
		return emit("Job operation recorded.")
	}
	site, e := inventory.Load(*file)
	if e != nil {
		return fail(e, 1)
	}
	limits := jobs.Limits{Workers: *workers, Queue: *queue, Rate: *rate, Timeout: 2 * time.Second}
	if args[0] == "collect-site" {
		limits.Timeout = 30 * time.Second
	}
	if limits.Validate() != nil || *port < 1 || *port > 65535 {
		return fail(bad, 2)
	}
	var dp discovery.Plan
	var cp app.CollectionPlan
	request := app.ExecutionRequest{}
	if args[0] == "discover" {
		dp, e = discovery.Preview(site, strings.Split(*scope, ","), uint16(*port), limits)
		request.Kind = "discovery"
		request.Scope = dp.Scope
		request.Approval = dp.Approval
		for _, t := range dp.Targets {
			request.Targets = append(request.Targets, app.ExecutionTarget{ID: t.InventoryID, Address: t.Address, Port: t.Port})
		}
	} else {
		cp, e = app.PreviewCollection(site, strings.Split(*ids, ","), limits)
		request.Kind = "collection"
		request.Scope = site.Scopes
		request.Approval = cp.Approval
		for _, key := range cp.IDs {
			t, _, _ := site.Target(key)
			request.Targets = append(request.Targets, app.ExecutionTarget{ID: key, Address: t.Address, Port: t.Port})
		}
	}
	if e != nil {
		return fail(e, 2)
	}
	if args[1] == "preview" {
		if args[0] == "discover" {
			return emit(dp)
		}
		return emit(cp)
	}
	if !*authorized || *approval != request.Approval || !storage.ValidID(*siteID) {
		return fail(errors.New("run requires --authorized, the current preview --approval and --site UUID"), 2)
	}
	var password []byte
	if args[0] == "collect-site" {
		if *user == "" || *hosts == "" {
			return fail(bad, 2)
		}
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return fail(errors.New("password requires an interactive terminal"), 1)
		}
		fmt.Fprint(stderr, "SSH password (not echoed): ")
		password, e = term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(stderr)
		if e != nil {
			return fail(errors.New("cannot read terminal password"), 1)
		}
		defer clear(password)
	}
	db, e := storage.Open(ctx, setting("DATABASE_URL"))
	if e != nil {
		return fail(e, 1)
	}
	defer db.Close()
	saved, e := db.ImportSite(ctx, site)
	if e != nil || saved != *siteID {
		return fail(errors.New("database site must match inventory"), 1)
	}
	lease, e := db.BeginExecution(ctx, *siteID, request)
	if e != nil {
		return fail(e, 1)
	}
	defer lease.Close()
	fmt.Fprintln(stderr, "Job:", lease.ID())
	if e = lease.Start(ctx); e != nil {
		return fail(e, 1)
	}
	workCtx, finishWatch := app.WatchCancellation(ctx, lease)
	defer finishWatch()
	var report any
	var runErr error
	unsuccessful := false
	if args[0] == "discover" {
		r, err := discovery.Run(workCtx, site, dp.Scope, uint16(*port), limits, *approval, true, discovery.TCP{})
		runErr = err
		unsuccessful = r.Status != "completed"
		finishWatch()
		saveCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		e = lease.FinishDiscovery(saveCtx, r)
		cancel()
		report = r
		if e == nil && *output != "" {
			merged, mergeErr := discovery.Merge(site, r)
			if mergeErr != nil {
				e = mergeErr
			} else {
				e = inventory.SaveNew(*output, merged)
			}
		}
	} else {
		service, _ := app.NewCollectionService(limits)
		r, err := service.Collect(workCtx, cp, true, app.SSHCollector{User: *user, Password: password, KnownHosts: *hosts})
		runErr = err
		unsuccessful = r.CollectionStatus != "complete"
		finishWatch()
		saveCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		e = lease.FinishCollection(saveCtx, r)
		cancel()
		report = r
	}
	if e != nil {
		return fail(e, 1)
	}
	code, _ := emit(struct {
		JobID  string `json:"job_id"`
		Report any    `json:"report"`
	}{lease.ID(), report})
	if runErr != nil || unsuccessful {
		return 1, true
	}
	return code, true
}
