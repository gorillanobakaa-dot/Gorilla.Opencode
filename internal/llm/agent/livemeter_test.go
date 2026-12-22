package agent

import (
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
)

func TestLiveMeterIsThrottledAndCountsEveryChunk(t *testing.T) {
	now := time.Unix(1000, 0)
	c := newStreamClockAt(func() time.Time { return now })
	ev := provider.ProviderEvent{Type: provider.EventContentDelta, Content: "abcdefgh"} // 2 tokens

	if _, ok := c.live(ev, 500); !ok {
		t.Fatal("the first chunk must publish")
	}
	published := 0
	for i := 0; i < 10; i++ { // ten chunks inside one 250 ms window
		now = now.Add(20 * time.Millisecond)
		if _, ok := c.live(ev, 500); ok {
			published++
		}
	}
	if published != 0 {
		t.Errorf("chunks inside the window published %d times", published)
	}
	now = now.Add(300 * time.Millisecond)
	s, ok := c.live(ev, 500)
	if !ok {
		t.Fatal("a chunk after the window must publish")
	}
	if s.PromptTokens != 500 || s.OutputTokens != 24 { // 12 chunks * 8 chars / 4
		t.Errorf("want in 500 out 24, got in %d out %d", s.PromptTokens, s.OutputTokens)
	}
	if _, ok := c.live(provider.ProviderEvent{Type: provider.EventComplete}, 0); ok {
		t.Error("a non-text event must not publish")
	}
}

func TestLiveSpeedIsSetAndCleared(t *testing.T) {
	setLiveSpeed("live-s", message.Speed{OutputTokens: 10})
	if s, ok := LiveSpeed("live-s"); !ok || s.OutputTokens != 10 {
		t.Fatalf("live speed not stored: %v %v", s, ok)
	}
	clearLiveSpeed("live-s")
	if _, ok := LiveSpeed("live-s"); ok {
		t.Fatal("live speed must clear")
	}
}
