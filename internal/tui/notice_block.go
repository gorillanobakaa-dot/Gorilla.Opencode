package tui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// noticeRepeatWindow is how long an identical notice counts as the same one.
const noticeRepeatWindow = time.Minute

func (a appModel) sameNoticeAgain(msg util.InfoMsg) bool {
	return msg.Msg == a.lastNotice && time.Since(a.lastNoticeAt) < noticeRepeatWindow
}

// noticeBlock is a system message as the transcript keeps it (plan G4.5): no
// emoji frame, the verb or title in bold and the rest in normal weight. An
// error is a titled block; the bar copy of it closes with esc.
func noticeBlock(msg util.InfoMsg, at time.Time, width int) string {
	t := theme.CurrentTheme()
	colour := t.Warning()
	switch msg.Type {
	case util.InfoTypeInfo:
		colour = t.Info()
	case util.InfoTypeError:
		colour = t.Error()
	}
	body := strings.TrimSpace(strings.TrimPrefix(msg.Msg, "🦍"))
	verb, rest := body, ""
	if i := strings.IndexByte(body, ' '); i > 0 {
		verb, rest = body[:i], body[i:]
	}
	if msg.Type == util.InfoTypeError {
		verb, rest = "Error", "\n  "+body
	}
	plain := lipgloss.NewStyle().Foreground(colour)
	out := "  " + plain.Render(at.Format("15:04:05")) + "  " + plain.Bold(true).Render(verb) + plain.Render(rest)
	// Wrap to the terminal. Width 0 means no size has arrived yet.
	if width > 20 {
		out = lipgloss.NewStyle().Width(width).Render(out)
	}
	return out
}
