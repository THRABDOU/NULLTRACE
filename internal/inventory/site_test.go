package inventory

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInventory(t *testing.T) {
	s := Site{Name: "lab", Scopes: []string{"192.0.2.0/29"}}
	d := Device{ID: "sw-a", Address: "192.0.2.1", Port: 22, Vendor: "cisco-ios"}
	if s.Add(d) != nil {
		t.Fatal("valid device rejected")
	}
	if s.Add(d) == nil {
		t.Fatal("duplicate accepted")
	}
	bad := d
	bad.ID = "sw-b"
	bad.Address = "192.0.2.8"
	if s.Add(bad) == nil || len(s.Devices) != 1 {
		t.Fatal("out-of-scope mutation accepted")
	}
	path := filepath.Join(t.TempDir(), "lab.site.json")
	if SaveNew(path, s) != nil {
		t.Fatal("save failed")
	}
	if SaveNew(path, s) == nil {
		t.Fatal("overwrote inventory")
	}
	got, err := Load(path)
	if err != nil || len(got.Devices) != 1 {
		t.Fatal("round trip failed")
	}
	if _, _, err := got.Target("sw-b"); err == nil {
		t.Fatal("cross-site target accepted")
	}
	got.Scopes = []string{"198.51.100.1"}
	if _, _, err := got.Target("sw-a"); err == nil {
		t.Fatal("stale scope not revalidated")
	}
	for _, data := range []string{`{}`, `{"name":"lab","scopes":["192.0.2.1"],"scopes":["198.51.100.1"]}`, `{"name":"lab","scopes":["192.0.2.1"],"password":"synthetic"}`, `null`, `{} {}`, string(make([]byte, 65537))} {
		os.WriteFile(path, []byte(data), 0600)
		if _, err := Load(path); err == nil {
			t.Fatal("malformed inventory accepted")
		}
	}
}
