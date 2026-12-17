package agent

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// TestOrder16d_ParseCarriedBlockPreservesRequestLinesStartingWithFieldNames
// verifies that a multiline owner request whose continuation lines start with
// "Plan: ", "Done: ", or "Next: " is not prematurely truncated by
// parseCarriedBlock.
func TestOrder16d_ParseCarriedBlockPreservesRequestLinesStartingWithFieldNames(t *testing.T) {
	req := "Fix the parser:\nPlan: do step 1 then step 2\nDone: nothing yet\nNext: write tests"
	msgs := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: req}}},
	}
	block := BuildVerbatimCarryBlock(msgs, "/repo", "main")
	vc, ok := parseCarriedBlock(block)
	if !ok {
		t.Fatalf("parseCarriedBlock returned !ok for:\n%s", block)
	}
	if vc.Request != req {
		t.Errorf("Order 16d: Request truncated by field-like continuation lines:\ngot:  %q\nwant: %q", vc.Request, req)
	}
}

// TestOrder16e_SecondSummaryKeepsEarlierDoneItems verifies that a second
// summary preserves Done items from the first summary (up to a sensible cap)
// and appends the newly completed items.
func TestOrder16e_SecondSummaryKeepsEarlierDoneItems(t *testing.T) {
	firstMsgs := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Ship feature X"}}},
		{
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ToolCall{ID: "t1", Name: tools.EditToolName, Input: `{"file_path":"a.go"}`, Finished: true},
				message.ToolCall{ID: "t2", Name: tools.BashToolName, Input: `{"command":"go test ./..."}`, Finished: true},
			},
		},
		{
			Role: message.Tool,
			Parts: []message.ContentPart{
				message.ToolResult{ToolCallID: "t1", Content: "ok"},
				message.ToolResult{ToolCallID: "t2", Content: "PASS"},
			},
		},
	}
	block1 := BuildVerbatimCarryBlock(firstMsgs, "/repo", "main")

	secondMsgs := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Summary 1" + block1}}},
		{
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ToolCall{ID: "t3", Name: tools.EditToolName, Input: `{"file_path":"b.go"}`, Finished: true},
				message.ToolCall{ID: "t4", Name: tools.BashToolName, Input: `{"command":"go build ./..."}`, Finished: true},
			},
		},
		{
			Role: message.Tool,
			Parts: []message.ContentPart{
				message.ToolResult{ToolCallID: "t3", Content: "ok"},
				message.ToolResult{ToolCallID: "t4", Content: "err", IsError: true},
			},
		},
	}
	block2 := BuildVerbatimCarryBlock(secondMsgs, "/repo", "main")
	vc2, ok := parseCarriedBlock(block2)
	if !ok {
		t.Fatalf("parseCarriedBlock(block2) failed:\n%s", block2)
	}
	for _, want := range []string{
		"changed a.go",
		"ran `go test ./...` (ok)",
		"changed b.go",
		"ran `go build ./...` (failed)",
	} {
		if !strings.Contains(vc2.Done, want) {
			t.Errorf("Order 16e: second summary Done missing %q:\ngot: %q", want, vc2.Done)
		}
	}

	// Length cap check: repeated summaries must not grow Done unboundedly.
	block := block2
	for i := 0; i < 15; i++ {
		nextMsgs := []message.Message{
			{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Summary" + block}}},
			{
				Role: message.Assistant,
				Parts: []message.ContentPart{
					message.ToolCall{ID: fmt.Sprintf("e%d", i), Name: tools.EditToolName, Input: fmt.Sprintf(`{"file_path":"f%d.go"}`, i), Finished: true},
				},
			},
			{
				Role: message.Tool,
				Parts: []message.ContentPart{
					message.ToolResult{ToolCallID: fmt.Sprintf("e%d", i), Content: "ok"},
				},
			},
		}
		block = BuildVerbatimCarryBlock(nextMsgs, "/repo", "main")
	}
	vcN, ok := parseCarriedBlock(block)
	if !ok {
		t.Fatalf("parseCarriedBlock(blockN) failed")
	}
	parts := strings.Split(vcN.Done, "; ")
	if len(parts) > 10 {
		t.Errorf("Order 16e: Done grew unboundedly to %d items: %q", len(parts), vcN.Done)
	}
	if !strings.Contains(vcN.Done, "changed f14.go") {
		t.Errorf("Order 16e: Done should retain newest item changed f14.go, got: %q", vcN.Done)
	}
}

type smallWindowProvider struct {
	*scriptedProvider
	win int64
}

func (s *smallWindowProvider) Model() models.Model {
	return models.Model{
		ID:            "small-window-test",
		ContextWindow: s.win,
	}
}

type countingSummaryProvider struct {
	mu    sync.Mutex
	calls int
	win   int64
}

func (c *countingSummaryProvider) SendMessages(ctx context.Context, messages []message.Message, tools []tools.BaseTool) (*provider.ProviderResponse, error) {
	c.mu.Lock()
	c.calls++
	n := c.calls
	c.mu.Unlock()
	return &provider.ProviderResponse{
		Content:      fmt.Sprintf("Mid-turn summary #%d.", n),
		FinishReason: message.FinishReasonEndTurn,
	}, nil
}

