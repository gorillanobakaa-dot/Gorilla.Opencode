package agent

import (
	"context"
	"errors"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

type fakeSummaryStream []provider.ProviderEvent

func (f fakeSummaryStream) StreamResponse(context.Context, []message.Message, []tools.BaseTool) <-chan provider.ProviderEvent {
	ch := make(chan provider.ProviderEvent, len(f))
	for _, ev := range f {
		ch <- ev
	}
	close(ch)
	return ch
}

// Plan G1.2 (qwen.4 trial): the summary is read from a stream; content deltas
// count, and a reasoning model that answers only in thinking still gives a summary.
func TestStreamSummaryCollectsContentAndFallsBackToThinking(t *testing.T) {
	got, err := streamSummary(context.Background(), fakeSummaryStream{
		{Type: provider.EventContentDelta, Content: "We changed "},
		{Type: provider.EventContentDelta, Content: "the font."},
		{Type: provider.EventComplete, Response: &provider.ProviderResponse{}},
	}, nil)
	if err != nil || got.Content != "We changed the font." {
		t.Fatalf("content deltas: got %q, %v", got.Content, err)
	}

	got, err = streamSummary(context.Background(), fakeSummaryStream{
		{Type: provider.EventThinkingDelta, Thinking: "Summary: font 22, plan G."},
		{Type: provider.EventComplete, Response: &provider.ProviderResponse{Content: ""}},
	}, nil)
	if err != nil || got.Content != "Summary: font 22, plan G." {
		t.Fatalf("thinking fallback: got %q, %v", got.Content, err)
	}

	got, err = streamSummary(context.Background(), fakeSummaryStream{
		{Type: provider.EventContentDelta, Content: "partial"},
		{Type: provider.EventComplete, Response: &provider.ProviderResponse{Content: "final text"}},
	}, nil)
	if err != nil || got.Content != "final text" {
		t.Fatalf("final response wins: got %q, %v", got.Content, err)
	}

	boom := errors.New("timeout awaiting response headers")
	if _, err = streamSummary(context.Background(), fakeSummaryStream{{Type: provider.EventError, Error: boom}}, nil); !errors.Is(err, boom) {
		t.Fatalf("stream error must be returned, got %v", err)
	}
}
