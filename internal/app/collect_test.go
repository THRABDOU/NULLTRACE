package app

import (
	"context"
	"nulltrace/internal/inventory"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollectionRejectsInventoryBeforeDial(t *testing.T) {
	site := inventory.Site{Name: "lab", Scopes: []string{"192.0.2.1"}, Devices: []inventory.Device{{ID: "a", Address: "198.51.100.1", Port: 22, Vendor: "cisco-ios"}}}
	report, err := CollectDevice(context.Background(), site, "a", "lab", []byte("synthetic-secret"), "missing-known-hosts")
	if err == nil || report.Mode != "" || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatal("invalid site reached collection")
	}
}

func TestFailedConnectionHasPersistableMissingEvidence(t *testing.T) {
	site := inventory.Site{Name: "lab", Scopes: []string{"192.0.2.1"}, Devices: []inventory.Device{{ID: "a", Address: "192.0.2.1", Port: 22, Vendor: "cisco-ios"}}}
	// A nonexistent known_hosts file is rejected before dialing any address.
	result, err := CollectDevice(context.Background(), site, "a", "lab", []byte("synthetic"), filepath.Join(t.TempDir(), "absent"))
	if err == nil || result.Status != "failed" {
		t.Fatal("expected failed attempt")
	}
	if e := ValidateStoredReport(CollectionReport(result)); e != nil {
		t.Fatal(e)
	}
	if !result.Device.Trunks.ObservedAt.IsZero() {
		t.Fatal("invented observation time")
	}
}
