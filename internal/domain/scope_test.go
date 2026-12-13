package domain

import (
	"strings"
	"testing"
)

func TestScopeAuthorization(t *testing.T) {
	s, err := NewScope([]string{"192.0.2.0/29", "2001:db8::/126", "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{"192.0.2.1", "192.0.2.6", "2001:db8::1", "127.0.0.1"} {
		if _, err := s.Authorize(address); err != nil {
			t.Fatalf("approved synthetic address rejected: %v", err)
		}
	}
	for _, address := range []string{"192.0.2.8", "2001:db8::4", "127.0.0.2", "example.invalid", "::ffff:192.0.2.1", "fe80::1%zone", "192.0.2.1:22", "synthetic-secret"} {
		if _, err := s.Authorize(address); err == nil || strings.Contains(err.Error(), address) {
			t.Fatal("unsafe authorization or error")
		}
	}
	if _, err := (Scope{}).Authorize("192.0.2.1"); err == nil {
		t.Fatal("zero scope authorized target")
	}
}

func TestScopeRejectsInvalidOrOversizedInput(t *testing.T) {
	for _, entries := range [][]string{nil, {""}, {"example.invalid"}, {"192.0.2.1/29"}, {"0.0.0.0/0"}, {"::/0"}, {"2001:db8::/64"}, {"224.0.0.1"}, {"255.255.255.255"}, {"::ffff:192.0.2.1"}, {"192.0.0.0/20", "198.51.100.1"}} {
		if _, err := NewScope(entries); err == nil {
			t.Fatalf("accepted invalid scope: %v", entries)
		}
	}
	if _, err := NewScope([]string{"192.0.0.0/20"}); err != nil {
		t.Fatal("4096-address boundary rejected")
	}
	entries := make([]string, 65)
	for i := range entries {
		entries[i] = "192.0.2.1"
	}
	if _, err := NewScope(entries); err == nil {
		t.Fatal("entry limit ignored")
	}
}
