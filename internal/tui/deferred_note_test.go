package tui

import (
	"strings"
	"testing"
)

// A /context change during a turn must say what is already live and what waits.
func TestDeferredChangeSaysItIsQueued(t *testing.T) {
	got := withDeferredNote("Loadout", true)
	for _, want := range []string{"next model call", "QUEUED", "esc"} {
		if !strings.Contains(got, want) {
			t.Errorf("note %q does not mention %q", got, want)
		}
	}
	if got := withDeferredNote("Loadout", false); got != "Loadout" {
		t.Errorf("an applied change was marked: %q", got)
	}
}
