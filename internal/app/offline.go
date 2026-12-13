// Package app orchestrates use cases shared by entry points. The Phase 1 use case
// reads only embedded synthetic fixtures; it has no live transport or file import.
package app

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"nulltrace/internal/adapters/ciscoios"
	"nulltrace/internal/audit"
	"nulltrace/internal/domain"
	"nulltrace/internal/topology"
)

//go:embed testdata/scenarios.json testdata/ciscoios/*.txt
var fixtures embed.FS

var ErrUnknownScenario = errors.New("unknown offline scenario; use audit --offline list")

type fixtureInput struct {
	File         string              `json:"file"`
	Completeness domain.Completeness `json:"completeness"`
}

type fixtureDevice struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Trunks    fixtureInput `json:"trunks"`
	Neighbors fixtureInput `json:"neighbors"`
}

type scenario struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Devices     []fixtureDevice    `json:"devices"`
	Exceptions  []domain.Exception `json:"exceptions"`
}

type Report struct {
	CollectionStatus string           `json:"collection_status,omitempty"`
	Mode             string           `json:"mode"`
	Scenario         string           `json:"scenario"`
	Description      string           `json:"description"`
	SourceKind       string           `json:"source_kind"`
	Assessment       domain.Outcome   `json:"assessment"`
	Complete         bool             `json:"complete"`
	Devices          []domain.Device  `json:"devices"`
	Graph            domain.Graph     `json:"graph"`
	Findings         []domain.Finding `json:"findings"`
	Limitations      []string         `json:"limitations"`
}

func scenarios() ([]scenario, error) {
	data, err := fixtures.ReadFile("testdata/scenarios.json")
	if err != nil {
		return nil, errors.New("embedded scenario catalog unavailable")
	}
	var catalog []scenario
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, errors.New("embedded scenario catalog invalid")
	}
	return catalog, nil
}

func ScenarioNames() ([]string, error) {
	catalog, err := scenarios()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(catalog))
	for _, s := range catalog {
		names = append(names, s.Name)
	}
	sort.Strings(names)
	return names, nil
}

// RunOffline executes the real parser -> graph -> rule path for a named embedded
// fixture scenario. No expected result is stored in or consulted by the runtime.
func RunOffline(ctx context.Context, name string) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	catalog, err := scenarios()
	if err != nil {
		return Report{}, err
	}
	var selected *scenario
	for i := range catalog {
		if catalog[i].Name == name {
			selected = &catalog[i]
			break
		}
	}
	if selected == nil {
		return Report{}, ErrUnknownScenario
	}
	devices := make([]domain.Device, 0, len(selected.Devices))
	ids, names := make(map[string]bool), make(map[string]bool)
	for _, input := range selected.Devices {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		if input.ID == "" || input.Name == "" || ids[input.ID] || names[input.Name] {
			return Report{}, errors.New("invalid embedded device identity")
		}
		ids[input.ID], names[input.Name] = true, true
		d := domain.Device{ID: input.ID, Name: input.Name}
		raw, observation, err := fixtureObservation(input.ID, "trunks", "show interfaces trunk", input.Trunks)
		if err != nil {
			return Report{}, err
		}
		d.Trunks, d.Interfaces = ciscoios.ParseTrunks(raw, observation)
		raw, observation, err = fixtureObservation(input.ID, "neighbors", "show cdp neighbors", input.Neighbors)
		if err != nil {
			return Report{}, err
		}
		d.NeighborObservation, d.Neighbors = ciscoios.ParseNeighbors(raw, observation)
		devices = append(devices, d)
	}
	report, err := AuditOffline(ctx, devices, selected.Exceptions)
	if err != nil {
		return Report{}, err
	}
	report.Scenario, report.Description = selected.Name, selected.Description
	return report, nil
}

func fixtureObservation(device, suffix, command string, input fixtureInput) (string, domain.Observation, error) {
	obs := domain.Observation{
		ID: device + "/" + suffix, DeviceID: device, Command: command,
		SourceKind: "synthetic_fixture", Source: input.File,
		ObservedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Completeness: input.Completeness,
	}
	switch input.Completeness {
	case domain.Missing:
		return "", obs, nil
	case domain.Complete, domain.Partial, domain.Unsupported:
	default:
		return "", obs, errors.New("invalid embedded observation completeness")
	}
	data, err := fixtures.ReadFile("testdata/ciscoios/" + input.File)
	if err != nil {
		return "", obs, errors.New("embedded command fixture unavailable")
	}
	return string(data), obs, nil
}

