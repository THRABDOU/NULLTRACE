package domain

import "testing"

func TestScopeEnumeration(t *testing.T) {
	for _, tc := range []struct {
		entries []string
		count   int
	}{{[]string{"192.0.2.0/29"}, 6}, {[]string{"192.0.2.0/31"}, 2}, {[]string{"192.0.2.0"}, 1}, {[]string{"2001:db8::/126"}, 4}, {[]string{"192.0.2.0/29", "192.0.2.1"}, 6}} {
		s, e := NewScope(tc.entries)
		if e != nil {
			t.Fatal(e)
		}
		addresses := s.Targets()
		if len(addresses) != tc.count {
			t.Fatal(tc, len(addresses))
		}
		for _, a := range addresses {
			if _, e = s.Authorize(a.String()); e != nil {
				t.Fatal("enumerated unauthorized address")
			}
		}
	}
	if len((Scope{}).Targets()) != 0 {
		t.Fatal("zero scope enumerated addresses")
	}
}
