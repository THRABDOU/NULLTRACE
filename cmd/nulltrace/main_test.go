package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nulltrace/internal/app"
	"nulltrace/internal/domain"
	"nulltrace/web"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	bad := filepath.Join(dir, "synthetic-secret.json")
	if err := os.WriteFile(bad, []byte(`{"password":"synthetic-secret"}`), 0600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"version", []string{"version"}, 0, "nulltrace dev\n"},
		{"help", []string{"help"}, 0, usage},
		{"short help", []string{"-h"}, 0, usage},
		{"long help", []string{"--help"}, 0, usage},
		{"invalid demo argument", []string{"demo", "--listen"}, 2, ""},
		{"unknown", []string{"synthetic-secret"}, 2, ""},
		{"extra version arg", []string{"version", "synthetic-secret"}, 2, ""},
		{"reject server credential argument", []string{"serve", "--password", "synthetic-secret"}, 2, ""},
		{"check defaults", []string{"config", "check"}, 0, "Configuration valid (local settings only; no connections made).\n"},
		{"check example", []string{"config", "check", filepath.Join("..", "..", "config.example.json")}, 0, "Configuration valid (local settings only; no connections made).\n"},
		{"invalid file", []string{"config", "check", bad}, 1, ""},
		{"missing file", []string{"config", "check", filepath.Join(dir, "missing")}, 1, ""},
		{"empty path", []string{"config", "check", ""}, 2, ""},
		{"extra check arg", []string{"config", "check", bad, "extra"}, 2, ""},
	}
	if !web.Embedded {
		for _, args := range [][]string{nil, {"demo"}} {
			if run(args, &bytes.Buffer{}, &bytes.Buffer{}) != 2 {
				t.Fatal("CLI-only build must reject demo startup")
			}
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			if code := run(tt.args, &out, &stderr); code != tt.code {
				t.Fatalf("exit %d, want %d", code, tt.code)
			}
			if out.String() != tt.out {
				t.Fatalf("stdout %q, want %q", out.String(), tt.out)
			}
			if (stderr.Len() != 0) != (tt.code != 0) {
				t.Fatalf("unexpected stderr: %q", stderr.String())
			}
			if strings.Contains(out.String()+stderr.String(), "synthetic-secret") {
				t.Fatal("output leaked arguments or config")
			}
		})
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestOutputFailure(t *testing.T) {
	if code := run([]string{"version"}, failedWriter{}, &bytes.Buffer{}); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
}

func TestOfflineCLI(t *testing.T) {
	for _, tc := range []struct {
		name    string
		outcome domain.Outcome
	}{
		{"matching", domain.Pass}, {"mismatch", domain.Fail}, {"incomplete", domain.Unknown}, {"exception", domain.Excepted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			code := run([]string{"audit", "--offline", tc.name, "--json"}, &out, &stderr)
			if code != 0 || stderr.Len() != 0 {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			var report app.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if report.Mode != "OFFLINE" || report.SourceKind != "synthetic_fixture" || report.Assessment != tc.outcome {
				t.Fatal("misleading JSON output")
			}
			if tc.outcome == domain.Unknown && (report.Findings[0].OnlyA != nil || report.Findings[0].OnlyB != nil) {
				t.Fatal("unknown difference represented as known empty set")
			}
			out.Reset()
			if code := run([]string{"audit", "--offline", tc.name}, &out, &stderr); code != 0 {
				t.Fatalf("text code=%d", code)
			}
			if !strings.Contains(out.String(), "OFFLINE - SYNTHETIC FIXTURES ONLY") || !strings.Contains(out.String(), string(tc.outcome)) || !strings.Contains(out.String(), "Evidence:") {
				t.Fatal("missing output provenance")
			}
		})
	}
}

func TestOfflineUsageAndOutputFailures(t *testing.T) {
	for _, args := range [][]string{
		{"audit"}, {"audit", "--live", "synthetic-secret"}, {"audit", "--offline"},
		{"audit", "--offline", "synthetic-secret"}, {"audit", "--offline", "matching", "--bad"},
		{"audit", "--offline", "matching", "--json", "extra"},
	} {
		var out, stderr bytes.Buffer
		if code := run(args, &out, &stderr); code != 2 {
			t.Fatalf("code=%d, want 2", code)
		}
		if out.Len() != 0 || strings.Contains(stderr.String(), "synthetic-secret") {
			t.Fatal("unsafe invalid-command output")
		}
	}
	for _, args := range [][]string{{"audit", "--offline", "matching"}, {"audit", "--offline", "matching", "--json"}, {"audit", "--offline", "list"}} {
		if code := run(args, failedWriter{}, &bytes.Buffer{}); code != 1 {
			t.Fatalf("write failure exit=%d", code)
		}
	}
	var out bytes.Buffer
	if code := run([]string{"audit", "--offline", "list"}, &out, &bytes.Buffer{}); code != 0 || !strings.HasPrefix(out.String(), "OFFLINE synthetic scenarios:") || !strings.Contains(out.String(), "mismatch") {
		t.Fatal("scenario list failed")
	}
}
func TestSettingPrecedence(t *testing.T) {
	t.Setenv("NETDOCTOR_TEST_SETTING", "legacy")
	if setting("TEST_SETTING") != "legacy" {
		t.Fatal("legacy setting unavailable")
	}
	t.Setenv("NULLTRACE_TEST_SETTING", "new")
	if setting("TEST_SETTING") != "new" {
		t.Fatal("new setting ignored")
	}
	t.Setenv("NULLTRACE_TEST_SETTING", "")
	if setting("TEST_SETTING") != "" {
		t.Fatal("empty setting unexpectedly fell back")
	}
}
