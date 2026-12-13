package main

import (
	"bytes"
	"context"
	"nulltrace/internal/app"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryCLIValidation(t *testing.T) {
	for _, args := range [][]string{{"snapshot", "baseline"}, {"history", "delete", "--site", "bad", "--confirm"}, {"report", "export", "--format", "xml"}, {"history", "migrate", "--password", "hidden"}} {
		var out, err bytes.Buffer
		if code := run(args, &out, &err); code != 2 {
			t.Fatal(args, code)
		}
		if bytes.Contains(err.Bytes(), []byte("hidden")) {
			t.Fatal("argument leaked")
		}
	}
}
func TestReportFile(t *testing.T) {
	r, _ := app.RunOffline(context.Background(), "matching")
	path := filepath.Join(t.TempDir(), "report.html")
	j := app.SavedJob{Report: r}
	if e := writeReport(path, "html", j); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(path)
	if writeReport(path, "html", j) == nil {
		t.Fatal("overwrote export")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("changed export")
	}
}
