package chat

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestColorCheckMark(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)

	for _, line := range []string{"  • ✓ built", "• ✗ tests fail", "1. ✓ done"} {
		got := colorCheckMark(line)
		if got == line || ansi.Strip(got) != line {
			t.Errorf("%q: want the same text with a coloured mark, got %q", line, got)
		}
	}
	for _, line := range []string{"a ✓ in prose", "• plain item"} {
		if got := colorCheckMark(line); got != line {
			t.Errorf("%q: changed to %q", line, got)
		}
	}
}
