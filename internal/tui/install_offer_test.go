package tui

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/arsenal"
)

// G6.2: what runs on "y" is exactly what was shown.
func TestInstallCommandRunsTheShownCommands(t *testing.T) {
	cmd := installCommand(arsenal.Offer{Commands: []string{"winget install a", "winget install b"}})
	if got := cmd.Args[len(cmd.Args)-1]; got != "winget install a && winget install b" || strings.Count(got, "install") != 2 {
		t.Errorf("command: %q", got)
	}
}
