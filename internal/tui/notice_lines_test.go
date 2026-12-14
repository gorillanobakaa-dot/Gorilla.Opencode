package tui

import (
	"strings"
	"testing"
)

// G7.5a: start notices ran together as "PROBLEM ... | PROBLEM ..."; one per line.
func TestJoinNoticesOnePerLine(t *testing.T) {
	t.Parallel()
	got := joinNotices([]string{"PROBLEM: a", "PROBLEM: b"})
	if strings.Contains(got, " | ") || len(strings.Split(got, "\n")) != 2 {
		t.Fatalf("notices not one per line: %q", got)
	}
}
