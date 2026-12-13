package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"nulltrace/internal/app"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/storage"
	"os"
	"os/signal"
	"strings"
	"time"
)

func phase3(args []string, out, stderr io.Writer) (int, bool) {
	if len(args) == 0 || (args[0] != "history" && args[0] != "snapshot" && args[0] != "report") {
		return 0, false
	}
	fail := func(e error, code int) (int, bool) { fmt.Fprintln(stderr, "error:", e); return code, true }
	bad := errors.New("invalid history arguments; see docs/HISTORY.md")
	if len(args) < 2 {
		return fail(bad, 2)
	}
	fs := flag.NewFlagSet("history", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	site := fs.String("site", "", "site UUID")
	id := fs.String("id", "", "job/snapshot UUID")
	file := fs.String("file", "", "inventory file")
	offline := fs.String("offline", "", "synthetic scenario")
	from := fs.String("from", "", "old snapshot")
	to := fs.String("to", "", "new snapshot")
	label := fs.String("label", "", "baseline label")
	approved := fs.Bool("approved", false, "owner approves baseline")
	format := fs.String("format", "json", "json or html")
	output := fs.String("output", "", "new report path")
	limit := fs.Int("limit", 50, "page size")
	offset := fs.Int("offset", 0, "offset")
	confirm := fs.Bool("confirm", false, "confirm job deletion")
	key := args[0] + " " + args[1]
	allowed := map[string]string{"history migrate": "", "history import": " file", "history record": " site offline", "history delete": " site id confirm", "snapshot list": " site limit offset", "snapshot baseline": " site id label approved", "snapshot compare": " site from to", "report export": " site id format output"}
	flags, ok := allowed[key]
	if !ok || fs.Parse(args[2:]) != nil || fs.NArg() != 0 {
		return fail(bad, 2)
	}
	valid := true
	fs.Visit(func(f *flag.Flag) {
		found := false
		for _, n := range splitFlags(flags) {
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
	if key != "history migrate" && key != "history import" && !storage.ValidID(*site) {
		return fail(bad, 2)
	}
	switch key {
	case "history import":
		if *file == "" {
			return fail(bad, 2)
		}
	case "history record":
		if *offline == "" {
			return fail(bad, 2)
		}
	case "history delete":
		if !*confirm || !storage.ValidID(*id) {
			return fail(bad, 2)
		}
	case "snapshot baseline":
		if !*approved || *label == "" || !storage.ValidID(*id) {
			return fail(bad, 2)
		}
	case "snapshot compare":
		if !storage.ValidID(*from) || !storage.ValidID(*to) {
			return fail(bad, 2)
		}
	case "snapshot list":
		if *limit < 1 || *limit > 100 || *offset < 0 || *offset > 100000 {
			return fail(bad, 2)
		}
	case "report export":
		if !storage.ValidID(*id) || *output == "" || (*format != "json" && *format != "html") {
			return fail(bad, 2)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	dsn := setting("DATABASE_URL")
	if key == "history migrate" {
		if e := storage.Migrate(ctx, dsn); e != nil {
			return fail(e, 1)
		}
		fmt.Fprintln(out, "Database migrations applied.")
		return 0, true
	}
	db, e := storage.Open(ctx, dsn)
	if e != nil {
		return fail(e, 1)
	}
	defer db.Close()
	var result any
	switch key {
	case "history import":
		var v inventory.Site
		v, e = inventory.Load(*file)
		if e == nil {
			result, e = db.ImportSite(ctx, v)
		}
	case "history record":
		var r app.Report
		r, e = app.RunOffline(ctx, *offline)
		if e == nil {
			result, e = db.Save(ctx, *site, r)
		}
	case "history delete":
		e = db.DeleteJob(ctx, *site, *id)
		result = "Deleted job and dependent history."
	case "snapshot list":
		result, e = db.Snapshots(ctx, *site, *limit, *offset)
	case "snapshot baseline":
		e = db.Baseline(ctx, *site, *id, *label)
		result = "Explicit baseline selected."
	case "snapshot compare":
		var a, b domain.Snapshot
		a, e = db.Snapshot(ctx, *site, *from)
		if e == nil {
			b, e = db.Snapshot(ctx, *site, *to)
		}
		if e == nil {
			result = domain.CompareSnapshots(a, b)
		}
	case "report export":
		var j app.SavedJob
		j, e = db.Job(ctx, *site, *id)
		if e == nil {
			e = writeReport(*output, *format, j)
		}
		result = "Report exported."
	}
	if e != nil {
		return fail(e, 1)
	}
	if json.NewEncoder(out).Encode(result) != nil {
		return fail(errors.New("cannot write result"), 1)
	}
	return 0, true
}
func splitFlags(s string) []string {
	return strings.Fields(s)
}
func writeReport(path, format string, j app.SavedJob) error {
	if e := app.ValidateStoredReport(j.Report); e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return errors.New("cannot create new report file")
	}
	e = app.ExportReport(f, format, j)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		os.Remove(path)
		return errors.New("cannot write report")
	}
	return nil
}
