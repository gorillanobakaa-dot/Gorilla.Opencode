package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/opencode-ai/opencode/internal/tui/components/core"

	"github.com/opencode-ai/opencode/internal/tui/util"
)

// Plan G4.5: toasts are one line with no emoji frame, identical ones merge with
// a count, errors can be closed.
func TestNoticeBlockHasNoFrameAndTitlesErrors(t *testing.T) {
	at := time.Date(2026, 12, 13, 1, 2, 3, 0, time.UTC)
	got := ansi.Strip(noticeBlock(util.InfoMsg{Type: util.InfoTypeInfo, Msg: "🦍 Saved the file"}, at, 80))
	if strings.Contains(got, "🦍") || strings.Contains(got, "⚠") || strings.Contains(got, "\n") {
		t.Errorf("want one plain line, got %q", got)
	}
	err := ansi.Strip(noticeBlock(util.InfoMsg{Type: util.InfoTypeError, Msg: "no route"}, at, 80))
	if !strings.Contains(err, "Error") || !strings.Contains(err, "no route") {
		t.Errorf("an error needs a title and its text, got %q", err)
	}
}

func TestBarMergesRepeatsAndEscClosesAnError(t *testing.T) {
	s := statusAt(160)
	for range 3 {
		m, _ := s.Update(util.InfoMsg{Type: util.InfoTypeError, Msg: "no\nroute"})
		s = m.(core.StatusCmp)
	}
	bar := ansi.Strip(s.View())
	if !strings.Contains(bar, "(x3)") || !strings.Contains(bar, "no route") || strings.Contains(bar, "\n") {
		t.Errorf("want one line with a count, got %q", bar)
	}
	if strings.Contains(ansi.Strip(s.DismissError().View()), "no route") {
		t.Error("esc did not close the error")
	}
}

func TestNoticeBlockVerbIsNotBold(t *testing.T) {
	saved := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(saved)
	lipgloss.SetColorProfile(termenv.TrueColor)
	out := noticeBlock(util.InfoMsg{Type: util.InfoTypeWarn, Msg: "PROBLEM: no model has been checked"}, time.Now(), 80)
	if strings.Contains(out, "\x1b[1m") || strings.Contains(out, "\x1b[1;") {
		t.Errorf("notice is bold: %q", out)
	}
}
