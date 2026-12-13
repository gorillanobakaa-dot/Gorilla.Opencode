package agent

import (
	"context"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

// G6.3: /fieldkit run refuses everything the card does not call read-only.
func TestRunFieldkitReadOnlyRefusesChanges(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatal(err)
	}
	cfg := config.Get()
	cfg.MCPServers = map[string]config.MCPServer{"fieldkit": {Command: "x"}}
	oldD, oldR := describeFieldkitTool, runFieldkitTool
	defer func() { describeFieldkitTool, runFieldkitTool = oldD, oldR }()
	ran := ""
	runFieldkitTool = func(_ context.Context, _ config.MCPServer, id string) (string, error) { ran = id; return "ok", nil }
	describeFieldkitTool = func(_ context.Context, _ config.MCPServer, id string) (string, bool) {
		safety := "changes files"
		if id == "look" {
			safety = "read-only"
		}
		return id + "\ntrust: tested; safety: " + safety, true
	}
	if _, err := RunFieldkitReadOnly(context.Background(), "wipe"); err == nil || ran != "" {
		t.Errorf("a changing tool ran: %q, %v", ran, err)
	}
	if out, err := RunFieldkitReadOnly(context.Background(), "look"); err != nil || out != "ok" || ran != "look" {
		t.Errorf("read-only tool refused: %q %v", out, err)
	}
}
