package ciscoios

import (
	"sort"
	"strings"
	"unicode/utf8"

	"nulltrace/internal/domain"
)

type sourceLine struct {
	text   string
	number int
}

func lines(raw string, obs domain.Observation) ([]sourceLine, domain.Observation) {
	obs.ParserVersion = ParserVersion
	if obs.Completeness != domain.Complete {
		obs.Reason = "source did not provide complete output"
		return nil, obs
	}
	if len(raw) > maxOutput || !utf8.ValidString(raw) {
		obs.Completeness, obs.Reason = domain.Unsupported, "output exceeds bounds or has invalid encoding"
		return nil, obs
	}
	result := make([]sourceLine, 0)
	for i, text := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if len(text) > maxLine {
			obs.Completeness, obs.Reason = domain.Unsupported, "output line exceeds bounds"
			return nil, obs
		}
		for _, c := range text {
			if (c < 32 && c != '\t') || c == 127 {
				obs.Completeness, obs.Reason = domain.Unsupported, "output contains unsupported control characters"
				return nil, obs
			}
		}
		text = strings.Join(strings.Fields(text), " ")
		if text == "" {
			continue
		}
		if strings.Contains(text, "--More--") {
			obs.Completeness, obs.Reason = domain.Partial, "paginated output is incomplete"
			return nil, obs
		}
		result = append(result, sourceLine{text, i + 1})
	}
	if len(result) == 0 {
		obs.Completeness, obs.Reason = domain.Partial, "empty command output"
	}
	return result, obs
}

