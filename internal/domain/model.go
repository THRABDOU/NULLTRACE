// Package domain defines vendor-neutral observations and audit results. It has
// no dependency on command parsers, networking, storage, or presentation.
package domain

import "time"

type Completeness string

const (
	Complete    Completeness = "complete"
	Partial     Completeness = "partial"
	Unsupported Completeness = "unsupported"
	Missing     Completeness = "missing"
)

type Observation struct {
	ID            string       `json:"id"`
	DeviceID      string       `json:"device_id"`
	Command       string       `json:"command"`
	ParserVersion string       `json:"parser_version"`
	SourceKind    string       `json:"source_kind"`
	Source        string       `json:"source"`
	ObservedAt    time.Time    `json:"observed_at"`
	Completeness  Completeness `json:"completeness"`
	Reason        string       `json:"reason,omitempty"`
}

// EvidenceRef addresses the original observation and its one-based source line.
type EvidenceRef struct {
	ObservationID string `json:"observation_id"`
	Line          int    `json:"line"`
}

type Interface struct {
	NativeVLAN   uint16        `json:"native_vlan,omitempty"`
	Name         string        `json:"name"`
	Mode         string        `json:"mode"`
	AllowedVLANs []uint16      `json:"allowed_vlans"`
	Evidence     []EvidenceRef `json:"evidence"`
}

type Neighbor struct {
	LocalInterface  string      `json:"local_interface"`
	RemoteName      string      `json:"remote_name"`
	RemoteInterface string      `json:"remote_interface"`
	Evidence        EvidenceRef `json:"evidence"`
}

type Device struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	Interfaces          []Interface `json:"interfaces"`
	Neighbors           []Neighbor  `json:"neighbors"`
	Trunks              Observation `json:"trunks"`
	NeighborObservation Observation `json:"neighbor_observation"`
}

type Endpoint struct {
	DeviceID string `json:"device_id,omitempty"`
	// ObservedName is set only when an observation cannot be resolved to inventory.
	ObservedName string `json:"observed_name,omitempty"`
	Interface    string `json:"interface"`
}

func (e Endpoint) Key() string {
	if e.DeviceID == "" {
		return "?" + e.ObservedName + ":" + e.Interface
	}
	return e.DeviceID + ":" + e.Interface
}

type LinkStatus string

const (
	Confirmed       LinkStatus = "confirmed"
	OneSided        LinkStatus = "one_sided"
	Conflicting     LinkStatus = "conflicting"
	UnknownEndpoint LinkStatus = "unknown_endpoint"
)

type Link struct {
	ID       string        `json:"id"`
	A        Endpoint      `json:"a"`
	B        Endpoint      `json:"b"`
	Status   LinkStatus    `json:"status"`
	Evidence []EvidenceRef `json:"evidence"`
}

type Graph struct {
	Nodes []string `json:"nodes"`
	Links []Link   `json:"links"`
}

type Outcome string

const (
	Pass     Outcome = "PASS"
	Fail     Outcome = "FAIL"
	Unknown  Outcome = "UNKNOWN"
	Excepted Outcome = "EXCEPTED"
)

type Finding struct {
	Object          string        `json:"object,omitempty"`
	NativeA         uint16        `json:"native_a,omitempty"`
	NativeB         uint16        `json:"native_b,omitempty"`
	ID              string        `json:"id"`
	RuleID          string        `json:"rule_id"`
	RuleVersion     string        `json:"rule_version"`
	Scope           string        `json:"scope"`
	LinkID          string        `json:"link_id"`
	Outcome         Outcome       `json:"outcome"`
	Severity        string        `json:"severity"`
	Summary         string        `json:"summary"`
	OnlyA           []uint16      `json:"only_a"`
	OnlyB           []uint16      `json:"only_b"`
	Evidence        []EvidenceRef `json:"evidence"`
	Recommendation  string        `json:"recommendation"`
	ExceptionReason string        `json:"exception_reason,omitempty"`
}

// Exception approves only an exact, directional difference on a specific link.
// It never waives missing evidence. Link endpoints use canonical sorted order.
type Exception struct {
	RuleID string   `json:"rule_id"`
	LinkID string   `json:"link_id"`
	OnlyA  []uint16 `json:"only_a"`
	OnlyB  []uint16 `json:"only_b"`
	Reason string   `json:"reason"`
}
