package ciscoios

import (
	"context"
	"errors"
	"nulltrace/internal/domain"
	"testing"
)

type failingSession struct{ calls int }

func (s *failingSession) Run(ctx context.Context, command string) (string, error) {
	s.calls++
	return "synthetic-secret", context.Canceled
}
func TestCollectionFailureDiscardsRawOutput(t *testing.T) {
	s := &failingSession{}
	d, err := Collect(context.Background(), s, "a", "A", "controlled_ssh_test")
	if !errors.Is(err, context.Canceled) || s.calls != 1 || d.Trunks.Completeness != domain.Partial || d.NeighborObservation.Completeness != domain.Missing || len(d.Interfaces) != 0 {
		t.Fatal("failure fabricated observations or continued session")
	}
}
