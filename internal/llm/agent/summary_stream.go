package agent

import (
	"context"
	"errors"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// summaryStreamer is the one provider method a summary needs.
type summaryStreamer interface {
	StreamResponse(ctx context.Context, messages []message.Message, tools []tools.BaseTool) <-chan provider.ProviderEvent
}

// streamSummary asks for the summary as a stream instead of one blocking call.
//
// GORILLA FIX (2026-12-09, qwen.4 trial, plan G1.2): /compact sent the whole
// history in one non-streaming SendMessages call. A non-streaming answer has no
// progress at all until the full summary is written, so the header wait cut it
// off twice ("the server took the request and sent nothing back, twice") and
// the session could never be shortened. A stream is bounded by the stall timer,
// which resets on every chunk, as the normal answer path already is.
//
// A reasoning model may put its whole answer in the thinking channel and leave
// the content empty; the trial's last generations ended content:"" with
// finish_reason stop. The thinking text is then the summary rather than
// "empty summary returned".
func streamSummary(ctx context.Context, p summaryStreamer, msgs []message.Message) (*provider.ProviderResponse, error) {
	var content, thinking strings.Builder
	var final *provider.ProviderResponse
	for ev := range p.StreamResponse(ctx, msgs, make([]tools.BaseTool, 0)) {
		switch ev.Type {
		case provider.EventContentDelta:
			content.WriteString(ev.Content)
		case provider.EventThinkingDelta:
			thinking.WriteString(ev.Thinking)
		case provider.EventError:
			if ev.Error == nil {
				return nil, errors.New("the provider reported an error with no text")
			}
			return nil, ev.Error
		case provider.EventComplete:
			final = ev.Response
		}
	}
	if err := ctx.Err(); err != nil && final == nil {
		return nil, err
	}
	if final == nil {
		final = &provider.ProviderResponse{}
	}
	out := *final
	if strings.TrimSpace(out.Content) == "" {
		out.Content = content.String()
	}
	if strings.TrimSpace(out.Content) == "" {
		out.Content = thinking.String()
	}
	return &out, nil
}

// summaryNonStreaming is the blocking call kept as a fallback.
type summaryNonStreaming interface {
	SendMessages(ctx context.Context, messages []message.Message, tools []tools.BaseTool) (*provider.ProviderResponse, error)
}

// summaryRequest streams the summary (plan G1.2: the stall timer instead of
// the header wait) and falls back to one blocking call only when the stream
// ended with neither text nor an error, which a provider without streaming
// support does.
func summaryRequest(ctx context.Context, p interface {
	summaryStreamer
	summaryNonStreaming
}, msgs []message.Message) (*provider.ProviderResponse, error) {
	resp, err := streamSummary(ctx, p, msgs)
	if err != nil || strings.TrimSpace(resp.Content) != "" {
		return resp, err
	}
	return p.SendMessages(ctx, msgs, nil)
}
