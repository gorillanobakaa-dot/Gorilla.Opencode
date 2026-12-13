package dialog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

// G5.5: two full-width rows of 50 cells (2% each) and a legend, at 80 and 200.
func TestUsageGridRowsAndLegend(t *testing.T) {
	rep := agent.ContextUsageReport{Window: 1000, WindowKnown: true, Categories: []agent.ContextUsageCategory{
		{ID: "system_prompt", Name: "System prompt", ColorKey: "primary", Tokens: 500},
		{ID: "free_space", Name: "Free space", ColorKey: "free", Tokens: 500},
	}}
	for _, width := range []int{74, 180} {
		lines := renderUsageGrid(rep, theme.CurrentTheme(), true, width)
		if len(lines) < 3 {
			t.Fatalf("width %d: want 2 grid rows and a legend, got %q", width, lines)
		}
		for i, l := range lines {
			if lipgloss.Width(l) > width {
				t.Errorf("width %d: line %d is %d wide", width, i, lipgloss.Width(l))
			}
		}
		cell := width / usageGridCols
		if got := lipgloss.Width(lines[0]); got != cell*usageGridCols {
			t.Errorf("width %d: row is %d wide, want the full %d", width, got, cell*usageGridCols)
		}
		if got := strings.Count(lines[0]+lines[1], "#"); got != 25*(cell-1) {
			t.Errorf("width %d: half the window must fill 25 cells, got %d marks", width, got)
		}
		legend := strings.Join(lines[2:], " ")
		for _, want := range []string{"System prompt", "Free space", "each cell = 2%"} {
			if !strings.Contains(legend, want) {
				t.Errorf("legend lacks %q: %q", want, legend)
			}
		}
	}
}
