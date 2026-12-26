package audit

import (
	"context"
	"errors"
	"sort"

	"nulltrace/internal/domain"
)

// Preserve every candidate in input order. Overwriting a duplicate ID
// would silently change which observations the rules can validate.
type deviceIndex map[string][]*domain.Device

func indexDevices(ctx context.Context, devices []domain.Device) (deviceIndex, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	index := make(deviceIndex, len(devices))
	for i := range devices {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		d := &devices[i]
		index[d.ID] = append(index[d.ID], d)
	}
	return index, nil
}

type evaluator func(context.Context, deviceIndex, domain.Graph, []domain.Exception) ([]domain.Finding, error)

type rule struct {
	id, version string
	evaluate    evaluator
}

// The registry is compiled into the binary; there is no dynamic registration,
// expression language or executable policy. Add rules only in authorized phases.
var registry = [...]rule{{VLANRuleID, VLANRuleVersion, evaluateVLAN001}, {"VLAN-002", "1", evaluateNative}}

func Evaluate(ctx context.Context, devices []domain.Device, graph domain.Graph, exceptions []domain.Exception) ([]domain.Finding, error) {
	index, err := indexDevices(ctx, devices)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Finding, 0)
	seen := make(map[string]bool)
	for _, r := range registry {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		findings, err := r.evaluate(ctx, index, graph, exceptions)
		if err != nil {
			return nil, err
		}
		for _, f := range findings {
			if f.RuleID != r.id || f.RuleVersion != r.version || f.ID == "" || seen[f.ID] {
				return nil, errors.New("rule produced inconsistent finding identity")
			}
			seen[f.ID] = true
			result = append(result, f)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, ctx.Err()
}
