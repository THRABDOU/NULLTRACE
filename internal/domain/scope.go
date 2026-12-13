package domain

import (
	"errors"
	"net/netip"
	"slices"
)

// Scope is an immutable authorization boundary, not a discovery instruction.
// Its zero value authorizes nothing. Construction resolves no DNS and enumerates
// no addresses; Targets explicitly enumerates for previews. Limits count
// overlapping prefixes conservatively more than once.
type Scope struct{ prefixes []netip.Prefix }

const MaxScopeAddresses = 4096
const MaxScopeEntries = 64

func NewScope(entries []string) (Scope, error) {
	invalid := errors.New("scope requires numeric unicast IPs or canonical CIDRs within the address limit")
	if len(entries) == 0 || len(entries) > MaxScopeEntries {
		return Scope{}, invalid
	}
	var result Scope
	total := 0
	for _, entry := range entries {
		p, err := netip.ParsePrefix(entry)
		if err != nil {
			a, e := netip.ParseAddr(entry)
			if e != nil {
				return Scope{}, invalid
			}
			p = netip.PrefixFrom(a, a.BitLen())
		}
		a := p.Addr()
		if !validTarget(a) || p != p.Masked() {
			return Scope{}, invalid
		}
		hostBits := a.BitLen() - p.Bits()
		if hostBits > 12 {
			return Scope{}, invalid
		}
		total += 1 << hostBits
		if total > MaxScopeAddresses {
			return Scope{}, invalid
		}
		result.prefixes = append(result.prefixes, p)
	}
	return result, nil
}

// Authorize accepts only a numeric address in the approved scope. It returns a
// typed address so later transports need not re-resolve attacker-controlled DNS.
func (s Scope) Authorize(target string) (netip.Addr, error) {
	a, err := netip.ParseAddr(target)
	if err == nil && validTarget(a) {
		for _, p := range s.prefixes {
			if p.Contains(a) {
				return a, nil
			}
		}
	}
	return netip.Addr{}, errors.New("target is invalid or outside the authorized scope")
}

func validTarget(a netip.Addr) bool {
	return a.IsValid() && a.Zone() == "" && !a.Is4In6() && !a.IsUnspecified() && !a.IsMulticast() && a != netip.MustParseAddr("255.255.255.255")
}

// Targets excludes IPv4 subnet/broadcast endpoints except explicit hosts and /31.
func (s Scope) Targets() []netip.Addr {
	result := []netip.Addr{}
	for _, p := range s.prefixes {
		n := 1 << (p.Addr().BitLen() - p.Bits())
		for i, a := 0, p.Addr(); i < n; i, a = i+1, a.Next() {
			if a.Is4() && p.Bits() < 31 && (i == 0 || i == n-1) {
				continue
			}
			if validTarget(a) {
				result = append(result, a)
			}
		}
	}
	slices.SortFunc(result, func(a, b netip.Addr) int { return a.Compare(b) })
	return slices.Compact(result)
}
