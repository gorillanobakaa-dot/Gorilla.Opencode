package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

func p148ToolMsg(id, content string) message.Message {
	return message.Message{Role: message.Tool, Parts: []message.ContentPart{message.ToolResult{ToolCallID: id, Content: content}}}
}

// P148 #8: at 8K of a 1M window nothing is left out: the brief read two steps
// ago is still in what is sent.
func TestPruningKeepsAReadAt8KOfALargeWindow(t *testing.T) {
	brief := strings.Repeat("b", 32_000) // about 8K tokens
	msgs := []message.Message{p148ToolMsg("1", brief), p148ToolMsg("2", strings.Repeat("c", 3000))}
	a := &agent{}
	a.setProv(&midTurnFakeProvider{model: models.Model{ContextWindow: 1_000_000}})
	a.noteCache("s", provider.TokenUsage{InputTokens: 100})
	s := session.Session{ID: "s", CumulativePromptTokens: 100_000, ResentTokens: 96_000, PromptTokens: 8_000}
	got := a.trimResent(s, msgs, len(msgs))
	if got[0].ToolResults()[0].Content != brief {
		t.Fatal("the brief was left out at 8K tokens of a 1M window")
	}
}

// P148 #8: when the window really is filling, the newest reads that fit in an
// eighth of it stay whole and only the older ones are left out.
func TestPruningKeepsTheNewestReadsWhenTheWindowFills(t *testing.T) {
	old := strings.Repeat("o", 600_000)
	brief := strings.Repeat("b", 32_000)
	msgs := []message.Message{p148ToolMsg("1", old), p148ToolMsg("2", brief)}
	a := &agent{}
	a.setProv(&midTurnFakeProvider{model: models.Model{ContextWindow: 1_000_000}})
	a.noteCache("s", provider.TokenUsage{InputTokens: 100})
	s := session.Session{ID: "s", CumulativePromptTokens: 900_000, ResentTokens: 850_000, PromptTokens: 300_000}
	got := a.trimResent(s, msgs, len(msgs))
	if got[1].ToolResults()[0].Content != brief {
		t.Error("the newest read was left out although it fits the budget")
	}
	if got[0].ToolResults()[0].Content == old {
		t.Error("the oldest, largest output should have been left out")
	}
	if msgs[0].ToolResults()[0].Content != old {
		t.Error("the stored history was changed")
	}
}
