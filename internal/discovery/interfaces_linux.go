//go:build linux

package discovery

import (
	"net"
	"net/netip"
	"sort"
)

type Suggestion struct {
	Interface  string `json:"interface"`
	Prefix     string `json:"prefix"`
	Authorized bool   `json:"authorized"`
}

// Suggestions reads metadata only: no probes, subprocesses or privileges.
func Suggestions() ([]Suggestion, error) {
	interfaces, e := net.Interfaces()
	if e != nil {
		return nil, ErrInvalid
	}
	return suggestionsFrom(interfaces, func(in net.Interface) ([]net.Addr, error) { return in.Addrs() }), nil
}
func suggestionsFrom(interfaces []net.Interface, addressesFor func(net.Interface) ([]net.Addr, error)) []Suggestion {
	result := []Suggestion{}
	for _, in := range interfaces {
		if in.Flags&net.FlagUp == 0 || in.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, e := addressesFor(in)
		if e != nil {
			continue
		}
		for _, raw := range addresses {
			p, e := netip.ParsePrefix(raw.String())
			if e != nil || p.Addr().IsLinkLocalUnicast() {
				continue
			}
			result = append(result, Suggestion{Interface: in.Name, Prefix: p.Masked().String()})
			if len(result) >= 64 {
				return result
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Interface+result[i].Prefix < result[j].Interface+result[j].Prefix
	})
	return result
}
