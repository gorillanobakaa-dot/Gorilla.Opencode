package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
)

// G5.1: reading time, prompt tokens, speed and ETA; last values kept; no tok/s
// for a call under 1 s or 20 tokens.
func TestMeterLine(t *testing.T) {
	last := message.Speed{FirstMS: 10_000, StreamMS: 10_000, PromptTokens: 1000, OutputTokens: 201}
	snap := provider.Progress{Active: true, PromptTotal: 3000, PromptDone: -1}
	got := meterLine(true, "reading prompt ~3000 tokens, 10s so far", true, snap, 10*time.Second, last)
	for _, want := range []string{"~3000 tokens", "10s", "~100 tok/s", "ETA ~20s"} {
		if !strings.Contains(got, want) {
			t.Errorf("reading line lacks %q: %q", want, got)
		}
	}
	if got := meterLine(true, "~12 answer, ~5.0 tok/s", false, snap, 0, last); got != "~12 answer, ~5.0 tok/s" {
		t.Errorf("writing line: %q", got)
	}
	if got, want := meterLine(false, "", true, provider.Progress{}, 0, last), "last answer: read 10s (1000 tokens, ~100 tok/s) | write 20.0 tok/s (201 tokens)"; got != want {
		t.Errorf("last values:\n got %q\nwant %q", got, want)
	}
	for _, s := range []message.Speed{
		{FirstMS: 500, StreamMS: 900, OutputTokens: 100},
		{FirstMS: 500, StreamMS: 5000, OutputTokens: 19},
	} {
		if r := s.TokensPerSecond(); r != 0 {
			t.Errorf("%+v must have no tok/s, got %.1f", s, r)
		}
	}
}
