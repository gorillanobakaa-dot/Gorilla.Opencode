package message

import "testing"

// Owner screenshot 2026-12-18 (Gemini 4 Carbon on Antigravity): 14,634 output
// tokens of which most was silent thinking, written in about 15 s, showed
// 977.9 tok/s. Silent thinking happens before the first word, so the writing
// speed counts only what was written during the stream.
func TestSilentThinkingIsNotWritingSpeed(t *testing.T) {
	s := Speed{FirstMS: 141_000, StreamMS: 14_964, OutputTokens: 14_634, ReasoningTokens: 13_700}
	if r := s.TokensPerSecond(); r > 100 {
		t.Fatalf("%.1f tok/s: silent thinking counted as writing", r)
	}
	if got := s.WrittenTokens(); got != 934 {
		t.Errorf("written %d, want 934", got)
	}
}

// Thinking that streams (Anthropic, LM Studio) happens inside StreamMS: it counts.
func TestStreamedThinkingCountsAsWriting(t *testing.T) {
	s := Speed{StreamMS: 78_700, OutputTokens: 310, ReasoningTokens: 250, ThinkingStreamed: true}
	if r := s.TokensPerSecond(); r < 3.9 || r > 3.95 {
		t.Errorf("%.2f tok/s, want ~3.93", r)
	}
}
