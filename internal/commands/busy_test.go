package commands

import (
	"strings"
	"testing"
)

// Plan G4.1: one table says what every command does while the agent works.
func TestEveryCommandHasAClassAndABusyBehaviour(t *testing.T) {
	for _, c := range All {
		if c.Class == "" || c.Busy == 0 {
			t.Errorf("/%s: Class %q, Busy %d - both are required", c.Name, c.Class, c.Busy)
		}
	}
}

func TestBusyAnswersComeFromTheTableForEveryAlias(t *testing.T) {
	for _, c := range All {
		for _, a := range c.Aliases {
			if Canonical(a) != c.Name {
				t.Errorf("Canonical(%q) = %q, want %q", a, Canonical(a), c.Name)
			}
			if RunsWhileBusy(a, "") != RunsWhileBusy(c.Name, "") {
				t.Errorf("/%s and /%s disagree while busy", a, c.Name)
			}
		}
	}
	if Canonical("nosuchcommand") != "nosuchcommand" || RunsWhileBusy("nosuchcommand", "") {
		t.Error("an unknown word must pass through and must not be live")
	}
	for _, name := range []string{"/help", "/context", "/clear"} {
		if !strings.Contains(LiveNames(), name) {
			t.Errorf("%s is missing from the busy warning: %s", name, LiveNames())
		}
	}
}
