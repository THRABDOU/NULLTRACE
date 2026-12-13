package audit

import (
	"context"
	"errors"
	"sort"

	"nulltrace/internal/domain"
)

type evaluator func(context.Context, []domain.Device, domain.Graph, []domain.Exception) ([]domain.Finding, error)

type rule struct {
	id, version string
	evaluate    evaluator
}

// The registry is compiled into the binary; there is no dynamic registration,
// expression language or executable policy. Add rules only in authorized phases.
var registry = [...]rule{{VLANRuleID, VLANRuleVersion, EvaluateVLAN001}, {"VLAN-002", "1", EvaluateNative}}

func Evaluate(ctx context.Context, devices []domain.Device, graph domain.Graph, exceptions []domain.Exception) ([]domain.Finding, error) {
	result := make([]domain.Finding, 0)
	seen := make(map[string]bool)
	for _, r := range registry {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		findings, err := r.evaluate(ctx, devices, graph, exceptions)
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
