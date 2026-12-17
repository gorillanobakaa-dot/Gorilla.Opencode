package message

import (
	"strings"
	"testing"
)

func TestLiveSummaryShowsInOutAndRate(t *testing.T) {
	s := Speed{PromptTokens: 1200, OutputTokens: 100, StreamMS: 5000}
	got := s.LiveSummary()
	for _, want := range []string{"in 1200", "out ~100", "tok/s"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q lacks %q", got, want)
		}
	}
	if strings.Contains((Speed{OutputTokens: 3}).LiveSummary(), "tok/s") {
		t.Error("a burst is not a rate")
	}
}
