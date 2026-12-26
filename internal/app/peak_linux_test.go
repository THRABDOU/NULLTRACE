package app

import (
	"os"
	"strconv"
	"syscall"
	"testing"
)

// Invoke once per fresh process. Maxrss includes the Go runtime and fixtures.
func TestAuditPeakRSS(t *testing.T) {
	size := os.Getenv("NULLTRACE_PEAK_DEVICES")
	if size == "" {
		t.Skip("set NULLTRACE_PEAK_DEVICES to enable peak RSS measurement")
	}
	n, err := strconv.Atoi(size)
	if err != nil || (n != 16 && n != 64 && n != 256 && n != 1024) {
		t.Fatal("choose 16, 64, 256 or 1024 devices")
	}
	checkScaleAudit(t, scaleInventory(t, n))
	var usage syscall.Rusage
	if err = syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	t.Logf("devices=%d peak_rss_kib=%d", n, usage.Maxrss)
}
