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

// The line under an answer names the model the server says answered, so a model
// that repeats an earlier answer ("I'm Gemini Helium") cannot hide which one
// really did (owner, 2026-12-20).
func TestSummaryNamesTheModelTheServerSaysAnswered(t *testing.T) {
	s := Speed{FirstMS: 939, OutputTokens: 235, ReasoningTokens: 212, Served: "gemini-2.5-flash-lite"}
	if got := s.Summary(); !strings.HasSuffix(got, ", answered by gemini-2.5-flash-lite") {
		t.Errorf("Summary() = %q, want it to end with the served model", got)
	}
	if strings.Contains((Speed{FirstMS: 939}).Summary(), "answered by") {
		t.Error("no served model from the server: say nothing, never guess")
	}
}
