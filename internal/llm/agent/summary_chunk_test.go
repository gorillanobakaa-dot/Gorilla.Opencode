package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

type smallWindow struct {
	fakeSummaryStream
	window   int64
	requests [][]message.Message
}

func (s *smallWindow) Model() models.Model { return models.Model{ContextWindow: s.window} }

func (s *smallWindow) StreamResponse(_ context.Context, msgs []message.Message, _ []tools.BaseTool) <-chan provider.ProviderEvent {
	s.requests = append(s.requests, msgs)
	ch := make(chan provider.ProviderEvent, 2)
	ch <- provider.ProviderEvent{Type: provider.EventContentDelta, Content: fmt.Sprintf("part %d", len(s.requests))}
	ch <- provider.ProviderEvent{Type: provider.EventComplete, Response: &provider.ProviderResponse{Usage: provider.TokenUsage{InputTokens: 10}}}
	close(ch)
	return ch
}

func (s *smallWindow) SendMessages(context.Context, []message.Message, []tools.BaseTool) (*provider.ProviderResponse, error) {
	return &provider.ProviderResponse{}, nil
}

// Plan G1.2b: a history several times the window is summarized in requests that
// each fit, the earlier summary is carried forward, and no tool call is split
// from its result.
func TestSummarizeHistoryLargerThanWindow(t *testing.T) {
	var history []message.Message
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("c%d", i)
		history = append(history,
			message.Message{Role: message.Assistant, Parts: []message.ContentPart{message.ToolCall{ID: id, Name: "view", Input: "{}"}}},
			message.Message{Role: message.Tool, Parts: []message.ContentPart{message.ToolResult{ToolCallID: id, Content: strings.Repeat("x", 3500)}}})
	}
	// One result bigger than the whole window.
	history = append(history, userText(strings.Repeat("y", 100_000)))

	p := &smallWindow{window: 8000}
	resp, err := summarizeHistory(context.Background(), p, history, "Summarize.")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.requests) < 2 {
		t.Fatalf("expected several requests, got %d", len(p.requests))
	}
	budget := UsableWindow(p.Model())
	for i, req := range p.requests {
		if n := EstimateRequestTokens("", req, nil); n > budget {
			t.Errorf("request %d is %d tokens, window allows %d", i, n, budget)
		}
		if i > 0 && !strings.Contains(req[0].AllText(), fmt.Sprintf("part %d", i)) {
			t.Errorf("request %d does not carry the previous summary", i)
		}
		for j, m := range req {
			if m.Role == message.Tool && (j == 0 || len(req[j-1].ToolCalls()) == 0) {
				t.Errorf("request %d: tool result separated from its call", i)
			}
		}
	}
	if want := int64(10 * len(p.requests)); resp.Usage.InputTokens != want {
		t.Errorf("usage of all requests not added: %d, want %d", resp.Usage.InputTokens, want)
	}
	if resp.Content != fmt.Sprintf("part %d", len(p.requests)) {
		t.Errorf("final summary is %q", resp.Content)
	}
}
