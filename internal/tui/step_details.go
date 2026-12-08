package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

func (a *appModel) openStepDetails() {
	boxW := a.width - 8
	if boxW < 40 {
		boxW = 40
	}
	if boxW > 110 {
		boxW = 110
	}
	content := "No step details recorded yet."
	if a.app != nil && a.app.Messages != nil && a.selectedSession.ID != "" {
		if msgs, err := a.app.Messages.List(context.Background(), a.selectedSession.ID); err == nil {
			if rendered, ok := chat.RenderAllStepDetails(msgs, boxW-4); ok {
				content = rendered
			}
		}
	}
	a.stepDetailsContent = content
	a.stepDetailsScroll = 0
	a.showStepDetails = true
}

func (a appModel) stepDetailsOverlay() string {
	t := theme.CurrentTheme()
	boxW := a.width - 8
	if boxW < 40 {
		boxW = 40
	}
	if boxW > 110 {
		boxW = 110
	}
	maxBodyRows := a.height - 8
	if maxBodyRows < 6 {
		maxBodyRows = 6
	}
	lines := strings.Split(a.stepDetailsContent, "\n")
	start := a.stepDetailsScroll
	if start >= len(lines) {
		start = max(0, len(lines)-1)
	}
	end := start + maxBodyRows
	if end > len(lines) {
		end = len(lines)
	}
	body := strings.Join(lines[start:end], "\n")

	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(t.Primary()).
		Render("Step details (Ctrl+G or Esc to close, Up/Down to scroll)")

	box := styles.BaseStyle().
		Width(boxW).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Primary()).
		Render(header + "\n\n" + body)
	return box
}
