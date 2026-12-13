package ciscoios

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nulltrace/internal/domain"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "app", "testdata", "ciscoios", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func observation() domain.Observation {
	return domain.Observation{ID: "synthetic/observation", DeviceID: "sw-a", Completeness: domain.Complete, SourceKind: "synthetic_fixture"}
}

func TestParseVLANs(t *testing.T) {
	tests := []struct {
		input string
		want  []uint16
		bad   bool
	}{
		{"30,10,20,10", []uint16{10, 20, 30}, false},
		{"10-12,11-13", []uint16{10, 11, 12, 13}, false},
		{"1,4094", []uint16{1, 4094}, false},
		{"none", []uint16{}, false},
		{"", nil, true}, {"0", nil, true}, {"4095", nil, true}, {"-1", nil, true},
		{"30-10", nil, true}, {"10-", nil, true}, {"10,,20", nil, true}, {"10,", nil, true},
		{"10, 20", nil, true}, {"10.5", nil, true}, {"+10", nil, true}, {"10-20-30", nil, true},
		{"add 10", nil, true}, {"except 10", nil, true}, {"remove 10", nil, true}, {"ALL", nil, true},
		{strings.Repeat("1,", 256) + "2", nil, true}, {strings.Repeat("1", maxLine+1), nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.input[:min(len(tt.input), 40)], func(t *testing.T) {
			got, err := ParseVLANs(tt.input)
			if (err != nil) != tt.bad {
				t.Fatalf("error %v, want bad=%v", err, tt.bad)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
	all, err := ParseVLANs("all")
	rangeAll, rangeErr := ParseVLANs("1-4094")
	if err != nil || rangeErr != nil || len(all) != 4094 || !reflect.DeepEqual(all, rangeAll) {
		t.Fatal("all must mean exactly VLANs 1..4094")
	}
}

func TestNormalizeInterface(t *testing.T) {
	for input, want := range map[string]string{
		"Gi1/0/1": "GigabitEthernet1/0/1", "Gig 1/0/1": "GigabitEthernet1/0/1",
		"GigabitEthernet01/0/1": "GigabitEthernet1/0/1", "Fa0/1": "FastEthernet0/1",
		"Ten 1/0/1": "TenGigabitEthernet1/0/1", "Po10": "Port-channel10",
	} {
		got, err := NormalizeInterface(input)
		if err != nil || got != want {
			t.Fatalf("%q -> %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "Gi", "Gi1", "Gi1/0/1.10", "Gi1/0/1/2", "Gi-1/0", "GigabitEthernet999999/1", "Ethernet1/1", "synthetic-secret"} {
		if _, err := NormalizeInterface(input); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
}

func TestTrunkFixtures(t *testing.T) {
	for _, tc := range []struct {
		file   string
		status domain.Completeness
		vlans  []uint16
	}{
		{"trunk-a.txt", domain.Complete, []uint16{10, 20, 30}},
		{"trunk-b-mismatch.txt", domain.Complete, []uint16{10, 20}},
		{"trunk-ranges.txt", domain.Complete, []uint16{10, 11, 12, 20}},
		{"trunk-equivalent.txt", domain.Complete, []uint16{10, 11, 12, 20}},
		{"trunk-truncated.txt", domain.Partial, nil},
		{"trunk-unsupported.txt", domain.Unsupported, nil},
	} {
		t.Run(tc.file, func(t *testing.T) {
			for _, crlf := range []bool{false, true} {
				raw := fixture(t, tc.file)
				if crlf {
					raw = strings.ReplaceAll(raw, "\n", "\r\n")
				}
				obs, ports := ParseTrunks(raw, observation())
				if obs.Completeness != tc.status {
					t.Fatalf("got %s: %s", obs.Completeness, obs.Reason)
				}
				if tc.status != domain.Complete {
					if len(ports) != 0 {
						t.Fatal("invalid observation leaked ports")
					}
					continue
				}
				if len(ports) != 1 || ports[0].Name != "GigabitEthernet1/0/1" || !reflect.DeepEqual(ports[0].AllowedVLANs, tc.vlans) {
					t.Fatalf("wrong normalized ports: %+v", ports)
				}
				if ports[0].Evidence[0].Line != 2 || ports[0].Evidence[1].Line != 5 || obs.ParserVersion != ParserVersion {
					t.Fatal("lost source provenance")
				}
			}
		})
	}
}

func TestTrunksRejectUnsafeOrIncompleteInput(t *testing.T) {
	raw := fixture(t, "trunk-a.txt")
	for name, input := range map[string]string{
		"empty": "", "pagination": raw + "--More--", "control": raw + "\x1b[31m", "bare CR": raw + "\r",
		"oversized": strings.Repeat("x", maxOutput+1), "long line": strings.Repeat("x", maxLine+1),
		"wrong header":    strings.Replace(raw, "Vlans allowed on trunk", "VLANs enabled", 1),
		"duplicate":       strings.Replace(raw, "Gi1/0/1     10,20,30", "Gi1/0/1 10,20,30\nGi1/0/1 10,20,30", 1),
		"missing row":     strings.Replace(raw, "Gi1/0/1     none", "", 1),
		"bad set":         strings.Replace(raw, "10,20,30", "10,synthetic-secret", 1),
		"wrong interface": strings.Replace(raw, "Gi1/0/1     10,20,30", "Gi1/0/2 10,20,30", 1),
		"trailing text":   raw + "synthetic-secret\n", "invalid UTF8": raw + string([]byte{255}),
	} {
		t.Run(name, func(t *testing.T) {
			obs, ports := ParseTrunks(input, observation())
			if obs.Completeness == domain.Complete || len(ports) != 0 {
				t.Fatalf("accepted invalid output: %+v", obs)
			}
			if strings.Contains(obs.Reason, "synthetic-secret") {
				t.Fatal("raw content leaked into error")
			}
		})
	}
	for _, status := range []domain.Completeness{domain.Partial, domain.Missing, domain.Unsupported} {
		obs := observation()
		obs.Completeness = status
		got, ports := ParseTrunks(raw, obs)
		if got.Completeness != status || len(ports) != 0 {
			t.Fatal("source incompleteness upgraded to complete")
		}
	}
}

func TestCDPFixtures(t *testing.T) {
	for _, name := range []string{"neighbors-a.txt", "neighbors-b.txt", "neighbors-conflict.txt", "neighbors-unknown.txt", "neighbors-empty.txt"} {
		t.Run(name, func(t *testing.T) {
			for _, crlf := range []bool{false, true} {
				raw := fixture(t, name)
				if crlf {
					raw = strings.ReplaceAll(raw, "\n", "\r\n")
				}
				obs, neighbors := ParseNeighbors(raw, observation())
				if obs.Completeness != domain.Complete {
					t.Fatalf("%+v", obs)
				}
				if name == "neighbors-empty.txt" {
					if len(neighbors) != 0 {
						t.Fatal("empty result invented neighbors")
					}
					continue
				}
				if len(neighbors) != 1 || neighbors[0].LocalInterface != "GigabitEthernet1/0/1" || neighbors[0].Evidence.Line != 2 {
					t.Fatalf("bad neighbor: %+v", neighbors)
				}
			}
		})
	}
}

func TestCDPRejectsUnsupportedAndTruncatedRows(t *testing.T) {
	raw := fixture(t, "neighbors-a.txt")
	for name, input := range map[string]string{
		"empty": "", "missing footer": strings.Split(raw, "Total cdp")[0],
		"wrong count":       strings.Replace(raw, "displayed : 1", "displayed : 2", 1),
		"wrapped id":        strings.Replace(raw, "SW-B             Gig", "SW-B\nGig", 1),
		"unknown interface": strings.ReplaceAll(raw, "Gig 1/0/1", "Unknown 1/0/1"),
		"wrong header":      strings.Replace(raw, "Local Intrfce", "Local Interface", 1),
		"extra text":        raw + "synthetic-secret\n", "invalid holdtime": strings.Replace(raw, "120", "0", 1),
		"invalid capability": strings.Replace(raw, "S I", "Z I", 1),
		"control":            raw + "\x1b", "oversized": strings.Repeat("x", maxOutput+1),
	} {
		t.Run(name, func(t *testing.T) {
			obs, neighbors := ParseNeighbors(input, observation())
			if obs.Completeness == domain.Complete || len(neighbors) != 0 {
				t.Fatalf("accepted invalid CDP: %+v", obs)
			}
			if strings.Contains(obs.Reason, "synthetic-secret") {
				t.Fatal("raw content leaked")
			}
		})
	}
}

func TestParserRowBounds(t *testing.T) {
	for _, count := range []int{maxRows, maxRows + 1} {
		var trunk, cdp strings.Builder
		fmt.Fprintln(&trunk, "Port Mode Encapsulation Status Native vlan")
		for n := 1; n <= count; n++ {
			fmt.Fprintf(&trunk, "Gi1/0/%d on 802.1q trunking 1\n", n)
		}
		for _, header := range []string{"Port Vlans allowed on trunk", "Port Vlans allowed and active in management domain", "Port Vlans in spanning tree forwarding state and not pruned"} {
			fmt.Fprintln(&trunk, header)
			for n := 1; n <= count; n++ {
				fmt.Fprintf(&trunk, "Gi1/0/%d none\n", n)
			}
		}
		fmt.Fprintln(&cdp, "Device ID Local Intrfce Holdtme Capability Platform Port ID")
		for n := 1; n <= count; n++ {
			fmt.Fprintf(&cdp, "SW-B Gi1/0/%d 120 S I LAB-SW Gi1/0/%d\n", n, n)
		}
		fmt.Fprintf(&cdp, "Total cdp entries displayed : %d\n", count)
		to, ports := ParseTrunks(trunk.String(), observation())
		no, neighbors := ParseNeighbors(cdp.String(), observation())
		if count == maxRows {
			if to.Completeness != domain.Complete || no.Completeness != domain.Complete || len(ports) != count || len(neighbors) != count {
				t.Fatal("valid bounded input rejected")
			}
		} else if to.Completeness == domain.Complete || no.Completeness == domain.Complete || len(ports) != 0 || len(neighbors) != 0 {
			t.Fatal("row bound was not enforced atomically")
		}
	}
}

func TestExplicitEmptyAndAllSetsInTrunkTables(t *testing.T) {
	raw := fixture(t, "trunk-a.txt")
	for _, value := range []string{"none", "all"} {
		obs, ports := ParseTrunks(strings.Replace(raw, "10,20,30", value, 1), observation())
		if obs.Completeness != domain.Complete || len(ports) != 1 || ports[0].AllowedVLANs == nil {
			t.Fatal("explicit set lost completeness")
		}
		want := 0
		if value == "all" {
			want = 4094
		}
		if len(ports[0].AllowedVLANs) != want {
			t.Fatal("wrong normalized set size")
		}
	}
}

func FuzzParsers(f *testing.F) {
	for _, name := range []string{"trunk-a.txt", "trunk-equivalent.txt", "neighbors-a.txt"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "app", "testdata", "ciscoios", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(data))
	}
	for _, seed := range []string{"", "--More--", "Port Mode Encapsulation Status Native vlan\n", "Device ID Local Intrfce Holdtme Capability Platform Port ID\nTotal cdp entries displayed : 0\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		obs, ports := ParseTrunks(raw, observation())
		if obs.Completeness != domain.Complete && len(ports) != 0 {
			t.Fatal("partial trunks exposed")
		}
		for _, port := range ports {
			if len(port.AllowedVLANs) > 4094 {
				t.Fatal("unbounded set")
			}
			for i, n := range port.AllowedVLANs {
				if n < 1 || n > 4094 || (i > 0 && port.AllowedVLANs[i-1] >= n) {
					t.Fatal("invalid canonical set")
				}
			}
		}
		obs, neighbors := ParseNeighbors(raw, observation())
		if obs.Completeness != domain.Complete && len(neighbors) != 0 {
			t.Fatal("partial neighbors exposed")
		}
		if len(neighbors) > maxRows || len(ports) > maxRows {
			t.Fatal("row bound exceeded")
		}
	})
}

func FuzzVLANs(f *testing.F) {
	for _, seed := range []string{"10,20,30", "1-4094", "none", "all", "10-12,11", "synthetic-secret"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		set, err := ParseVLANs(raw)
		if err != nil {
			if set != nil {
				t.Fatal("invalid set leaked")
			}
			return
		}
		for i, n := range set {
			if n < 1 || n > 4094 || (i > 0 && set[i-1] >= n) {
				t.Fatal("invalid normalized set")
			}
		}
	})
}