// ParseTrunks requires all four tables and the same interfaces in each. A
// malformed table invalidates the whole observation; no plausible subset leaks
// through as complete evidence. Active/forwarding sets are validated but never
// substituted for the allowed set used by VLAN-001.
func ParseTrunks(raw string, obs domain.Observation) (domain.Observation, []domain.Interface) {
	input, obs := lines(raw, obs)
	if obs.Completeness != domain.Complete {
		return obs, nil
	}
	headers := []string{
		"Port Mode Encapsulation Status Native vlan",
		"Port Vlans allowed on trunk",
		"Port Vlans allowed and active in management domain",
		"Port Vlans in spanning tree forwarding state and not pruned",
	}
	bad := func(status domain.Completeness, reason string) (domain.Observation, []domain.Interface) {
		obs.Completeness, obs.Reason = status, reason
		return obs, nil
	}
	ports := make(map[string]domain.Interface)
	seen := [4]map[string]bool{}
	for i := range seen {
		seen[i] = make(map[string]bool)
	}
	section := -1
	for _, line := range input {
		header := -1
		for i, h := range headers {
			if line.text == h {
				header = i
				break
			}
		}
		if header >= 0 {
			if header != section+1 {
				return bad(domain.Unsupported, "unexpected trunk table order")
			}
			section = header
			continue
		}
		if section < 0 {
			return bad(domain.Unsupported, "unsupported trunk output header")
		}
		fields := strings.Fields(line.text)
		name, err := NormalizeInterface(fields[0])
		if err != nil || seen[section][name] || len(seen[section]) >= maxRows {
			return bad(domain.Unsupported, "invalid or duplicate trunk interface row")
		}
		seen[section][name] = true
		ref := domain.EvidenceRef{ObservationID: obs.ID, Line: line.number}
		if section == 0 {
			if len(fields) != 5 {
				return bad(domain.Unsupported, "unsupported trunk status row")
			}
			if fields[1] != "on" && fields[1] != "auto" && fields[1] != "desirable" {
				return bad(domain.Unsupported, "unsupported trunk mode")
			}
			if (fields[2] != "802.1q" && fields[2] != "n-802.1q") || fields[3] != "trunking" {
				return bad(domain.Unsupported, "trunking state or encapsulation not supported")
			}
			native, ok := decimal(fields[4], 1, 4094)
			if !ok {
				return bad(domain.Unsupported, "invalid native VLAN")
			}
			ports[name] = domain.Interface{Name: name, Mode: "trunk", NativeVLAN: uint16(native), Evidence: []domain.EvidenceRef{ref}}
			continue
		}
		if len(fields) != 2 {
			return bad(domain.Unsupported, "unsupported trunk VLAN row")
		}
		port, ok := ports[name]
		if !ok {
			return bad(domain.Partial, "trunk tables describe different interfaces")
		}
		vlans, err := ParseVLANs(fields[1])
		if err != nil {
			return bad(domain.Unsupported, "unsupported trunk VLAN set")
		}
		if section == 1 {
			port.AllowedVLANs = vlans
			port.Evidence = append(port.Evidence, ref)
			ports[name] = port
		}
	}
	if section != 3 {
		return bad(domain.Partial, "required trunk tables are missing")
	}
	for _, table := range seen {
		if len(table) != len(ports) {
			return bad(domain.Partial, "trunk tables are incomplete")
		}
	}
	result := make([]domain.Interface, 0, len(ports))
	for _, port := range ports {
		result = append(result, port)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	obs.Reason = ""
	return obs, result
}

// ParseNeighbors accepts header-first, single-line CDP summary rows and requires
// a matching total footer. Device IDs are names, never addresses to contact.
func ParseNeighbors(raw string, obs domain.Observation) (domain.Observation, []domain.Neighbor) {
	input, obs := lines(raw, obs)
	if obs.Completeness != domain.Complete {
		return obs, nil
	}
	bad := func(status domain.Completeness, reason string) (domain.Observation, []domain.Neighbor) {
		obs.Completeness, obs.Reason = status, reason
		return obs, nil
	}
	if input[0].text != "Device ID Local Intrfce Holdtme Capability Platform Port ID" {
		return bad(domain.Unsupported, "unsupported CDP output header")
	}
	const footer = "Total cdp entries displayed : "
	result := make([]domain.Neighbor, 0)
	seen := make(map[string]bool)
	for i, line := range input[1:] {
		if strings.HasPrefix(line.text, footer) {
			n, ok := decimal(strings.TrimPrefix(line.text, footer), 0, maxRows)
			if !ok || n != len(result) || i+2 != len(input) {
				return bad(domain.Partial, "CDP count or trailing output is inconsistent")
			}
			obs.Reason = ""
			return obs, result
		}
		fields := strings.Fields(line.text)
		if len(fields) < 6 || len(result) >= maxRows || !validName(fields[0]) {
			return bad(domain.Unsupported, "unsupported CDP neighbor row")
		}
		local, used := consumeInterface(fields[1:])
		if used == 0 {
			return bad(domain.Unsupported, "unsupported CDP local interface")
		}
		remaining := fields[1+used:]
		if len(remaining) < 4 {
			return bad(domain.Unsupported, "incomplete CDP neighbor row")
		}
		if _, ok := decimal(remaining[0], 1, 65535); !ok {
			return bad(domain.Unsupported, "invalid CDP holdtime")
		}
		remote, err := NormalizeInterface(remaining[len(remaining)-1])
		remoteWords := 1
		if err != nil {
			remote, err = NormalizeInterface(strings.Join(remaining[len(remaining)-2:], " "))
			remoteWords = 2
		}
		platformIndex := len(remaining) - remoteWords - 1
		if err != nil || platformIndex < 2 {
			return bad(domain.Unsupported, "unsupported CDP remote interface")
		}
		// Only capability flags are accepted between holdtime and platform.
		for _, flag := range remaining[1:platformIndex] {
			if len(flag) != 1 || !strings.Contains("RTBSHIrPDCM", flag) {
				return bad(domain.Unsupported, "unsupported CDP capability columns")
			}
		}
		key := local + "|" + fields[0] + "|" + remote
		if seen[key] {
			return bad(domain.Unsupported, "duplicate CDP neighbor row")
		}
		seen[key] = true
		result = append(result, domain.Neighbor{
			LocalInterface: local, RemoteName: fields[0], RemoteInterface: remote,
			Evidence: domain.EvidenceRef{ObservationID: obs.ID, Line: line.number},
		})
	}
	return bad(domain.Partial, "CDP total footer is missing")
}

func consumeInterface(fields []string) (string, int) {
	if len(fields) > 0 {
		if name, err := NormalizeInterface(fields[0]); err == nil {
			return name, 1
		}
	}
	if len(fields) > 1 {
		if name, err := NormalizeInterface(fields[0] + fields[1]); err == nil {
			return name, 2
		}
	}
	return "", 0
}
