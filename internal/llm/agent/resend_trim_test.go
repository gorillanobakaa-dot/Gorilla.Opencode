package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

// Plan G1.7: old tool outputs are left out only when the input is mostly
// re-sent and the server has shown no prompt cache.
func TestTrimResentOnlyWithoutCache(t *testing.T) {
	big := strings.Repeat("x", 5000)
	msgs := []message.Message{{Role: message.Tool, Parts: []message.ContentPart{message.ToolResult{ToolCallID: "1", Content: big}}}}
	heavy := session.Session{ID: "s", CumulativePromptTokens: 100_000, ResentTokens: 96_000}
	trimmed := func(a *agent, s session.Session) bool {
		return a.trimResent(s, msgs, len(msgs))[0].ToolResults()[0].Content != big
	}

	a := &agent{}
	if trimmed(a, heavy) {
		t.Fatal("trimmed before any call showed whether there is a cache")
	}
	a.noteCache("s", provider.TokenUsage{InputTokens: 100})
	if !trimmed(a, heavy) {
		t.Fatal("mostly re-sent with no cache was not trimmed")
	}
	if msgs[0].ToolResults()[0].Content != big {
		t.Fatal("the stored history was changed")
	}
	light := heavy
	light.ResentTokens = 20_000
	if trimmed(a, light) {
		t.Fatal("trimmed although little is re-sent")
	}
	a.noteCache("s", provider.TokenUsage{CacheReadTokens: 90})
	a.noteCache("s", provider.TokenUsage{InputTokens: 100})
	if trimmed(a, heavy) {
		t.Fatal("trimmed although the server has a cache")
	}
}
