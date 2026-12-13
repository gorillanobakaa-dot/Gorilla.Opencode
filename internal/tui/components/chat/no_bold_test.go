package chat

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Owner 2026-12-13: system lines are not bold. Bold stays only where the
// model's own markdown asks for it.
func TestSystemLinesAreNotBold(t *testing.T) {
	saved := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(saved)
	lipgloss.SetColorProfile(termenv.TrueColor)

	const bold = "\x1b[1m"
	if out := renderUserCompact("please list the files", 80); strings.Contains(out, bold) || strings.Contains(strings.ReplaceAll(out, "\x1b[1;", bold), bold) {
		t.Errorf("echo of the user's request is bold: %q", out)
	}
	msgs := claimTurn(false)
	last := len(msgs) - 1
	out := RenderForScrollback(msgs[last], last, msgs, nil, 120)
	for _, row := range strings.Split(out, "\n") {
		if strings.Contains(row, "NOT VERIFIED") && (strings.Contains(row, bold) || strings.Contains(row, "\x1b[1;")) {
			t.Errorf("NOT VERIFIED line is bold: %q", row)
		}
	}
}
