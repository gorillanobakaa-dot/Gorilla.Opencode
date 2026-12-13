package agent

// GORILLA OVERRIDE (2026-12-13, plan G1.2b): a history larger than the
// summarizer's window could not be summarized at all, so /compact failed
// exactly when it was needed most. It is now summarized in pieces: the oldest
// part first, then that summary together with the next part, until the rest
// fits. A tool call is never separated from its result.

import (
	"context"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
)

// summaryOverhead covers the summarizer's system prompt and the instruction.
const summaryOverhead = 1024

const summaryPartPrompt = "Summarize the conversation above, which is only the OLDEST part of a longer one. Keep exact file paths, findings, decisions, errors and next steps."

const summaryCarryHeader = "Summary of the earlier part of this conversation:\n"

type summaryModel interface {
	summaryStreamer
	summaryNonStreaming
	Model() models.Model
}

// summarizeHistory asks for one summary of history, in as many requests as the
// model's window needs. The usage of every request is added to the response.
func summarizeHistory(ctx context.Context, p summaryModel, history []message.Message, prompt string) (*provider.ProviderResponse, error) {
	budget := UsableWindow(p.Model()) - summaryOverhead
	carried := ""
	rest := history
	// One huge output is clipped first, so it does not cost a request of its own.
	if budget > 0 {
		rest = clipParts(history, budget/2)
	}
	var spent provider.TokenUsage
	for {
		var head []message.Message
		if carried != "" {
			head = []message.Message{userText(summaryCarryHeader + carried)}
		}
		take, ask := len(rest), prompt
		if budget > 0 && requestSize(head, rest, prompt) > budget {
			take = chunkLen(head, rest, summaryPartPrompt, budget)
			if take < len(rest) {
				ask = summaryPartPrompt
			}
		}
		chunk := rest[:take]
		if budget > 0 && requestSize(head, chunk, ask) > budget {
			chunk = clipMessages(chunk, budget-requestSize(head, nil, ask))
		}
		req := append(append(append([]message.Message{}, head...), chunk...), userText(ask))
		resp, err := summaryRequest(ctx, p, req)
		if err != nil {
			return nil, err
		}
		addUsage(&spent, resp.Usage)
		rest = rest[take:]
		// An empty part would silently forget everything in it.
		if len(rest) == 0 || strings.TrimSpace(resp.Content) == "" {
			out := *resp
			out.Usage = spent
			return &out, nil
		}
		carried = strings.TrimSpace(resp.Content)
		// The carried text must leave room for new material in the next pass.
		if budget > 0 {
			carried = clipText(carried, budget/3)
		}
	}
}

func userText(s string) message.Message {
	return message.Message{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: s}}}
}

func requestSize(head, body []message.Message, prompt string) int {
	return EstimateRequestTokens("", head, nil) + EstimateRequestTokens("", body, nil) + estimateTokens(prompt) + perMessageOverhead
}

// chunkLen is how many leading messages fit the budget, cut only between
// groups. At least one group is always taken, so the loop always advances.
func chunkLen(head, msgs []message.Message, prompt string, budget int) int {
	fit := 0
	for end := 0; end < len(msgs); {
		end++
		for end < len(msgs) && msgs[end].Role == message.Tool {
			end++
		}
		if fit > 0 && requestSize(head, msgs[:end], prompt) > budget {
			break
		}
		fit = end
	}
	return fit
}

// clipMessages shortens the texts and tool outputs of one oversized group so
// that it fits in budget tokens. The stored conversation is not changed.
func clipMessages(msgs []message.Message, budget int) []message.Message {
	pieces := 0
	for _, m := range msgs {
		pieces += len(m.Parts)
	}
	if pieces == 0 {
		return msgs
	}
	return clipParts(msgs, budget/pieces)
}

// clipParts limits every text and tool output to share tokens.
func clipParts(msgs []message.Message, share int) []message.Message {
	out := make([]message.Message, len(msgs))
	for i, m := range msgs {
		parts := make([]message.ContentPart, len(m.Parts))
		for j, p := range m.Parts {
			switch v := p.(type) {
			case message.TextContent:
				v.Text = clipText(v.Text, share)
				parts[j] = v
			case message.ToolResult:
				v.Content = clipText(v.Content, share)
				v.Metadata = ""
				parts[j] = v
			default:
				parts[j] = p
			}
		}
		m.Parts = parts
		out[i] = m
	}
	return out
}

// clipText keeps the start and end of s within about tokens tokens.
func clipText(s string, tokens int) string {
	limit := int(float64(tokens) * charsPerToken)
	if limit < 200 {
		limit = 200
	}
	if len(s) <= limit {
		return s
	}
	half := (limit - 40) / 2
	return strings.ToValidUTF8(s[:half], "") + "\n[... cut to fit the summary ...]\n" + strings.ToValidUTF8(s[len(s)-half:], "")
}

func addUsage(sum *provider.TokenUsage, u provider.TokenUsage) {
	in, out := sum.InputTokens+u.InputTokens, sum.OutputTokens+u.OutputTokens
	created, read := sum.CacheCreationTokens+u.CacheCreationTokens, sum.CacheReadTokens+u.CacheReadTokens
	reasoning, reported := sum.ReasoningTokens+u.ReasoningTokens, sum.CacheReported || u.CacheReported
	*sum = u
	sum.InputTokens, sum.OutputTokens = in, out
	sum.CacheCreationTokens, sum.CacheReadTokens = created, read
	sum.ReasoningTokens, sum.CacheReported = reasoning, reported
}
