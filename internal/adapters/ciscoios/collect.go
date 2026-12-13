package ciscoios

import (
	"context"
	"strings"
	"time"

	"nulltrace/internal/domain"
)

// CommandSession is implemented by the bounded SSH transport or a labeled test
// double. The adapter owns the only commands requested by this collection profile.
type CommandSession interface {
	Run(context.Context, string) (string, error)
}

func Collect(ctx context.Context, s CommandSession, id, name, source string) (domain.Device, error) {
	d := domain.Device{ID: id, Name: name}
	for _, kind := range []string{"trunks", "neighbors"} {
		command := "show interfaces trunk"
		if kind == "neighbors" {
			command = "show cdp neighbors"
		}
		obs := domain.Observation{ID: id + "/" + kind, DeviceID: id, Command: command, SourceKind: source, Source: "ssh/read-only-v1", ObservedAt: time.Now().UTC(), Completeness: domain.Complete, ParserVersion: ParserVersion}
		raw, err := s.Run(ctx, command)
		if err != nil {
			obs.Completeness = domain.Partial
			obs.Reason = "collection interrupted; raw output discarded"
			if kind == "trunks" {
				d.Trunks = obs
			} else {
				d.NeighborObservation = obs
			}
			if kind == "trunks" {
				d.NeighborObservation = domain.Observation{ID: id + "/neighbors", DeviceID: id, Command: "show cdp neighbors", SourceKind: source, Source: "ssh/read-only-v1", Completeness: domain.Missing, Reason: "not collected after session failure", ParserVersion: ParserVersion}
			}
			return d, err
		}
		// Conservative secret-line suppression happens before normalization. No raw
		// content leaves this method or is stored in reports/errors. Removal makes the
		// observation incomplete so redaction can never manufacture a passing result.
		if sensitive(raw) {
			obs.Completeness = domain.Partial
			raw = ""
		}
		if kind == "trunks" {
			d.Trunks, d.Interfaces = ParseTrunks(raw, obs)
		} else {
			d.NeighborObservation, d.Neighbors = ParseNeighbors(trimCDPPreamble(raw), obs)
		}
	}
	return d, nil
}
func sensitive(raw string) bool {
	lower := strings.ToLower(raw)
	for _, word := range []string{"password", "secret", "community", "private key", "authorization:", "token"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// Cisco's known capability-code preamble contains no neighbor observations.
// Preserve line numbers by replacing it with blank lines, never by deleting rows.
func trimCDPPreamble(raw string) string {
	lines := strings.Split(raw, "\n")
	header := -1
	for i, line := range lines {
		if strings.Join(strings.Fields(line), " ") == "Device ID Local Intrfce Holdtme Capability Platform Port ID" {
			header = i
			break
		}
	}
	if header < 0 {
		return raw
	}
	if header > 6 {
		return raw
	}
	for i := 0; i < header; i++ {
		line := strings.TrimSpace(lines[i])
		if line != "" && !strings.HasPrefix(line, "Capability Codes:") && !strings.Contains(line, " - ") {
			return raw
		}
	}
	for i := 0; i < header; i++ {
		lines[i] = ""
	}
	return strings.Join(lines, "\n")
}
