package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestInventoryCLI(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.site.json")
	b := filepath.Join(dir, "b.site.json")
	for _, args := range [][]string{
		{"site", "create", "--out", a, "--name", "lab", "--scope", "192.0.2.0/29"},
		{"device", "add", "--file", a, "--out", b, "--device", "sw-a", "--address", "192.0.2.1"},
	} {
		var out, stderr bytes.Buffer
		if code := run(args, &out, &stderr); code != 0 {
			t.Fatalf("exit=%d: %s", code, stderr.String())
		}
	}
	for _, args := range [][]string{
		{"collect", "--file", b, "--device", "sw-a"},
		{"collect", "--file", b, "--device", "sw-a", "--password", "synthetic-secret"},
		{"device", "add", "--file", a, "--out", b, "--device", "sw-b", "--address", "198.51.100.1"},
	} {
		var out, stderr bytes.Buffer
		if code := run(args, &out, &stderr); code == 0 {
			t.Fatal("invalid usage accepted")
		}
		if bytes.Contains(stderr.Bytes(), []byte("synthetic-secret")) {
			t.Fatal("secret echoed")
		}
	}
}
