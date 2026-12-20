package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// G17.14: in a narrow window the quota reading wraps whole words, is said once,
// and is red only when it is low.
func TestQuotaReadingNarrowWindowSaidOnceCalm(t *testing.T) {
	line := "Antigravity (Google AI Pro) weekly quota — Gemini Models: 39% (resets in 6d) · Claude and GPT models: 100%"
	words := strings.Fields(line)
	for _, w := range []int{80, 60} {
		out := ansi.Strip(wrapScrollback(formatQuotaReadingLine(time.Unix(0, 0), line, false), w))
		for _, row := range strings.Split(out, "\n") {
			if ansi.StringWidth(row) > w {
				t.Fatalf("width %d: row wider than window: %q", w, row)
			}
		}
		got := strings.Fields(out)
		for _, word := range words {
			found := false
			for _, g := range got {
				if g == word {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("width %d: word %q was cut:\n%s", w, word, out)
			}
		}
		if n := strings.Count(out, "weekly quota"); n != 1 {
			t.Fatalf("width %d: quota said %d times, want once", w, n)
		}
	}
	if quotaLineNeedsFooter(true) {
		t.Fatal("with the scrollback on, the footer must not repeat the quota reading")
	}
	if !quotaLineNeedsFooter(false) {
		t.Fatal("without a scrollback the footer is the only place for the reading")
	}
}

func TestQuotaReadingRedOnlyWhenLow(t *testing.T) {
	const red = 0.10
	if quotaLineIsAlarm(util.InfoTypeInfo, map[string]float64{"a": 0.39, "b": 1}, red) {
		t.Fatal("39% and 100% left are information, not an alarm")
	}
	if !quotaLineIsAlarm(util.InfoTypeInfo, map[string]float64{"a": 0.05}, red) {
		t.Fatal("5% left is under the threshold: red")
	}
	if !quotaLineIsAlarm(util.InfoTypeError, nil, red) {
		t.Fatal("an error stays red")
	}
	calm := formatQuotaReadingLine(time.Unix(0, 0), "x", false)
	if calm != ansi.Strip(calm) {
		t.Fatalf("a calm reading carries no colour: %q", calm)
	}
}
