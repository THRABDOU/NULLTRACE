//go:build !linux

package discovery

import "testing"

func TestSuggestionsUnsupported(t *testing.T) {
	if _, e := Suggestions(); e == nil {
		t.Fatal("unsupported platform claimed interface discovery")
	}
}
