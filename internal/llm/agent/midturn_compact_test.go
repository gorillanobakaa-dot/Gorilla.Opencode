package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/pubsub"
)

type stubCompactProvider struct {
	model   models.Model
	reply   string
	err     error
	calls   int
	lastReq []message.Message
}

func (s *stubCompactProvider) SendMessages(_ context.Context, msgs []message.Message, _ []tools.BaseTool) (*provider.ProviderResponse, error) {
	s.calls++
	s.lastReq = append([]message.Message{}, msgs...)
	if s.err != nil {
		return nil, s.err
	}
	return &provider.ProviderResponse{Content: s.reply}, nil
}

func (s *stubCompactProvider) StreamResponse(_ context.Context, _ []message.Message, _ []tools.BaseTool) <-chan provider.ProviderEvent {
	ch := make(chan provider.ProviderEvent)
	close(ch)
	return ch
}

func (s *stubCompactProvider) Model() models.Model { return s.model }
func (s *stubCompactProvider) SystemPrompt() string { return "system" }

// Stage B2.3: limit is min(85% of usable window, autoCompactMaxTokens).
func TestAutoCompactLimitSmallAndLargeWindows(t *testing.T) {
	if got := config.AutoCompactLimitWithCap(15000, config.DefaultAutoCompactMaxTokens); got != 12750 {
		t.Errorf("15,000 usable window: got %d, want 12750 (85%%)", got)
	}
	if got := config.AutoCompactLimitWithCap(1000000, config.DefaultAutoCompactMaxTokens); got != 150000 {
		t.Errorf("1,000,000 usable window: got %d, want 150000 (fixed cap)", got)
	}
	if got := config.AutoCompactLimitWithCap(1000000, 80000); got != 80000 {
		t.Errorf("custom cap 80,000 on 1M window: got %d, want 80000", got)
	}
}

// Stage B2.2: verbatim carried fields remain unchanged across two summaries.
func TestVerbatimCarryBlockUnchangedAfterTwoSummaries(t *testing.T) {
	msgs1 := []message.Message{
		{
			ID:   "u1",
			Role: message.User,
			Parts: []message.ContentPart{
				message.TextContent{Text: "Implement Stage B2 from docs/P53-ACTION-PLAN.md without breaking /compact"},
			},
		},
		{
			ID:   "a1",
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ToolCall{
					ID:       "tc1",
					Name:     tools.EditToolName,
					Input:    `{"file_path":"internal/llm/agent/agent.go"}`,
					Finished: true,
				},
			},
		},
	}

	block1 := BuildVerbatimCarryBlock(msgs1, "/repo/opencode", "feat/b2-mid-turn-compact")
	for _, want := range []string{
		"Request: Implement Stage B2 from docs/P53-ACTION-PLAN.md without breaking /compact",
		"Plan: docs/P53-ACTION-PLAN.md",
		"Folder: /repo/opencode",
		"Branch: feat/b2-mid-turn-compact",
		"Changed files: internal/llm/agent/agent.go",
		"Done: ",
		"Next: ",
	} {
		if !strings.Contains(block1, want) {
			t.Errorf("first carry block missing %q:\n%s", want, block1)
		}
	}

	// Second summary runs on top of the first summary + another edit.
	msgs2 := []message.Message{
		{
			ID:    "sum1",
			Role:  message.Assistant,
			Parts: []message.ContentPart{message.TextContent{Text: "Model prose summary." + block1}},
		},
		{
			ID:   "a2",
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ToolCall{
					ID:       "tc2",
					Name:     tools.WriteToolName,
					Input:    `{"file_path":"internal/llm/agent/midturn_compact.go"}`,
					Finished: true,
				},
			},
		},
	}

	block2 := BuildVerbatimCarryBlock(msgs2, "/other/ignored", "other-branch")
	for _, want := range []string{
		"Request: Implement Stage B2 from docs/P53-ACTION-PLAN.md without breaking /compact",
		"Plan: docs/P53-ACTION-PLAN.md",
		"Folder: /repo/opencode",
		"Branch: feat/b2-mid-turn-compact",
		"Changed files: internal/llm/agent/agent.go, internal/llm/agent/midturn_compact.go",
	} {
		if !strings.Contains(block2, want) {
			t.Errorf("second carry block altered/lost %q:\n%s", want, block2)
		}
	}
}

