package dialog

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/agent"
)

func TestOrder16_Part3_UsageDialogTabDrillDownWidthsAndScroll(t *testing.T) {
	d := NewLoadoutDialogCmp()
	rep := agent.ContextUsageReport{
		ModelName:            "Test Model",
		Window:               100_000,
		WindowKnown:          true,
		UsedTokens:           25_000,
		UsedPercent:          25.0,
		AutoCompactEnabled:   true,
		AutoCompactAt:        85_000,
		AutoCompactMaxTokens: 150_000,
		Now:                  time.Now(),
		Categories: []agent.ContextUsageCategory{
			{
				ID: "builtin_tools", Name: "Built-in tools", ColorKey: "info", Tokens: 15_000, Percent: 15.0,
				Parts: []agent.ContextUsagePart{
					{Name: "bash", Tokens: 10_000},
					{Name: "find", Tokens: 5_000},
				},
			},
			{
				ID: "rules_memory", Name: "Rules and memory files", ColorKey: "accent", Tokens: 10_000, Percent: 10.0,
				Parts: []agent.ContextUsagePart{
					{Name: "RULES.md", Detail: "/repo/RULES.md", Tokens: 10_000},
				},
			},
			{ID: "free_space", Name: "Free space", ColorKey: "free", Tokens: 75_000, Percent: 75.0},
		},
		DeferredTokens: 4000,
		DeferredMCP:    []agent.ContextUsagePart{{Name: "fieldkit_find", Tokens: 4000}},
		Advice:         []string{"MCP: fieldkit costs ~4000 tokens per request and was not used in this session: turn it off in Loadout (Tab)."},
	}
	d.SetUsageReport(rep)
	d.SetTab(ContextTabUsage)

	for _, w := range []int{80, 120, 190} {
		m, _ := d.Update(tea.WindowSizeMsg{Width: w, Height: 20})
		d = m.(LoadoutDialog)
		view := ansi.Strip(d.View())
		for _, want := range []string{"[Usage]", "Test Model", "Built-in tools", "Free space"} {
			if !strings.Contains(view, want) {
				t.Errorf("width %d: Usage view missing %q:\n%s", w, want, view)
			}
		}
	}

	m, _ := d.Update(tea.KeyMsg{Type: tea.KeyEnter})
	d = m.(LoadoutDialog)
	drill := ansi.Strip(d.View())
	if !strings.Contains(drill, "Details: Built-in tools") || !strings.Contains(drill, "bash") || !strings.Contains(drill, "find") {
		t.Fatalf("Enter did not open category drill-down:\n%s", drill)
	}

	m, cmd := d.Update(tea.KeyMsg{Type: tea.KeyEsc})
	d = m.(LoadoutDialog)
	if cmd != nil {
		t.Errorf("Esc from drill-down should return to overview, not close dialog")
	}
	if !strings.Contains(ansi.Strip(d.View()), "Categories") {
		t.Errorf("Esc did not return to Usage overview")
	}

	m, _ = d.Update(tea.KeyMsg{Type: tea.KeyTab})
	d = m.(LoadoutDialog)
	if d.ActiveTab() != ContextTabLoadout {
		t.Fatalf("Tab did not switch from Usage to Loadout")
	}
	loadoutView := ansi.Strip(d.View())
	if !strings.Contains(loadoutView, "Turn features ON/OFF") {
		t.Errorf("Loadout view broken after Tab:\n%s", loadoutView)
	}
	m, _ = d.Update(tea.KeyMsg{Type: tea.KeyTab})
	d = m.(LoadoutDialog)
	if d.ActiveTab() != ContextTabUsage {
		t.Fatalf("Tab did not switch from Loadout back to Usage")
	}
}
