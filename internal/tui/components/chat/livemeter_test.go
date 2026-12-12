package chat

import (
	"github.com/opencode-ai/opencode/internal/message"
	"strings"
	"testing"
	"time"
)

func TestLiveMeterChangesDuringStream(t *testing.T) {
	var l liveMeter
	t0 := time.Unix(1000, 0)
	w := l.Observe(t0.Add(5*time.Second), 0, 0)
	if !strings.Contains(w, "first word") || strings.Contains(strings.ToLower(w), "stuck") {
		t.Fatalf("wait text: %q", w)
	}
	seen := map[string]bool{}
	for i := 1; i <= 5; i++ {
		now := t0.Add(time.Duration(10+i) * time.Second)
		seen[l.Observe(now, 400*i, 200*i)] = true
	}
	if len(seen) < 3 {
		t.Fatalf("meter did not change during stream: %v", seen)
	}
	got := l.Observe(t0.Add(16*time.Second), 2000, 1000)
	for _, w := range []string{"thinking", "answer", "tok/s"} {
		if !strings.Contains(got, w) {
			t.Errorf("%q missing %q", got, w)
		}
	}
	// within the same second the text stays put
	if a, b := l.Observe(t0.Add(16*time.Second+100*time.Millisecond), 2100, 1100), got; a != b {
		t.Errorf("refreshed inside one second: %q vs %q", a, b)
	}
}

func TestTurnCharsCountsOnlyThisTurn(t *testing.T) {
	m := &messagesCmp{messages: []message.Message{
		{Role: message.Assistant, Parts: []message.ContentPart{message.TextContent{Text: "old answer"}}},
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "q"}}},
		{Role: message.Assistant, Parts: []message.ContentPart{message.ReasoningContent{Thinking: "abcd"}}},
	}}
	th, an := m.turnChars()
	if th != 4 || an != 0 {
		t.Fatalf("got %d,%d", th, an)
	}
}
