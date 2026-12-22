package core

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// Owner screenshot 2026-12-17: the bar stopped short of the right edge and the
// folder was cut to "C:\Us". The bar fills the width at every size.
func TestBarSpansTheWholeWidth(t *testing.T) {
	for _, w := range []int{80, 120, 240} {
		m := statusCmp{width: w, session: session.Session{ID: "s1", PromptTokens: 13, CompletionTokens: 13}, info: util.InfoMsg{}}
		out := m.View()
		if strings.Contains(out, "\n") {
			t.Errorf("w=%d: bar wrapped onto several rows", w)
		}
		if got := lipgloss.Width(out); got != w {
			t.Errorf("w=%d: bar is %d columns wide", w, got)
		}
	}
}

func TestFitPathKeepsDriveAndLastFolder(t *testing.T) {
	p := `C:\Users\someone\Documents\Scripts\Fieldkit\state\jobs\project-name` // privacy-scan: allow
	for _, w := range []int{4, 8, 12, 20, 33, 60} {
		got := fitPath(p, w)
		if ansi.StringWidth(got) > w {
			t.Errorf("w=%d: %q is %d wide", w, got, ansi.StringWidth(got))
		}
	}
	got := fitPath(p, 30)
	if !strings.HasPrefix(got, "C:") || !strings.HasSuffix(got, "project-name") || !strings.Contains(got, "...") {
		t.Errorf("want drive, ellipsis and last folder, got %q", got)
	}
	if fitPath(`C:\a`, 30) != `C:\a` {
		t.Errorf("a path that fits must not change")
	}
	if fitPath(p, 0) != "" {
		t.Errorf("zero width must give nothing")
	}
}
