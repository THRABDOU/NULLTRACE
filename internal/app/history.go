package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"strings"
	"time"
)

var ErrHistory = errors.New("history operation failed; check database configuration, site and identifiers")

type SavedJob struct {
	ID        string    `json:"id"`
	SiteID    string    `json:"site_id"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
	Report    Report    `json:"report"`
}
type History interface {
	ImportSite(context.Context, inventory.Site) (string, error)
	Save(context.Context, string, Report) (string, error)
	Job(context.Context, string, string) (SavedJob, error)
	Snapshots(context.Context, string, int, int) ([]domain.Snapshot, error)
	Snapshot(context.Context, string, string) (domain.Snapshot, error)
	Baseline(context.Context, string, string, string) error
	DeleteJob(context.Context, string, string) error
}

func UUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("system random unavailable")
	}
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ValidateStoredReport accepts only normalized, bounded data from supported paths.
func ValidateStoredReport(r Report) error {
	if !r.Complete && r.Assessment == domain.Pass {
		return ErrHistory
	}
	if r.CollectionStatus != "" && r.CollectionStatus != "complete" && r.CollectionStatus != "partial" && r.CollectionStatus != "failed" && r.CollectionStatus != "canceled" {
		return ErrHistory
	}
	if len(r.Devices) == 0 || len(r.Devices) > 256 || len(r.Findings) > 4096 {
		return ErrHistory
	}
	if (r.Mode != "OFFLINE" || r.SourceKind != "synthetic_fixture") && (r.Mode != "LIVE" || r.SourceKind != "live_ssh") {
		return ErrHistory
	}
	ids := map[string]bool{}
	observations := map[string]bool{}
	switch r.Assessment {
	case domain.Pass, domain.Fail, domain.Unknown, domain.Excepted:
	default:
		return ErrHistory
	}
	for _, d := range r.Devices {
		if d.ID == "" || ids[d.ID] || len(d.Interfaces) > 128 || len(d.Neighbors) > 128 {
			return ErrHistory
		}
		ids[d.ID] = true
		for _, o := range []domain.Observation{d.Trunks, d.NeighborObservation} {
			if o.DeviceID != d.ID || o.SourceKind != r.SourceKind || o.ID == "" || observations[o.ID] || o.ParserVersion == "" || (o.ObservedAt.IsZero() && o.Completeness != domain.Missing) {
				return ErrHistory
			}
			observations[o.ID] = true
			if r.Complete && o.Completeness != domain.Complete {
				return ErrHistory
			}
			if r.CollectionStatus == "complete" && o.Completeness != domain.Complete {
				return ErrHistory
			}
			switch o.Completeness {
			case domain.Complete, domain.Partial, domain.Missing, domain.Unsupported:
			default:
				return ErrHistory
			}
		}
		ports := map[string]bool{}
		for _, p := range d.Interfaces {
			if p.Name == "" || ports[p.Name] || len(p.AllowedVLANs) > 4094 {
				return ErrHistory
			}
			ports[p.Name] = true
			for _, v := range p.AllowedVLANs {
				if v == 0 || v > 4094 {
					return ErrHistory
				}
			}
			for _, ref := range p.Evidence {
				if ref.ObservationID != d.Trunks.ID || ref.Line < 1 {
					return ErrHistory
				}
			}
		}
		for _, n := range d.Neighbors {
			if n.Evidence.ObservationID != d.NeighborObservation.ID || n.Evidence.Line < 1 {
				return ErrHistory
			}
		}
	}
	for _, f := range r.Findings {
		if f.ID == "" || f.RuleID == "" || f.RuleVersion == "" {
			return ErrHistory
		}
		switch f.Outcome {
		case domain.Pass, domain.Fail, domain.Unknown, domain.Excepted:
		default:
			return ErrHistory
		}
		for _, ref := range f.Evidence {
			if !observations[ref.ObservationID] || ref.Line < 1 {
				return ErrHistory
			}
		}
	}
	b, e := json.Marshal(r)
	if e != nil || len(b) > 4<<20 {
		return ErrHistory
	}
	for _, marker := range []string{"password", "secret", "community", "private key", "authorization:", "token"} {
		if strings.Contains(strings.ToLower(string(b)), marker) {
			return errors.New("sensitive marker in normalized report; persistence/export refused")
		}
	}
	return nil
}
func CollectionReport(c Collection) Report {
	return Report{CollectionStatus: c.Status, Mode: "LIVE", SourceKind: "live_ssh", Assessment: domain.Unknown, Complete: false, Devices: []domain.Device{c.Device}, Findings: []domain.Finding{}, Limitations: []string{"Collection only; cross-device audit is inconclusive. Experimental adapter; physical compatibility unvalidated."}}
}

func ExportReport(w io.Writer, format string, j SavedJob) error {
	if err := ValidateStoredReport(j.Report); err != nil {
		return err
	}
	switch format {
	case "json":
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(j)
	case "html":
		return writeAuditHTML(w, j)
	default:
		return errors.New("report format must be json or html")
	}
}
