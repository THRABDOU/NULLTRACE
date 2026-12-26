// Package audit evaluates normalized evidence without knowledge of vendors or
// transports. Its compiled rules never remediate device configuration.
package audit

import (
	"context"
	"slices"
	"strings"

	"nulltrace/internal/domain"
)

const VLANRuleID = "VLAN-001"
const VLANRuleVersion = "1"

// EvaluateVLAN001 returns one result for every observed candidate link. It does
// not manufacture links when neighbor evidence is missing. Callers must expose
// empty/incomplete topology rather than interpreting an empty result as PASS.
func EvaluateVLAN001(ctx context.Context, devices []domain.Device, graph domain.Graph, exceptions []domain.Exception) ([]domain.Finding, error) {
	index, err := indexDevices(ctx, devices)
	if err != nil {
		return nil, err
	}
	return evaluateVLAN001(ctx, index, graph, exceptions)
}

func evaluateVLAN001(ctx context.Context, devices deviceIndex, graph domain.Graph, exceptions []domain.Exception) ([]domain.Finding, error) {
	findings := make([]domain.Finding, 0, len(graph.Links))
	for _, link := range graph.Links {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f := domain.Finding{
			ID: VLANRuleID + "/" + VLANRuleVersion + "/" + link.ID, RuleID: VLANRuleID, RuleVersion: VLANRuleVersion,
			Scope: "link", LinkID: link.ID, Outcome: domain.Unknown, Severity: "info",
			Evidence:       append([]domain.EvidenceRef{}, link.Evidence...),
			Summary:        "Link evidence is not reciprocal and unambiguous.",
			Recommendation: "Obtain complete trunk and reciprocal neighbor observations; verify endpoint identity.",
		}
		a, aOK := trunk(devices, link.A)
		b, bOK := trunk(devices, link.B)
		if link.Status == domain.Confirmed && linkEvidenceValid(link, devices) {
			f.Summary = "Complete supported trunk evidence is missing at one or both endpoints."
			if aOK && bOK {
				f.Evidence = append(f.Evidence, a.Evidence...)
				f.Evidence = append(f.Evidence, b.Evidence...)
				f.OnlyA = difference(a.AllowedVLANs, b.AllowedVLANs)
				f.OnlyB = difference(b.AllowedVLANs, a.AllowedVLANs)
				f.Outcome, f.Summary = domain.Pass, "Allowed VLAN sets match for this observed link."
				f.Recommendation = "This result covers allowed VLAN consistency only; it does not prove connectivity."
				if len(f.OnlyA)+len(f.OnlyB) != 0 {
					f.Outcome, f.Severity = domain.Fail, "warning"
					f.Summary = "Allowed VLAN sets differ; potential trunk inconsistency, not a proven root cause."
					f.Recommendation = "Confirm intended VLAN membership and affected endpoints before any independent remediation."
					for _, exception := range exceptions {
						if exception.RuleID == VLANRuleID && exception.LinkID == link.ID && strings.TrimSpace(exception.Reason) != "" &&
							slices.Equal(exception.OnlyA, f.OnlyA) && slices.Equal(exception.OnlyB, f.OnlyB) {
							f.Outcome, f.Severity = domain.Excepted, "info"
							f.Summary = "The observed difference matches a documented intentional exception."
							f.ExceptionReason = exception.Reason
							f.Recommendation = "Review whether this specific intentional difference still applies."
							break
						}
					}
				}
			}
		}
		findings = append(findings, f)
	}
	return findings, ctx.Err()
}

func trunk(devices deviceIndex, endpoint domain.Endpoint) (domain.Interface, bool) {
	for _, d := range devices[endpoint.DeviceID] {
		if d.Trunks.Completeness != domain.Complete {
			continue
		}
		for _, port := range d.Interfaces {
			if port.Name == endpoint.Interface && port.Mode == "trunk" && port.AllowedVLANs != nil && len(port.Evidence) >= 2 && canonical(port.AllowedVLANs) {
				valid := d.Trunks.ID != ""
				for _, ref := range port.Evidence {
					if ref.ObservationID != d.Trunks.ID || ref.Line < 1 {
						valid = false
					}
				}
				if valid {
					return port, true
				}
			}
		}
	}
	return domain.Interface{}, false
}

func linkEvidenceValid(link domain.Link, devices deviceIndex) bool {
	for _, endpoint := range []domain.Endpoint{link.A, link.B} {
		found := false
		for _, d := range devices[endpoint.DeviceID] {
			if d.NeighborObservation.Completeness != domain.Complete || d.NeighborObservation.ID == "" {
				continue
			}
			for _, ref := range link.Evidence {
				if ref.ObservationID == d.NeighborObservation.ID && ref.Line > 0 {
					found = true
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func canonical(set []uint16) bool {
	for i, n := range set {
		if n < 1 || n > 4094 || (i > 0 && set[i-1] >= n) {
			return false
		}
	}
	return true
}

func difference(a, b []uint16) []uint16 {
	result := make([]uint16, 0)
	for _, n := range a {
		if _, found := slices.BinarySearch(b, n); !found {
			result = append(result, n)
		}
	}
	return result
}
