package main

import (
	"bytes"
	"encoding/json"
	"nulltrace/internal/app"
	"path/filepath"
	"testing"
)

func TestIncidentCLI(t *testing.T) {
	for _, name := range []string{"slow", "connectivity"} {
		var out, stderr bytes.Buffer
		code := run([]string{"investigate", "--offline", "mismatch", "--input", filepath.Join("..", "..", "docs", "examples", name+".json")}, &out, &stderr)
		var r app.Investigation
		if code != 0 || json.Unmarshal(out.Bytes(), &r) != nil || r.Mode != "OFFLINE" || len(r.Findings) != 4 || len(r.Hypotheses[0].Supporting) == 0 {
			t.Fatal(code, stderr.String(), r)
		}
		if name == "slow" && (*r.Rates.IngressPercent != 60 || *r.Rates.DropsPerSecond != 0.2 || *r.Rates.ErrorsPerSecond != 0.5) {
			t.Fatal(r.Rates)
		}
	}
}
