package config

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Config
		bad   bool
	}{
		{name: "defaults", input: `{}`, want: Defaults()},
		{name: "partial", input: `{"log_level":"debug"}`, want: Config{"127.0.0.1:8080", "debug"}},
		{name: "IPv6 and CRLF", input: "{\r\n\"listen_address\":\"[::1]:9090\",\r\n\"log_level\":\"warn\"\r\n}\r\n", want: Config{"[::1]:9090", "warn"}},
		{name: "empty", bad: true},
		{name: "null", input: `null`, bad: true},
		{name: "array", input: `[]`, bad: true},
		{name: "truncated", input: `{"log_level":`, bad: true},
		{name: "unknown", input: `{"password":"synthetic-secret"}`, bad: true},
		{name: "unknown sensitive key", input: `{"synthetic-secret":"x"}`, bad: true},
		{name: "case mismatch", input: `{"Log_Level":"info"}`, bad: true},
		{name: "duplicate", input: `{"log_level":"info","log_level":"debug"}`, bad: true},
		{name: "null field", input: `{"log_level":null}`, bad: true},
		{name: "object field", input: `{"log_level":{}}`, bad: true},
		{name: "numeric field", input: `{"log_level":1}`, bad: true},
		{name: "trailing object", input: `{} {}`, bad: true},
		{name: "trailing garbage", input: `{} garbage`, bad: true},
		{name: "all interfaces", input: `{"listen_address":"0.0.0.0:8080"}`, bad: true},
		{name: "public address", input: `{"listen_address":"192.0.2.1:8080"}`, bad: true},
		{name: "IPv6 unspecified", input: `{"listen_address":"[::]:8080"}`, bad: true},
		{name: "hostname", input: `{"listen_address":"localhost:8080"}`, bad: true},
		{name: "zero port", input: `{"listen_address":"127.0.0.1:0"}`, bad: true},
		{name: "large port", input: `{"listen_address":"127.0.0.1:65536"}`, bad: true},
		{name: "zone", input: `{"listen_address":"[::1%zone]:8080"}`, bad: true},
		{name: "secret value", input: `{"log_level":"synthetic-secret"}`, bad: true},
		{name: "max size", input: `{}` + strings.Repeat(" ", maxBytes-2), want: Defaults()},
		{name: "oversized", input: `{}` + strings.Repeat(" ", maxBytes-1), bad: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decode(strings.NewReader(tt.input))
			if (err != nil) != tt.bad {
				t.Fatalf("decode error = %v, want error %v", err, tt.bad)
			}
			if tt.bad {
				if got != (Config{}) {
					t.Fatal("invalid input returned usable settings")
				}
				if strings.Contains(err.Error(), "synthetic-secret") {
					t.Fatal("error exposed input content")
				}
			} else if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	// Both platform conventions are isolated from the developer's real config.
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	path, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "nulltrace", "config.json") {
		t.Fatalf("unexpected default path: %s", path)
	}
	if got, err := Load(""); err != nil || got != Defaults() {
		t.Fatalf("missing default: %+v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("loading defaults created a directory")
	}
	if _, err := Load(path); err == nil {
		t.Fatal("explicit missing file accepted")
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("directory accepted")
	}
	legacy := filepath.Join(dir, "netdoctor", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{"log_level":"warn"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(""); err != nil || got.LogLevel != "warn" {
		t.Fatalf("legacy file: %+v, %v", got, err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("explicit path used legacy fallback")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"log_level":"error"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(""); err != nil || got.LogLevel != "error" {
		t.Fatalf("default file: %+v, %v", got, err)
	}
	if got, err := Load(path); err != nil || got.LogLevel != "error" {
		t.Fatalf("explicit file: %+v, %v", got, err)
	}
	if err := os.WriteFile(path, []byte(`{"listen_address":"0.0.0.0:8080"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(""); err == nil {
		t.Fatal("invalid default silently ignored")
	}
}

func TestExampleConfig(t *testing.T) {
	got, err := Load(filepath.Join("..", "..", "config.example.json"))
	if err != nil || got != Defaults() {
		t.Fatalf("example: %+v, %v", got, err)
	}
}

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) { return 0, errors.New("synthetic-secret") }

func TestReadError(t *testing.T) {
	_, err := decode(failedReader{})
	if err == nil || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatalf("unsafe read error: %v", err)
	}
}

func FuzzDecode(f *testing.F) {
	for _, seed := range []string{`{}`, `null`, `{"log_level":"info"}`, `{"listen_address":"[::1]:8080"}`, `{} {}`} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		got, err := decode(strings.NewReader(input))
		if err == nil && got.Validate() != nil {
			t.Fatal("decoder accepted invalid settings")
		}
		if err != nil && got != (Config{}) {
			t.Fatal("decoder returned settings on error")
		}
	})
}

var _ io.Reader = failedReader{}
