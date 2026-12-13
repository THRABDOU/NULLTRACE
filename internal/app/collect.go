package app

import (
	"context"
	"net"
	"strconv"
	"time"

	"nulltrace/internal/adapters/ciscoios"
	"nulltrace/internal/domain"
	"nulltrace/internal/inventory"
	"nulltrace/internal/transport"
)

type Collection struct {
	Mode        string        `json:"mode"`
	Site        string        `json:"site"`
	Status      string        `json:"status"`
	Device      domain.Device `json:"device"`
	Limitations []string      `json:"limitations"`
}

// CollectDevice revalidates the inventory and scope immediately before transport
// establishment. No observed neighbor can enter this path automatically.
func CollectDevice(ctx context.Context, site inventory.Site, id, user string, password []byte, knownHosts string) (Collection, error) {
	target, scope, err := site.Target(id)
	if err != nil {
		return Collection{}, err
	}
	if target.Vendor != "cisco-ios" {
		return Collection{}, inventory.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	s, err := transport.Open(ctx, scope, transport.Options{Address: net.JoinHostPort(target.Address, strconv.Itoa(int(target.Port))), User: user, Password: password, KnownHosts: knownHosts, Timeout: 30 * time.Second})
	if err != nil {
		missing := func(kind, command string) domain.Observation {
			return domain.Observation{ID: id + "/" + kind, DeviceID: id, Command: command, SourceKind: "live_ssh", Source: "ssh/read-only-v1", Completeness: domain.Missing, ParserVersion: ciscoios.ParserVersion, Reason: "connection failed; no observation collected"}
		}
		return Collection{Mode: "LIVE", Site: site.Name, Status: "failed", Device: domain.Device{ID: id, Name: id, Trunks: missing("trunks", "show interfaces trunk"), NeighborObservation: missing("neighbors", "show cdp neighbors")}, Limitations: []string{"No device observations collected; result is inconclusive."}}, err
	}
	defer s.Close()
	d, err := ciscoios.Collect(ctx, s, target.ID, target.TopologyName, "live_ssh")
	status := "complete"
	if d.Trunks.Completeness != domain.Complete || d.NeighborObservation.Completeness != domain.Complete {
		status = "partial"
	}
	if err != nil {
		status = "failed"
	}
	return Collection{Mode: "LIVE", Site: site.Name, Status: status, Device: d, Limitations: []string{"Experimental adapter: no physical model/firmware has been validated.", "Only normalized read-only observations are returned; raw output and credentials are not persisted.", "Inventory IDs are not inferred neighbor identities; this command does not infer topology or run cross-device audits."}}, err
}
