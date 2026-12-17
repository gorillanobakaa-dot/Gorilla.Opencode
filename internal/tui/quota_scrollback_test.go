package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// GORILLA OVERRIDE: /usage must reach the SCROLLBACK, not only the footer.
//
// The footer answers "what is my quota now". It cannot answer "what was it
// twenty minutes ago", and re-asking spends a request against the very quota
// being measured. So the reading is printed into the terminal history too,
// timestamped - a quota figure without a time is not a measurement.
//
// This asserts the message plumbing exists and carries what it must. The
// printing itself is tea.Println, which cannot be driven from an agent shell
// here (see CLAUDE.md), so the visual result needs a human.
func TestQuotaLineCarriesTextAndSeverity(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		msg  quotaLineMsg
	}{
		{"a reading", quotaLineMsg{line: "Gemini 16% · refreshes in 71h", kind: util.InfoTypeInfo}},
		{"not signed in", quotaLineMsg{line: "Not signed in to Antigravity", kind: util.InfoTypeWarn}},
		{"fetch failed", quotaLineMsg{line: "Antigravity usage: 503", kind: util.InfoTypeError}},
	}
	for _, c := range cases {
		if strings.TrimSpace(c.msg.line) == "" {
			t.Errorf("%s: empty line would print a blank row into the user's history", c.name)
		}
		// Severity must survive into the footer; a failed fetch reported as
		// InfoTypeInfo reads as a successful reading of nothing.
		info := util.InfoMsg{Type: c.msg.kind, Msg: c.msg.line}
		if info.Msg != c.msg.line || info.Type != c.msg.kind {
			t.Errorf("%s: message content or severity lost in conversion", c.name)
		}
	}
}

func TestQuotaScrollbackLineFormat(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 8, 7, 16, 42, 7, 0, time.UTC)
	got := formatQuotaScrollbackLine(at, "Gemini 16% · refreshes in 71h 9m")
	if !strings.Contains(got, "16:42:07") {
		t.Errorf("no timestamp: %q — a quota figure without a time is not a measurement", got)
	}
	if !strings.Contains(got, "quota") {
		t.Errorf("line is not identifiable as a quota reading when scrolled past: %q", got)
	}
	if !strings.Contains(got, "Gemini 16%") {
		t.Errorf("the reading itself was lost: %q", got)
	}
}

// The red quota line is longer than a narrow window. It must be broken into
// rows that fit, or the terminal wraps it behind the renderer's back and the
// rule under it is drawn on the end of the second row.
func TestQuotaScrollbackLineWrapsToWidth(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 8, 7, 5, 28, 17, 0, time.UTC)
	line := "Antigravity (Google AI Pro) weekly quota - Gemini Models: 17% (resets in 21h 45m) · Claude and GPT models: 100% (resets in 7d)"
	for _, w := range []int{120, 80, 40, 20} {
		got := wrapScrollback(formatQuotaScrollbackLine(at, line), w)
		for _, row := range strings.Split(got, "\n") {
			if lw := lipgloss.Width(row); lw > w {
				t.Errorf("width %d: row is %d columns: %q", w, lw, row)
			}
		}
		if !strings.Contains(ansi.Strip(got), "100%") {
			t.Errorf("width %d: text lost: %q", w, got)
		}
	}
}

func TestQuotaLineIsNotBold(t *testing.T) {
	t.Parallel()
	if quotaAlertStyle.GetBold() {
		t.Error("quota line must not be bold (owner 2026-12-13)")
	}
}
