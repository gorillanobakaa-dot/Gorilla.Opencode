package provider

import (
	"strings"
	"testing"
)

// The owner's screenshot (2026-12-18): 1375 tokens in about 34 big pieces; the
// provider said 279.8 tok/s and the meter said 6.79, because it counted pieces,
// not tokens. The live count must be near the real number of tokens.
func TestLiveSpeedCountsTokensNotPieces(t *testing.T) {
	in := make(chan ProviderEvent)
	out := meterStream(in, 0)
	piece := strings.Repeat("word ", 32) // 160 characters, about 40 tokens
	go func() {
		for i := 0; i < 34; i++ {
			in <- ProviderEvent{Type: EventContentDelta, Content: piece}
		}
		close(in)
	}()
	for range out {
	}
	if p := CurrentProgress(); p.Generated < 34*30 {
		t.Fatalf("34 pieces of 160 characters counted as %d tokens; want about 1360", p.Generated)
	}
}

func TestDeltaTokens(t *testing.T) {
	for _, c := range []struct {
		s    string
		want int
	}{{"", 1}, {"a", 1}, {"abcd", 1}, {"abcde", 2}, {strings.Repeat("x", 160), 40}} {
		if got := deltaTokens(c.s); got != c.want {
			t.Errorf("deltaTokens(%d chars) = %d, want %d", len(c.s), got, c.want)
		}
	}
}