// Stage B2.1 + B2.5: small window + long tool output triggers mid-turn
// compaction, preserves tool calls/results, returns compacted history, and
// publishes the one-line notice.
func TestMidTurnCompactTriggersAndEmitsNotice(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	smallModel := models.Model{
		ID:            "test-small",
		Name:          "Test Small",
		ContextWindow: 6000,
		DefaultMaxTokens: 1000,
	}
	prov := &stubCompactProvider{
		model: smallModel,
		reply: "Compacted progress so far: read large output, ready for next step.",
	}
	broker := pubsub.NewBroker[AgentEvent]()
	a := &agent{
		Broker:            broker,
		agentName:         config.AgentCoder,
		provider:          prov,
		summarizeProvider: prov,
	}

	bigOutput := strings.Repeat("line of verbose tool output for testing mid-turn compaction\n", 450)
	toolMsg := message.Message{
		ID:   "t1",
		Role: message.Tool,
		Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "tc1", Content: bigOutput},
		},
	}
	hist := []message.Message{
		{ID: "u1", Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Run long multi-step job"}}},
		{ID: "a1", Role: message.Assistant, Parts: []message.ContentPart{
			message.ToolCall{ID: "tc1", Name: tools.BashToolName, Input: `{"command":"echo hi"}`, Finished: true},
		}},
		toolMsg,
	}

	subCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events := broker.Subscribe(subCtx)

	newHist, didCompact, failed := a.maybeCompactMidTurn(context.Background(), "sess-b2", hist, toolMsg, false)
	if failed || !didCompact {
		t.Fatalf("expected didCompact=true, failed=false; got didCompact=%v failed=%v", didCompact, failed)
	}
	if prov.calls != 1 {
		t.Fatalf("expected 1 summarizer call, got %d", prov.calls)
	}
	if len(newHist) != 1 || !strings.Contains(newHist[0].Content().String(), "Request: Run long multi-step job") {
		t.Fatalf("compacted history missing verbatim request: %#v", newHist)
	}

	select {
	case ev := <-events:
		if !strings.Contains(ev.Payload.Progress, "summarized from ") || !strings.Contains(ev.Payload.Progress, "same session, work continues") {
			t.Errorf("unexpected compact notice: %q", ev.Payload.Progress)
		}
	default:
		t.Errorf("expected AgentEventTypeSummarize notice on broker")
	}
}

// Stage B2.4: a failed summary loses nothing and is not repeated in a loop.
func TestMidTurnCompactFailureLosesNothingAndDoesNotLoop(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	smallModel := models.Model{
		ID:               "test-small-fail",
		Name:             "Test Small Fail",
		ContextWindow:    6000,
		DefaultMaxTokens: 1000,
	}
	failProv := &stubCompactProvider{
		model: smallModel,
		err:   errors.New("provider unavailable"),
	}
	a := &agent{
		agentName:         config.AgentCoder,
		provider:          failProv,
		summarizeProvider: failProv,
	}

	bigOutput := strings.Repeat("verbose output that exceeds the small window\n", 450)
	toolMsg := message.Message{
		ID:   "t1",
		Role: message.Tool,
		Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "tc1", Content: bigOutput},
		},
	}
	hist := []message.Message{
		{ID: "u1", Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Keep going"}}},
		{ID: "a1", Role: message.Assistant, Parts: []message.ContentPart{
			message.ToolCall{ID: "tc1", Name: tools.BashToolName, Input: `{}`, Finished: true},
		}},
		toolMsg,
	}

	got1, did1, failed1 := a.maybeCompactMidTurn(context.Background(), "sess-fail", hist, toolMsg, false)
	if did1 || !failed1 {
		t.Fatalf("first attempt: got did=%v failed=%v, want did=false failed=true", did1, failed1)
	}
	if len(got1) != len(hist) {
		t.Fatalf("failed summary lost messages: got %d, want %d", len(got1), len(hist))
	}
	if failProv.calls != 1 {
		t.Fatalf("expected 1 call on first attempt, got %d", failProv.calls)
	}

	// Second call with alreadyFailed=true must NOT call the provider again.
	got2, did2, failed2 := a.maybeCompactMidTurn(context.Background(), "sess-fail", hist, toolMsg, failed1)
	if did2 || failed2 {
		t.Fatalf("second attempt with alreadyFailed=true should no-op: did=%v failed=%v", did2, failed2)
	}
	if len(got2) != len(hist) || failProv.calls != 1 {
		t.Fatalf("failed summary retried in a loop: calls=%d", failProv.calls)
	}
}
