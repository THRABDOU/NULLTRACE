package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"golang.org/x/term"
	"nulltrace/internal/app"
	"nulltrace/internal/inventory"
	"nulltrace/internal/storage"
)

// phase2 returns handled=false for commands owned by the existing CLI.
func phase2(args []string, out, stderr io.Writer) (code int, handled bool) {
	if len(args) == 0 {
		return 0, false
	}
	if args[0] != "site" && args[0] != "device" && args[0] != "collect" {
		return 0, false
	}
	fail := func(err error, c int) (int, bool) { fmt.Fprintln(stderr, "error:", err); return c, true }
	usageErr := errors.New("invalid inventory/collection arguments; see help")
	fs := flag.NewFlagSet("phase2", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("file", "", "input site file")
	output := fs.String("out", "", "new output file")
	name := fs.String("name", "", "site name")
	scope := fs.String("scope", "", "comma-separated authorized scope")
	id := fs.String("device", "", "device ID")
	address := fs.String("address", "", "numeric management address")
	vendor := fs.String("vendor", "cisco-ios", "explicit device profile")
	topologyName := fs.String("topology-name", "", "owner-verified CDP identity")
	port := fs.Uint("port", 22, "SSH port")
	user := fs.String("user", "", "SSH username")
	hosts := fs.String("known-hosts", "", "verified OpenSSH known_hosts file")
	approved := fs.Bool("authorized", false, "confirm current owner authorization for this target/profile")
	persist := fs.String("persist-site", "", "persist normalized result to this database site UUID")
	rest := args[1:]
	setDevice := args[0] == "device" && len(rest) > 0 && rest[0] == "set"
	if args[0] == "site" || args[0] == "device" {
		if len(rest) == 0 {
			return fail(usageErr, 2)
		}
		expected := "create"
		if args[0] == "device" {
			expected = "add"
			if setDevice {
				expected = "set"
			}
		}
		if rest[0] != expected {
			return fail(usageErr, 2)
		}
		rest = rest[1:]
	}
	if fs.Parse(rest) != nil || fs.NArg() != 0 {
		return fail(usageErr, 2)
	}
	allowed := map[string]map[string]bool{
		"site":    {"out": true, "name": true, "scope": true},
		"device":  {"file": true, "out": true, "device": true, "address": true, "port": true, "vendor": true, "topology-name": true},
		"collect": {"file": true, "device": true, "user": true, "known-hosts": true, "authorized": true, "persist-site": true},
	}
	valid := true
	vendorSet, topologySet := false, false
	if setDevice {
		delete(allowed["device"], "address")
		delete(allowed["device"], "port")
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "vendor" {
			vendorSet = true
		}
		if f.Name == "topology-name" {
			topologySet = true
		}
		if !allowed[args[0]][f.Name] {
			valid = false
		}
	})
	if !valid {
		return fail(usageErr, 2)
	}
	if *persist != "" && !storage.ValidID(*persist) {
		return fail(usageErr, 2)
	}
	if args[0] == "site" {
		if *output == "" || *name == "" || *scope == "" {
			return fail(usageErr, 2)
		}
		s := inventory.Site{Name: *name, Scopes: strings.Split(*scope, ","), Devices: []inventory.Device{}}
		if err := inventory.SaveNew(*output, s); err != nil {
			return fail(err, 1)
		}
		fmt.Fprintln(out, "Site inventory created; no connections made.")
		return 0, true
	}
	if *file == "" || *id == "" {
		return fail(usageErr, 2)
	}
	site, err := inventory.Load(*file)
	if err != nil {
		return fail(err, 1)
	}
	if args[0] == "device" {
		if setDevice {
			if !vendorSet && !topologySet {
				return fail(usageErr, 2)
			}
			found := false
			for i := range site.Devices {
				if site.Devices[i].ID == *id {
					if vendorSet {
						site.Devices[i].Vendor = *vendor
					}
					if topologySet {
						site.Devices[i].TopologyName = *topologyName
					}
					found = true
				}
			}
			if !found || *output == "" || site.Validate() != nil {
				return fail(usageErr, 2)
			}
			if e := inventory.SaveNew(*output, site); e != nil {
				return fail(e, 1)
			}
			fmt.Fprintln(out, "Device profile and topology mapping saved; no connections made.")
			return 0, true
		}
		if *output == "" || *address == "" || *port == 0 || *port > 65535 {
			return fail(usageErr, 2)
		}
		if err := site.Add(inventory.Device{ID: *id, Address: *address, Port: uint16(*port), Vendor: *vendor, TopologyName: *topologyName}); err != nil {
			return fail(err, 1)
		}
		if err := inventory.SaveNew(*output, site); err != nil {
			return fail(err, 1)
		}
		fmt.Fprintln(out, "Device inventory created; no connections made.")
		return 0, true
	}
	if !*approved || *user == "" || *hosts == "" {
		return fail(errors.New("collection requires --authorized, --user and --known-hosts"), 2)
	}
	if _, _, err := site.Target(*id); err != nil {
		return fail(err, 1)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fail(errors.New("password requires an interactive terminal; redirected input is not accepted"), 1)
	}
	if *persist != "" {
		db, e := storage.Open(context.Background(), setting("DATABASE_URL"))
		if e != nil {
			return fail(e, 1)
		}
		saved, e := db.ImportSite(context.Background(), site)
		db.Close()
		if e != nil || saved != *persist {
			return fail(errors.New("database site must match the authorized inventory"), 1)
		}
	}
	fmt.Fprint(stderr, "SSH password (not echoed): ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(stderr)
	if err != nil {
		return fail(errors.New("cannot read terminal password"), 1)
	}
	defer clear(password)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	report, err := app.CollectDevice(ctx, site, *id, *user, password, *hosts)
	if *persist != "" && report.Mode != "" {
		db, saveErr := storage.Open(ctx, setting("DATABASE_URL"))
		if saveErr != nil {
			return fail(saveErr, 1)
		}
		job, saveErr := db.Save(ctx, *persist, app.CollectionReport(report))
		db.Close()
		if saveErr != nil {
			return fail(saveErr, 1)
		}
		fmt.Fprintln(stderr, "Saved job:", job)
	}
	if report.Mode != "" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if enc.Encode(report) != nil {
			return fail(errors.New("cannot write collection result"), 1)
		}
	}
	if err != nil {
		return fail(err, 1)
	}
	if report.Status != "complete" {
		return 1, true
	}
	return 0, true
}
