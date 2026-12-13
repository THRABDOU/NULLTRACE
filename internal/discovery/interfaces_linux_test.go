//go:build linux

package discovery

import (
	"net"
	"testing"
)

type fixtureAddress string

func (a fixtureAddress) Network() string { return "fixture" }
func (a fixtureAddress) String() string  { return string(a) }
func TestLinuxSuggestionsNeverAuthorize(t *testing.T) {
	interfaces := []net.Interface{{Name: "synthetic", Flags: net.FlagUp}, {Name: "down"}, {Name: "loopback", Flags: net.FlagUp | net.FlagLoopback}}
	r := suggestionsFrom(interfaces, func(in net.Interface) ([]net.Addr, error) {
		if in.Name != "synthetic" {
			t.Fatal("read excluded interface")
		}
		return []net.Addr{fixtureAddress("192.0.2.7/29"), fixtureAddress("fe80::1/64"), fixtureAddress("bad"), fixtureAddress("2001:db8::1/64")}, nil
	})
	if len(r) != 2 || r[0].Authorized || r[1].Authorized || r[0].Prefix != "192.0.2.0/29" {
		t.Fatal(r)
	}
}
