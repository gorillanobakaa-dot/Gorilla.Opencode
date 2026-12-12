package chat

import (
	"github.com/opencode-ai/opencode/internal/llm/provider"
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

func TestLiveMeterShowsPromptProgressThenTokens(t *testing.T) {
	var l liveMeter
	t0 := time.Unix(2000, 0)
	// the endpoint reports how much of the prompt it has read
	snap := provider.Progress{Active: true, PromptTotal: 3000, PromptDone: 1500, PromptExact: true}
	if got := l.ObserveWith(t0.Add(130*time.Second), 0, 0, snap); !strings.Contains(got, "1500/3000 (50%)") {
		t.Fatalf("prompt progress missing: %q", got)
	}
	// an endpoint that reports nothing: an estimate, marked ~
	var e liveMeter
	est := provider.Progress{Active: true, PromptTotal: 900, PromptDone: -1}
	if got := e.ObserveWith(t0, 0, 0, est); !strings.Contains(got, "~900") {
		t.Fatalf("estimate not marked: %q", got)
	}
	// words arriving: counted deltas are ~, reported timings are exact
	var g liveMeter
	counted := provider.Progress{Active: true, PromptTotal: 3000, PromptExact: true, Generated: 20, TokPerSec: 9.1}
	g.ObserveWith(t0, 40, 40, counted)
	if got := g.ObserveWith(t0.Add(2*time.Second), 400, 400, counted); !strings.Contains(got, "~20 tokens") || !strings.Contains(got, "~9.1 tok/s") || !strings.Contains(got, "prompt 3000") {
		t.Fatalf("counted: %q", got)
	}
	exact := counted
	exact.GenExact = true
	if got := g.ObserveWith(t0.Add(4*time.Second), 800, 800, exact); strings.Contains(got, "~20") || !strings.Contains(got, "20 tokens, 9.1 tok/s") {
		t.Fatalf("exact: %q", got)
	}
}
