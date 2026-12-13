package app

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"io"
	"nulltrace/internal/domain"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed report.html
var reportHTML string

func vlanList(ids []uint16) string {
	if len(ids) == 0 {
		return "None listed"
	}
	values := slices.Clone(ids)
	slices.Sort(values)
	values = slices.Compact(values)
	parts := []string{}
	for i := 0; i < len(values); i++ {
		first := values[i]
		for i+1 < len(values) && values[i+1] == values[i]+1 {
			i++
		}
		label := strconv.Itoa(int(first))
		if first != values[i] {
			label += "–" + strconv.Itoa(int(values[i]))
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, ", ")
}

var auditTemplate = template.Must(template.New("audit").Funcs(template.FuncMap{
	"vlans": vlanList,
	"stamp": func(t time.Time) string {
		if t.IsZero() {
			return "Time unavailable"
		}
		return t.UTC().Format(time.RFC3339Nano)
	},
	"port": func(e domain.Endpoint) string {
		id := e.DeviceID
		if id == "" {
			id = "Unresolved " + e.ObservedName
		}
		return id + " " + e.Interface
	},
}).Parse(reportHTML))

func writeAuditHTML(w io.Writer, j SavedJob) error {
	raw, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	links := make(map[string]domain.Link)
	for _, l := range j.Report.Graph.Links {
		links[l.ID] = l
	}
	observations := make(map[string]domain.Observation)
	for _, d := range j.Report.Devices {
		observations[d.Trunks.ID] = d.Trunks
		observations[d.NeighborObservation.ID] = d.NeighborObservation
	}
	return auditTemplate.Execute(w, struct {
		SavedJob
		Links        map[string]domain.Link
		Observations map[string]domain.Observation
		Data         string
	}{j, links, observations, string(raw)})
}
