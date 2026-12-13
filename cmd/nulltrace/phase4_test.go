package main

import (
	"bytes"
	"nulltrace/internal/inventory"
	"path/filepath"
	"testing"
)

func TestPhase4PreviewAndApproval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "site.json")
	if e := inventory.SaveNew(path, inventory.Site{Name: "fixture", Scopes: []string{"192.0.2.0/29"}}); e != nil {
		t.Fatal(e)
	}
	var out, stderr bytes.Buffer
	if code := run([]string{"discover", "preview", "--file", path, "--scope", "192.0.2.0/29"}, &out, &stderr); code != 0 || !bytes.Contains(out.Bytes(), []byte("approval")) {
		t.Fatal(code, stderr.String())
	}
	for _, args := range [][]string{{"discover", "run", "--file", path, "--scope", "192.0.2.0/29"}, {"discover", "preview", "--file", path, "--scope", "198.51.100.1"}, {"jobs", "cancel", "--site", "bad", "--id", "bad"}, {"collect-site", "run", "--password", "synthetic-private"}} {
		out.Reset()
		stderr.Reset()
		if code := run(args, &out, &stderr); code != 2 {
			t.Fatal(args, code, stderr.String())
		}
		if bytes.Contains(stderr.Bytes(), []byte("synthetic-private")) {
			t.Fatal("argument echoed")
		}
	}
}

func TestCandidateProfileRequiresExplicitAssignment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "candidate.json")
	site := inventory.Site{Name: "fixture", Scopes: []string{"192.0.2.1"}, Devices: []inventory.Device{{ID: "candidate", Address: "192.0.2.1", Port: 22, Vendor: "unverified"}}}
	if e := inventory.SaveNew(path, site); e != nil {
		t.Fatal(e)
	}
	var out, stderr bytes.Buffer
	next := filepath.Join(dir, "named.json")
	if code := run([]string{"device", "set", "--file", path, "--out", next, "--device", "candidate", "--topology-name", "SW-A"}, &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	saved, e := inventory.Load(next)
	if e != nil || saved.Devices[0].Vendor != "unverified" {
		t.Fatal("name assignment implicitly approved vendor")
	}
}
