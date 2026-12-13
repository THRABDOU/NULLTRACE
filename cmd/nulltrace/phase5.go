package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"nulltrace/internal/app"
	"nulltrace/internal/storage"
	"os"
	"os/signal"
)

func investigate(args []string, out, stderr io.Writer) int {
	fs := flag.NewFlagSet("investigate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	site := fs.String("site", "", "site UUID")
	offline := fs.String("offline", "", "embedded scenario")
	input := fs.String("input", "", "structured case file")
	show := fs.String("show", "", "saved incident UUID")
	if fs.Parse(args) != nil || fs.NArg() != 0 || (*site == "") == (*offline == "") || (*show == "") == (*input == "") || (*show != "" && !storage.ValidID(*show)) || (*site != "" && !storage.ValidID(*site)) || (*offline != "" && *show != "") {
		fmt.Fprintln(stderr, "invalid investigation arguments, see help")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var in app.Incident
	var result app.Investigation
	var err error
	if *input != "" {
		in, err = app.LoadIncident(*input)
		if err != nil {
			fmt.Fprintln(stderr, app.ErrIncident)
			return 2
		}
	}
	if *offline != "" {
		r, e := app.RunOffline(ctx, *offline)
		if e != nil {
			fmt.Fprintln(stderr, e)
			return 2
		}
		result, err = app.Investigate(ctx, in, app.SavedJob{Report: r}, nil)
	} else {
		db, e := storage.Open(ctx, setting("DATABASE_URL"))
		if e != nil {
			fmt.Fprintln(stderr, e)
			return 1
		}
		defer db.Close()
		if *show != "" {
			result, err = db.Incident(ctx, *site, *show)
		} else {
			var id string
			id, result, err = db.Investigate(ctx, *site, in)
			if err == nil {
				fmt.Fprintln(stderr, "Saved incident", id)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if result.Write(out) != nil {
		fmt.Fprintln(stderr, "cannot export investigation")
		return 1
	}
	return 0
}
