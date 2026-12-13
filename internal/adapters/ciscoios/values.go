// Package ciscoios parses a deliberately narrow, versioned command-output
// profile. It never connects to devices or executes commands.
package ciscoios

import (
	"errors"
	"strconv"
	"strings"
)

const ParserVersion = "ciscoios-offline-v1"
const maxOutput = 64 * 1024
const maxLine = 8192
const maxRows = 128

// ParseVLANs returns a sorted, unique set. No omitted/default configuration or
// imperative add/remove/except syntax is inferred from a show-command value.
func ParseVLANs(text string) ([]uint16, error) {
	invalid := errors.New("unsupported VLAN set")
	if text == "none" {
		return []uint16{}, nil
	}
	if text == "all" {
		text = "1-4094"
	}
	if len(text) == 0 || len(text) > maxLine {
		return nil, invalid
	}
	parts := strings.Split(text, ",")
	if len(parts) > 256 {
		return nil, invalid
	}
	var present [4095]bool
	for _, part := range parts {
		bounds := strings.Split(part, "-")
		if len(bounds) > 2 {
			return nil, invalid
		}
		lo, ok := decimal(bounds[0], 1, 4094)
		if !ok {
			return nil, invalid
		}
		hi := lo
		if len(bounds) == 2 {
			hi, ok = decimal(bounds[1], 1, 4094)
			if !ok || hi < lo {
				return nil, invalid
			}
		}
		for n := lo; n <= hi; n++ {
			present[n] = true
		}
	}
	result := make([]uint16, 0)
	for n := 1; n <= 4094; n++ {
		if present[n] {
			result = append(result, uint16(n))
		}
	}
	return result, nil
}

func decimal(s string, min, max int) (int, bool) {
	if len(s) == 0 || len(s) > 5 {
		return 0, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= min && n <= max
}

// NormalizeInterface supports only the documented physical/EtherChannel names.
// Unknown names fail rather than collapsing distinct ports into one identity.
func NormalizeInterface(text string) (string, error) {
	invalid := errors.New("unsupported interface name")
	if len(text) > 80 {
		return "", invalid
	}
	words := strings.Fields(text)
	if len(words) < 1 || len(words) > 2 {
		return "", invalid
	}
	text = strings.Join(words, "")
	aliases := []struct {
		prefix, full string
		channel      bool
	}{
		{"GigabitEthernet", "GigabitEthernet", false}, {"Gig", "GigabitEthernet", false}, {"Gi", "GigabitEthernet", false},
		{"FastEthernet", "FastEthernet", false}, {"Fas", "FastEthernet", false}, {"Fa", "FastEthernet", false},
		{"TenGigabitEthernet", "TenGigabitEthernet", false}, {"Ten", "TenGigabitEthernet", false}, {"Te", "TenGigabitEthernet", false},
		{"Port-channel", "Port-channel", true}, {"Po", "Port-channel", true},
	}
	for _, alias := range aliases {
		if len(words) == 2 && words[0] != alias.prefix {
			continue
		}
		if !strings.HasPrefix(text, alias.prefix) {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(text, alias.prefix), "/")
		if (alias.channel && len(parts) != 1) || (!alias.channel && (len(parts) < 2 || len(parts) > 3)) {
			continue
		}
		valid := true
		for i, part := range parts {
			minimum := 0
			if alias.channel {
				minimum = 1
			}
			n, ok := decimal(part, minimum, 65535)
			if !ok {
				valid = false
				break
			}
			parts[i] = strconv.Itoa(n)
		}
		if valid {
			return alias.full + strings.Join(parts, "/"), nil
		}
	}
	return "", invalid
}

func validName(s string) bool {
	if len(s) < 1 || len(s) > 64 {
		return false
	}
	for i, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		if i > 0 && (c == '.' || c == '-') {
			continue
		}
		return false
	}
	return true
}