// AuditOffline is the shared orchestration boundary for normalized fixture data.
// A result is complete only for the supplied observed trunk interfaces; it never
// claims full network coverage. An empty graph must yield UNKNOWN, not PASS.
func AuditOffline(ctx context.Context, devices []domain.Device, exceptions []domain.Exception) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	for _, d := range devices {
		if d.Trunks.SourceKind != "synthetic_fixture" || d.NeighborObservation.SourceKind != "synthetic_fixture" {
			return Report{}, errors.New("offline auditing requires explicit synthetic fixture provenance")
		}
	}
	report := Report{
		Mode: "OFFLINE", SourceKind: "synthetic_fixture", Devices: devices,
		Graph: topology.Build(devices), Assessment: domain.Pass, Complete: true,
		Limitations: []string{
			"Synthetic fixtures only; no device was contacted and no hardware/firmware support is verified.",
			"Observation timestamps are fixed fixture metadata, not collection times.",
			"VLAN-001 compares allowed sets only; matching sets do not prove connectivity or correct design.",
			"Graph coverage is limited to supplied observations; no neighbor is authorized for connection.",
		},
	}
	return evaluateLinks(ctx, report, exceptions)
}

// AuditSaved reevaluates the captured evidence without initiating a collection.
func AuditSaved(ctx context.Context, source Report) (Report, error) {
	if ValidateStoredReport(source) != nil {
		return Report{}, ErrHistory
	}
	var exceptions []domain.Exception
	for _, f := range source.Findings {
		if f.Outcome == domain.Excepted && f.RuleID == audit.VLANRuleID {
			exceptions = append(exceptions, domain.Exception{RuleID: f.RuleID, LinkID: f.LinkID, OnlyA: f.OnlyA, OnlyB: f.OnlyB, Reason: f.ExceptionReason})
		}
	}
	source.Graph = topology.Build(source.Devices)
	source.CollectionStatus = ""
	source.Complete = true
	source.Assessment = domain.Pass
	source.Limitations = []string{"This audit covers only the saved trunk and neighbor observations. Unobserved links and end-to-end connectivity remain unknown."}
	if source.Mode == "OFFLINE" {
		source.Limitations = append(source.Limitations, "Synthetic evidence with fixed timestamps.")
	}
	return evaluateLinks(ctx, source, exceptions)
}

func evaluateLinks(ctx context.Context, report Report, exceptions []domain.Exception) (Report, error) {
	devices := report.Devices
	var err error
	report.Findings, err = audit.Evaluate(ctx, devices, report.Graph, exceptions)
	if err != nil {
		return Report{}, err
	}
	if len(report.Graph.Links) == 0 {
		report.Complete = false
	}
	covered := make(map[string]bool)
	for _, link := range report.Graph.Links {
		if link.Status == domain.Confirmed {
			covered[link.A.Key()], covered[link.B.Key()] = true, true
		}
	}
	for _, device := range devices {
		if device.Trunks.Completeness != domain.Complete || device.NeighborObservation.Completeness != domain.Complete {
			report.Complete = false
		}
		for _, port := range device.Interfaces {
			if !covered[(domain.Endpoint{DeviceID: device.ID, Interface: port.Name}).Key()] {
				report.Complete = false
			}
		}
	}
	for _, f := range report.Findings {
		if f.Outcome == domain.Unknown {
			report.Complete = false
		}
	}
	if !report.Complete {
		report.Assessment = domain.Unknown
		report.Limitations = append(report.Limitations, "Evidence is incomplete or ambiguous; unobserved/unconfirmed links are not evaluated as passing.")
	}
	for _, f := range report.Findings {
		if f.Outcome == domain.Fail {
			report.Assessment = domain.Fail
			break
		}
		if f.Outcome == domain.Excepted && report.Assessment == domain.Pass {
			report.Assessment = domain.Excepted
		}
	}
	return report, nil
}
