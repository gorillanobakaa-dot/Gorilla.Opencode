package dialog

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/agent"
)

// G4.6: a details page fits the terminal's height and wraps instead of cutting.
func TestDetailsPagesFitAndWrap(t *testing.T) {
	long := strings.Repeat("word ", 40) + "LASTWORD"
	parts := []agent.ContextUsagePart{{Name: "Question #1", Detail: long, Tokens: 9000}}
	for i := 2; i <= 40; i++ {
		parts = append(parts, agent.ContextUsagePart{Name: fmt.Sprintf("Question #%d", i), Tokens: 10})
	}
	rep := agent.ContextUsageReport{
		ModelName: "Test Model", Window: 100_000, WindowKnown: true, UsedTokens: 9390,
		Categories: []agent.ContextUsageCategory{{ID: "user", Name: "Your messages", Tokens: 9390, Parts: parts}},
	}

	for _, size := range []struct{ w, h int }{{80, 24}, {169, 43}, {80, 16}} {
		d := NewLoadoutDialogCmp()
		d.SetUsageReport(rep)
		d.SetTab(ContextTabUsage)
		m, _ := d.Update(tea.WindowSizeMsg{Width: size.w, Height: size.h})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		view := ansi.Strip(m.View())

		if h := lipgloss.Height(view); h > size.h {
			t.Errorf("%dx%d: %d rows drawn:\n%s", size.w, size.h, h, view)
		}
		if w := lipgloss.Width(view); w > size.w {
			t.Errorf("%dx%d: %d columns drawn", size.w, size.h, w)
		}
		wants := []string{"[Usage]", "Details: Your messages"}
		if size.h >= 24 {
			wants = append(wants, "LASTWORD")
		}
		for _, want := range wants {
			if !strings.Contains(view, want) {
				t.Errorf("%dx%d: missing %q:\n%s", size.w, size.h, want, view)
			}
		}
	}
}
