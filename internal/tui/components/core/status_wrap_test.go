package core

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Owner screenshot 2026-12-18: a long message on the blue bar was cut short
// even on its own extra row. It must wrap, every word kept, no row too wide.
func TestLongStatusMessageWrapsInFull(t *testing.T) {
	msg := "Still waiting on the model - a quiet endpoint is usually warming up, not stuck. " +
		"First reply can take a minute on a shared/free model. Press esc to cancel."
	got := wrapStatusMsg(msg, 60)
	if strings.Contains(got, "...") {
		t.Fatalf("message cut short:\n%s", got)
	}
	if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(msg), " ") {
		t.Fatalf("words lost:\n%s", got)
	}
	for _, l := range strings.Split(got, "\n") {
		if ansi.StringWidth(l) > 60 {
			t.Errorf("row wider than 60: %q", l)
		}
	}
}

func TestVeryLongStatusMessageStopsAtMaxRows(t *testing.T) {
	got := wrapStatusMsg(strings.Repeat("word ", 400), 40)
	rows := strings.Split(got, "\n")
	if len(rows) != statusMsgMaxRows || !strings.HasSuffix(rows[len(rows)-1], "...") {
		t.Fatalf("want %d rows ending in ..., got %d:\n%s", statusMsgMaxRows, len(rows), got)
	}
}
