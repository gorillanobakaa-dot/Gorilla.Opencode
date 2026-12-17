package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
	"github.com/opencode-ai/opencode/internal/tui/page"
)

// TestOrder16_Part3_SlashContextOpensUsageAndAliasesOpenLoadout verifies
// /context and /context usage open Usage first, while /context loadout,
// /loadout, and /tokens open Loadout directly.
func TestOrder16_Part3_SlashContextOpensUsageAndAliasesOpenLoadout(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	cases := []struct {
		name string
		args string
		want dialog.ContextTab
	}{
		{"context", "", dialog.ContextTabUsage},
		{"context", "usage", dialog.ContextTabUsage},
		{"context", "loadout", dialog.ContextTabLoadout},
		{"loadout", "", dialog.ContextTabLoadout},
		{"tokens", "", dialog.ContextTabLoadout},
	}
	for _, tc := range cases {
		m := appModel{
			width:         120,
			height:        32,
			currentPage:   page.ChatPage,
			loadoutDialog: dialog.NewLoadoutDialogCmp(),
		}
		updated, _ := m.Update(chat.SlashCommandMsg{Name: tc.name, Args: tc.args})
		m = updated.(appModel)
		if !m.showLoadoutDialog {
			t.Fatalf("/%s %s did not open /context dialog", tc.name, tc.args)
		}
		if got := m.loadoutDialog.ActiveTab(); got != tc.want {
			t.Errorf("/%s %s opened tab %v, want %v", tc.name, tc.args, got, tc.want)
		}
		// Tab switches between views.
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = updated.(appModel)
		if m.loadoutDialog.ActiveTab() == tc.want {
			t.Errorf("/%s %s: Tab did not switch view", tc.name, tc.args)
		}
	}
}
