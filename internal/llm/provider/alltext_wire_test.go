package provider

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

// 2026-12-07: the Fieldkit hint and the plan mode instructions are a second
// text part beside the person's words, and every provider sent only the first.
func TestEveryProviderSendsAllTheTextOfAMessage(t *testing.T) {
	msgs := []message.Message{{Role: message.User, Parts: []message.ContentPart{
		message.TextContent{Text: "the person's words"},
		message.TextContent{Text: "what the program adds"},
	}}}
	for name, wire := range map[string]any{
		"anthropic":                    (&anthropicClient{}).convertMessages(msgs),
		"chatgpt":                      cgConvertMessages(msgs),
		"code assist, and antigravity": caConvertMessages(msgs, true),
		"gemini":                       (&geminiClient{}).convertMessages(msgs),
		"openai, and every compatible": (&openaiClient{}).convertMessages(msgs),
	} {
		b, err := json.Marshal(wire)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		words, added := strings.Index(string(b), "the person's words"), strings.Index(string(b), "what the program adds")
		if words < 0 || added < words {
			t.Errorf("%s sends %s", name, b)
		}
	}
}
