package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"nulltrace/internal/app"
	"nulltrace/internal/config"
	"nulltrace/web"
)

// A development build is not a public release. Release automation may set this
// with -ldflags '-X main.version=...'.
var version = "dev"

func setting(name string) string {
	if value, ok := os.LookupEnv("NULLTRACE_" + name); ok {
		return value
	}
	return os.Getenv("NETDOCTOR_" + name)
}

const usage = `NULLTRACE — Network Diagnostic Engine
Trace the unseen.
Experimental local network diagnostics
Usage:
  nulltrace demo  (dashboard builds also open the demo with no arguments)
  nulltrace serve [--open] [--listen 127.0.0.1:8080] [--live-site <UUID> --approval <hash> [--user <name> --known-hosts <file>]]
  nulltrace investigate --offline <scenario> --input <case.json>
  nulltrace investigate --site <UUID> --input <case.json>
  nulltrace investigate --site <UUID> --show <incident-UUID>
  nulltrace version
  nulltrace config check [path]
  nulltrace audit --offline list
  nulltrace audit --offline <scenario> [--json]
  nulltrace help
  nulltrace discover suggest
  nulltrace discover preview --file <site-file> --scope <IP-or-CIDR,...> [--port 22]
  nulltrace discover run --file <site-file> --scope <scope> --site <UUID> --approval <preview-hash> --authorized
  nulltrace collect-site preview --file <site-file> --devices <id,...>
  nulltrace collect-site run --file <site-file> --devices <id,...> --site <UUID> --approval <preview-hash> --authorized --user <user> --known-hosts <verified-file>
  nulltrace jobs show --site <UUID> --id <job-UUID>
  nulltrace jobs cancel --site <UUID> --id <job-UUID>
  nulltrace jobs recover --site <UUID>
  nulltrace device set --file <site-file> --out <new-file> --device <id> [--vendor cisco-ios] [--topology-name <verified-CDP-name>]
  nulltrace history migrate
  nulltrace history import --file <site-file>
  nulltrace history record --site <UUID> --offline <scenario>
  nulltrace snapshot list --site <UUID>
  nulltrace snapshot baseline --site <UUID> --id <UUID> --label <label> --approved
  nulltrace snapshot compare --site <UUID> --from <UUID> --to <UUID>
  nulltrace report export --site <UUID> --id <job-UUID> --format <json|html> --output <new-file>
  nulltrace history delete --site <UUID> --id <job-UUID> --confirm
  nulltrace site create --out <new-file> --name <name> --scope <IP-or-CIDR,...>
  nulltrace device add --file <site-file> --out <new-file> --device <id> --address <IP> [--port 22]
  nulltrace collect --file <site-file> --device <id> --user <user> --known-hosts <verified-file> --authorized

config check validates local settings only; it makes no network connections.
audit --offline uses embedded synthetic fixtures; it never contacts devices.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if (len(args) == 0 && web.Embedded) || (len(args) == 1 && args[0] == "demo") {
		return demo(stdout, stderr)
	}
	if len(args) > 0 && args[0] == "serve" {
		return serve(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "investigate" {
		return investigate(args[1:], stdout, stderr)
	}
	if code, handled := phase4(args, stdout, stderr); handled {
		return code
	}
	if code, handled := phase3(args, stdout, stderr); handled {
		return code
	}
	if code, handled := phase2(args, stdout, stderr); handled {
		return code
	}
	if len(args) == 1 {
		switch args[0] {
		case "version":
			if _, err := fmt.Fprintf(stdout, "nulltrace %s\n", version); err != nil {
				return 1
			}
			return 0
		case "help", "-h", "--help":
			if _, err := io.WriteString(stdout, usage); err != nil {
				return 1
			}
			return 0
		}
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "config" && args[1] == "check" {
		path := ""
		if len(args) == 3 {
			path = args[2]
			if path == "" {
				fmt.Fprintln(stderr, "error: configuration path must not be empty")
				return 2
			}
		}
		if _, err := config.Load(path); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		if _, err := fmt.Fprintln(stdout, "Configuration valid (local settings only; no connections made)."); err != nil {
			return 1
		}
		return 0
	}
	if (len(args) == 3 || (len(args) == 4 && args[3] == "--json")) && args[0] == "audit" && args[1] == "--offline" {
		if args[2] == "list" && len(args) == 3 {
			names, err := app.ScenarioNames()
			if err != nil {
				fmt.Fprintln(stderr, "error:", err)
				return 1
			}
			if _, err := fmt.Fprintln(stdout, "OFFLINE synthetic scenarios:\n"+strings.Join(names, "\n")); err != nil {
				return 1
			}
			return 0
		}
		report, err := app.RunOffline(context.Background(), args[2])
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			if errors.Is(err, app.ErrUnknownScenario) {
				return 2
			}
			return 1
		}
		if len(args) == 4 {
			encoder := json.NewEncoder(stdout)
			encoder.SetIndent("", "  ")
			err = encoder.Encode(report)
		} else {
			_, err = io.WriteString(stdout, offlineText(report))
		}
		if err != nil {
			return 1
		}
		// A finding is a successful evaluation, not a command failure. Callers
		// inspect assessment/complete/outcomes, including UNKNOWN and EXCEPTED.
		return 0
	}
	// Do not echo arbitrary arguments: a mistaken command could include a secret.
	fmt.Fprintln(stderr, "error: missing or invalid command. Run nulltrace help for usage.")
	io.WriteString(stderr, usage)
	return 2
}

func offlineText(r app.Report) string {
	var out strings.Builder
	fmt.Fprintln(&out, "OFFLINE - SYNTHETIC FIXTURES ONLY - no devices contacted")
	fmt.Fprintf(&out, "Scenario: %s\n%s\nAssessment: %s; supplied evidence complete: %t\n", r.Scenario, r.Description, r.Assessment, r.Complete)
	for _, d := range r.Devices {
		fmt.Fprintf(&out, "\nDevice %s (%s): trunks=%s, neighbors=%s\n", d.ID, d.Name, d.Trunks.Completeness, d.NeighborObservation.Completeness)
		if d.Trunks.Reason != "" {
			fmt.Fprintf(&out, "  Trunk evidence: %s\n", d.Trunks.Reason)
		}
		if d.NeighborObservation.Reason != "" {
			fmt.Fprintf(&out, "  Neighbor evidence: %s\n", d.NeighborObservation.Reason)
		}
		for _, p := range d.Interfaces {
			fmt.Fprintf(&out, "  %s allowed VLANs: %v\n", p.Name, p.AllowedVLANs)
		}
	}
	fmt.Fprintf(&out, "\nObserved candidate links: %d\n", len(r.Graph.Links))
	for _, link := range r.Graph.Links {
		fmt.Fprintf(&out, "  %s [%s]\n", link.ID, link.Status)
	}
	for _, f := range r.Findings {
		fmt.Fprintf(&out, "\n%s v%s %s (%s)\n  Link: %s\n  %s\n", f.RuleID, f.RuleVersion, f.Outcome, f.Severity, f.LinkID, f.Summary)
		if f.Outcome == "UNKNOWN" {
			fmt.Fprintln(&out, "  VLAN difference: not evaluated (missing or ambiguous evidence).")
		} else if f.RuleID == "VLAN-002" {
			fmt.Fprintf(&out, "  Native VLANs A=%d B=%d\n", f.NativeA, f.NativeB)
		} else {
			fmt.Fprintf(&out, "  VLANs only at A: %v; only at B: %v\n", f.OnlyA, f.OnlyB)
		}
		if f.ExceptionReason != "" {
			fmt.Fprintf(&out, "  Exception: %s\n", f.ExceptionReason)
		}
		for _, e := range f.Evidence {
			fmt.Fprintf(&out, "  Evidence: %s line %d\n", e.ObservationID, e.Line)
		}
		fmt.Fprintf(&out, "  Next check: %s\n", f.Recommendation)
	}
	fmt.Fprintln(&out, "\nEvidence sources (fixed synthetic timestamps):")
	for _, d := range r.Devices {
		fmt.Fprintf(&out, "  %s: %s; %s; %s\n", d.Trunks.ID, d.Trunks.Command, d.Trunks.Source, d.Trunks.ObservedAt.Format("2006-01-02T15:04:05Z07:00"))
		fmt.Fprintf(&out, "  %s: %s; %s; %s\n", d.NeighborObservation.ID, d.NeighborObservation.Command, d.NeighborObservation.Source, d.NeighborObservation.ObservedAt.Format("2006-01-02T15:04:05Z07:00"))
	}
	fmt.Fprintln(&out, "\nLimitations:")
	for _, note := range r.Limitations {
		fmt.Fprintln(&out, "- "+note)
	}
	return out.String()
}
