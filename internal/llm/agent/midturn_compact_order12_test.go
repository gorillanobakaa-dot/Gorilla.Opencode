package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

func TestOrder12a_MaybeCompactMidTurnReturnsUserRoleHistory(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	cfg := config.Get()
	prevAuto := cfg.AutoCompact
	cfg.AutoCompact = true
	defer func() { cfg.AutoCompact = prevAuto }()

	prov := &midTurnFakeProvider{
		model: models.Model{
			ID:            "test-small-win",
			ContextWindow: 1000,
		},
		summaryText: "Compacted summary body.",
	}
	ag := &agent{
		agentName:         config.AgentCoder,
		provider:          prov,
		summarizeProvider: prov,
		tools:             nil,
	}
	bigText := strings.Repeat("word ", 1200)
	hist := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Fix the bug in foo.go"}}},
		{Role: message.Assistant, Parts: []message.ContentPart{message.TextContent{Text: bigText}}},
	}

	newHist, compacted, failed := ag.maybeCompactMidTurn(context.Background(), "s1", hist, hist[1], false)
	if failed || !compacted {
		t.Fatalf("expected compaction to succeed: compacted=%v failed=%v", compacted, failed)
	}
	if len(newHist) != 1 {
		t.Fatalf("expected 1 message in newHist, got %d", len(newHist))
	}
	if newHist[0].Role != message.User {
		t.Errorf("Order 12a: returned history role = %q, want %q so every provider accepts it", newHist[0].Role, message.User)
	}
}

func TestOrder12bcd_CarryBlockBothRolesMultilineAndRenewedDone(t *testing.T) {
	multilineReq := "Line one of the active request\nLine two with details\nLine three"
	firstMsgs := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Earlier session request"}}},
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: multilineReq}}},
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
	vc1, ok := parseCarriedBlock(block1)
	if !ok {
		t.Fatalf("failed to parse block1:\n%s", block1)
	}
	if vc1.Request != multilineReq {
		t.Errorf("Order 12c: Request = %q, want multiline %q", vc1.Request, multilineReq)
	}
	if !strings.Contains(vc1.Done, "changed a.go") || !strings.Contains(vc1.Done, "ran `go test ./...` (ok)") {
		t.Errorf("Order 12d: Done = %q, want file changed and command result", vc1.Done)
	}

	// Simulate reloading the first summary as a User message (sliceFromSummary / 12a)
	// followed by a second tool step that fails.
	secondMsgs := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "Summary 1 body" + block1}}},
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
				message.ToolResult{ToolCallID: "t4", Content: "compile error", IsError: true},
			},
		},
	}

	block2 := BuildVerbatimCarryBlock(secondMsgs, "/repo", "main")
	vc2, ok := parseCarriedBlock(block2)
	if !ok {
		t.Fatalf("failed to parse block2:\n%s", block2)
	}
	if vc2.Request != multilineReq {
		t.Errorf("Order 12b: second summary lost Request or took summary as Request:\ngot:  %q\nwant: %q", vc2.Request, multilineReq)
	}
	if !strings.Contains(vc2.Done, "changed b.go") || !strings.Contains(vc2.Done, "ran `go build ./...` (failed)") {
		t.Errorf("Order 12d: second summary did not renew Done:\n%q", vc2.Done)
	}
	if len(vc2.ChangedFiles) != 2 {
		t.Errorf("expected both a.go and b.go in ChangedFiles, got %v", vc2.ChangedFiles)
	}
}

type midTurnFakeProvider struct {
	model       models.Model
	summaryText string
}

func (p *midTurnFakeProvider) SendMessages(ctx context.Context, messages []message.Message, tools []tools.BaseTool) (*provider.ProviderResponse, error) {
	return &provider.ProviderResponse{Content: p.summaryText}, nil
}
func (p *midTurnFakeProvider) StreamResponse(ctx context.Context, messages []message.Message, tools []tools.BaseTool) <-chan provider.ProviderEvent {
	ch := make(chan provider.ProviderEvent)
	close(ch)
	return ch
}
func (p *midTurnFakeProvider) Model() models.Model  { return p.model }
func (p *midTurnFakeProvider) SystemPrompt() string { return "" }