func (c *countingSummaryProvider) StreamResponse(ctx context.Context, messages []message.Message, tools []tools.BaseTool) <-chan provider.ProviderEvent {
	ch := make(chan provider.ProviderEvent, 1)
	resp, err := c.SendMessages(ctx, messages, tools)
	if err != nil {
		ch <- provider.ProviderEvent{Type: provider.EventError, Error: err}
	} else {
		ch <- provider.ProviderEvent{Type: provider.EventComplete, Response: resp}
	}
	close(ch)
	return ch
}

func (c *countingSummaryProvider) Model() models.Model {
	return models.Model{ID: "summary-test", ContextWindow: c.win}
}

func (c *countingSummaryProvider) SystemPrompt() string { return "" }

// TestOrder16c_Order12eAgentLoopTwoSummariesAndNextRequest exercises the real
// agent.Run loop through two mid-turn summaries in one turn, followed by a
// second request in the same session.
func TestOrder16c_Order12eAgentLoopTwoSummariesAndNextRequest(t *testing.T) {
	bigOutput := strings.Repeat("output-line-data ", 600) // ~10k chars -> well over 85% of 1000-token window
	editTool := &scriptedTool{
		name: tools.EditToolName,
		do: func() (tools.ToolResponse, error) {
			return tools.NewTextResponse(bigOutput), nil
		},
	}
	bashTool := &scriptedTool{
		name: tools.BashToolName,
		do: func() (tools.ToolResponse, error) {
			return tools.NewTextResponse(bigOutput), nil
		},
	}

	base := &scriptedProvider{script: []reply{
		// Turn 1, step 1: edit a.go -> big tool result -> mid-turn summary #1
		{calls: []message.ToolCall{{ID: "c1", Name: tools.EditToolName, Input: `{"file_path":"a.go"}`, Type: "function", Finished: true}}},
		// Turn 1, step 2 (after summary #1): bash -> big tool result -> mid-turn summary #2
		{calls: []message.ToolCall{{ID: "c2", Name: tools.BashToolName, Input: `{"command":"echo step-two-ok"}`, Type: "function", Finished: true}}},
		// Turn 1, step 3 (after summary #2): finish turn 1
		{text: "Turn 1 finished after two summaries."},
		// Turn 2: subsequent request in the same session
		{text: "Turn 2 finished cleanly."},
	}}
	prov := &smallWindowProvider{scriptedProvider: base, win: 1000}
	sumProv := &countingSummaryProvider{win: 1000}

	a, _ := newLoopAgent(t, config.AgentCoder, prov, editTool, bashTool)
	a.summarizeProvider = sumProv

	cfg := config.Get()
	prevAuto := cfg.AutoCompact
	cfg.AutoCompact = true
	defer func() { cfg.AutoCompact = prevAuto }()

	sid := "order12e-loop-session"
	req1 := "Implement Order 12e\nPlan: edit a.go and test it"
	ev1 := runTurn(t, a, sid, req1)
	if ev1.Error != nil {
		t.Fatalf("Turn 1 failed: %v", ev1.Error)
	}
	if !strings.Contains(ev1.Message.Content().String(), "Turn 1 finished") {
		t.Errorf("Turn 1 answer = %q, want Turn 1 finished", ev1.Message.Content().String())
	}

	sumProv.mu.Lock()
	summaryCount := sumProv.calls
	sumProv.mu.Unlock()
	if summaryCount < 2 {
		t.Fatalf("Order 12e: expected at least 2 mid-turn summaries, got %d (asked=%d edit=%d bash=%d histLens=%v)",
			summaryCount, base.asked, editTool.count(), bashTool.count(), func() []int {
				var ls []int
				for _, h := range base.history {
					ls = append(ls, len(h))
				}
				return ls
			}())
	}

	// After summary #2 (model call index 2), the history must start with a User
	// summary carrying req1 verbatim AND both earlier + newer Done items.
	if len(base.history) < 3 {
		t.Fatalf("expected at least 3 model calls in Turn 1, got %d", len(base.history))
	}
	callAfterSum2 := base.history[2]
	if len(callAfterSum2) == 0 || callAfterSum2[0].Role != message.User {
		t.Fatalf("history after summary #2 must start with User role, got %+v", callAfterSum2)
	}
	sum2Text := callAfterSum2[0].Content().String()
	vc, ok := parseCarriedBlock(sum2Text)
	if !ok {
		t.Fatalf("summary #2 missing carried block:\n%s", sum2Text)
	}
	if vc.Request != req1 {
		t.Errorf("Order 12e: summary #2 lost multiline Request:\ngot:  %q\nwant: %q", vc.Request, req1)
	}
	if !strings.Contains(vc.Done, "changed a.go") || !strings.Contains(vc.Done, "ran `echo step-two-ok` (ok)") {
		t.Errorf("Order 12e: summary #2 Done should keep earlier + new items, got: %q", vc.Done)
	}

	// Turn 2: one more request in the same session.
	ev2 := runTurn(t, a, sid, "Now update the changelog")
	if ev2.Error != nil {
		t.Fatalf("Turn 2 failed: %v", ev2.Error)
	}
	if !strings.Contains(ev2.Message.Content().String(), "Turn 2 finished") {
		t.Errorf("Turn 2 answer = %q, want Turn 2 finished", ev2.Message.Content().String())
	}
	if !lastRequestHas(base, 3, "Now update the changelog") {
		t.Errorf("Turn 2 model call did not receive the new user request")
	}
}
