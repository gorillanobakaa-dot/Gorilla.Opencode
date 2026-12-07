package tui

import (
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

func TestPlanCommandGivesTheModeBack(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	before := config.Get().Permissions.Mode
	t.Cleanup(func() { config.Get().Permissions.Mode = before })
	for saved, want := range map[string]string{
		"": config.PermissionAuto, config.PermissionAuto: config.PermissionAuto,
		config.PermissionAsk: config.PermissionAsk, config.PermissionAcceptEdits: config.PermissionAcceptEdits,
	} {
		for _, leave := range []string{"off", "go"} {
			config.Get().Permissions.Mode = saved
			model, _ := appModel{}.handlePlanCommand("")
			if config.PermissionMode() != config.PermissionPlan {
				t.Fatalf("/plan did not turn plan mode on from %q", saved)
			}
			model.(appModel).handlePlanCommand(leave)
			if got := config.PermissionMode(); got != want {
				t.Errorf("/plan %s from %q: mode is %q, want %q", leave, saved, got, want)
			}
		}
	}
}
