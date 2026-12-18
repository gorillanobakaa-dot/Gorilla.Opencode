package provider

import (
	"context"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// fakeStreamClient plays one provider's stream: thinking, words, then usage.
// It never touches the meter itself: only baseProvider.StreamResponse may.
type fakeStreamClient struct {
	gate  chan struct{} // closed to let the final event through
	seen  chan struct{} // receives once the deltas were sent
	usage TokenUsage
}

func (f *fakeStreamClient) send(context.Context, []message.Message, []tools.BaseTool) (*ProviderResponse, error) {
	return nil, nil
}

func (f *fakeStreamClient) stream(context.Context, []message.Message, []tools.BaseTool) <-chan ProviderEvent {
	ch := make(chan ProviderEvent)
	go func() {
		defer close(ch)
		ch <- ProviderEvent{Type: EventThinkingDelta, Thinking: "hm"}
		ch <- ProviderEvent{Type: EventContentDelta, Content: "a"}
		ch <- ProviderEvent{Type: EventContentDelta, Content: "b"}
		f.seen <- struct{}{}
		<-f.gate
		ch <- ProviderEvent{Type: EventComplete, Response: &ProviderResponse{Usage: f.usage}}
	}()
	return ch
}

// Every provider's stream goes through baseProvider.StreamResponse, so the meter
// has prompt and generated counts mid-stream, exact ones after, and the last
// values stay once the stream is over - whichever provider it is.
func TestEveryProviderStreamFeedsTheLiveMeter(t *testing.T) {
	t.Setenv("GORILLA_OPENCODE_STREAM", "1")
	for _, name := range []string{"anthropic", "openai", "gemini", "geminica", "antigravity", "chatgpt"} {
		t.Run(name, func(t *testing.T) {
			f := &fakeStreamClient{gate: make(chan struct{}), seen: make(chan struct{}, 1),
				usage: TokenUsage{InputTokens: 4000, OutputTokens: 77}}
			p := &baseProvider[*fakeStreamClient]{client: f}
			msg := message.Message{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: string(make([]byte, 4000))}}}
			ch := p.StreamResponse(context.Background(), []message.Message{msg}, nil)
			// Read before waiting on seen: the wrapper's channel is unbuffered, so
			// the fake cannot finish sending until somebody reads.
			var got []ProviderEvent
			for len(got) < 3 {
				ev, ok := <-ch
				if !ok || ev.Type == EventError {
					t.Fatalf("%s: stream ended early: %+v", name, ev)
				}
				got = append(got, ev)
			}
			<-f.seen
			mid := CurrentProgress()
			if !mid.Active || mid.PromptTotal <= 0 || mid.Generated != 3 || mid.GenExact {
				t.Fatalf("%s mid-stream: %+v", name, mid)
			}
			close(f.gate)
			for range ch {
			}
			end := CurrentProgress()
			if end.Active || end.PromptTotal != 4000 || !end.PromptExact || end.Generated != 77 || !end.GenExact {
				t.Fatalf("%s after the stream: %+v", name, end)
			}
		})
	}
}
