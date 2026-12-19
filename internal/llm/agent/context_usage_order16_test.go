package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

func TestOrder16_Part3_SumsAddUpToWindowAndBeforeFirstMessage(t *testing.T) {
	isolateConfigDir(t)
	rep := BuildContextUsage(ContextUsageInput{
		Model: models.Model{
			ID:               "test-100k",
			Name:             "Test 100K",
			ContextWindow:    100_000,
			DefaultMaxTokens: 8000,
			CostPer1MIn:      0,
			CostPer1MOut:     0,
		},
		Session:         session.Session{ID: "s-empty"},
		SystemPrompt:    strings.Repeat("system instruction ", 100),
		EnvAndToolTable: strings.Repeat("env line ", 50),
		RulesFiles: []ContextFilePart{
			{Path: "/repo/RULES.md", Content: strings.Repeat("rule ", 40)},
		},
		Now: time.Now(),
	})

	if !rep.WindowKnown || rep.Window != 100_000 {
		t.Fatalf("Window = (%d, known=%v), want (100000, true)", rep.Window, rep.WindowKnown)
	}
	sum := 0
	for _, c := range rep.Categories {
		sum += c.Tokens
	}
	if sum != rep.Window {
		t.Errorf("3.6: sum of categories (%d) != Window (%d)", sum, rep.Window)
	}
	if rep.LastSummary != nil {
		t.Errorf("expected nil LastSummary before any summary")
	}
	plain := FormatContextUsagePlain(rep, 100)
	if !strings.Contains(plain, "Last summary: not yet") {
		t.Errorf("expected 'Last summary: not yet' in plain output:\n%s", plain)
	}
	if !strings.Contains(plain, "no provider usage reported yet") {
		t.Errorf("expected 'no provider usage reported yet' before first message:\n%s", plain)
	}
}

func TestOrder16_Part3_AfterSummaryRepeatedReadMcpAndRedaction(t *testing.T) {
	isolateConfigDir(t)
	restoreLoadoutComponents(t)
	prevLoaded := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() { mcpLoaded = prevLoaded })

	withFakeMcpTools(t, []*mcpTool{
		fakeMcpTool("fieldkit", "size_find", strings.Repeat("Find files. ", 40)),
	})
	config.RegisterLoadoutComponents(McpLoadoutComponents())
	setLoadoutBoolForTest(t, config.ToolSearchComponentID, false)
	setLoadoutBoolForTest(t, "mcp.fieldkit", true)

	allTools := CoderAgentTools(nil, nil, nil, nil, nil)
	now := time.Now()
	sumAt := now.Add(-7 * time.Minute)
	secret := "sk-ant-api03-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" // privacy-scan: allow

	msgs := []message.Message{
		{
			ID:   "old-u1",
			Role: message.User,
			Parts: []message.ContentPart{
				message.TextContent{Text: strings.Repeat("ANCIENT-PRE-SUMMARY ", 500)},
			},
		},
		{
			ID:   "sum-1",
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.TextContent{Text: "Summary body" + carryBlockStart + "\nRequest: fix bug\n" + carryBlockEnd},
			},
		},
		{
			ID:   "u2",
			Role: message.User,
			Parts: []message.ContentPart{
				message.TextContent{Text: "read layout.go twice and check env"},
			},
		},
		{
			ID:   "a2",
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ReasoningContent{Thinking: strings.Repeat("OLD-REASONING-MUST-NOT-COUNT ", 400)},
				message.TextContent{Text: "Reading layout.go now."},
				message.ToolCall{ID: "tc1", Name: tools.ViewToolName, Input: `{"file_path":"layout.go"}`, Finished: true},
				message.ToolCall{ID: "tc2", Name: tools.ViewToolName, Input: `{"file_path":"layout.go"}`, Finished: true},
				message.ToolCall{ID: "tc3", Name: tools.BashToolName, Input: `{"command":"echo ` + secret + `"}`, Finished: true},
			},
		},
		{
			ID:   "t2",
			Role: message.Tool,
			Parts: []message.ContentPart{
				message.ToolResult{ToolCallID: "tc1", Content: strings.Repeat("line of layout.go\n", 100)},
				message.ToolResult{ToolCallID: "tc2", Content: strings.Repeat("line of layout.go\n", 100)},
				message.ToolResult{ToolCallID: "tc3", Content: "ok"},
			},
		},
	}

	rep := BuildContextUsage(ContextUsageInput{
		Model: models.Model{
			ID:            "chatgpt-sub",
			Name:          "ChatGPT Subscription",
			ContextWindow: 128_000,
			CostPer1MIn:   0,
			CostPer1MOut:  0,
		},
		Session:  session.Session{ID: "s-sum", SummaryMessageID: "sum-1"},
		Messages: msgs,
		AllTools: allTools,
		LastUsage: provider.TokenUsage{
			InputTokens:     12000,
			CacheReadTokens: 3000,
			ReasoningTokens: 500,
			CacheReported:   true,
		},
		SessionRequests: 3,
		LastSummary:     &SummaryRecord{At: sumAt, FromTokens: 45000, ToTokens: 4200},
		Now:             now,
	})

	if len(rep.RepeatedReads) != 1 || rep.RepeatedReads[0].Path != "layout.go" || rep.RepeatedReads[0].Count != 2 {
		t.Errorf("3.5: expected repeated read of layout.go (count=2), got %+v", rep.RepeatedReads)
	}
	hasMcpAdvice := false
	for _, adv := range rep.Advice {
		if strings.Contains(adv, "MCP: fieldkit") && strings.Contains(adv, "Loadout") {
			hasMcpAdvice = true
		}
	}
	if !hasMcpAdvice {
		t.Errorf("3.5: expected unused MCP advice for fieldkit, got %+v", rep.Advice)
	}
	plain := FormatContextUsagePlain(rep, 120)
	if !strings.Contains(plain, "covered by your plan") {
		t.Errorf("3.5: subscription session should say it is covered by the plan, got:\n%s", plain)
	}
	if !strings.Contains(plain, "Summarized 7 minutes ago, from 45000 to 4200 tokens") {
		t.Errorf("3.2: missing summary timing line:\n%s", plain)
	}
	if strings.Contains(plain, secret) {
		t.Errorf("3.7: secret leaked in /context Usage output!")
	}
	if strings.Contains(plain, "ANCIENT-PRE-SUMMARY") {
		t.Errorf("3.6: pre-summary message leaked into post-summary breakdown")
	}

	config.ToggleLoadout("mcp.fieldkit")
	toolsOff := CoderAgentTools(nil, nil, nil, nil, nil)
	repOff := BuildContextUsage(ContextUsageInput{
		Model:    models.Model{ID: "m", ContextWindow: 128_000},
		Session:  session.Session{ID: "s-sum"},
		AllTools: toolsOff,
	})
	for _, c := range repOff.Categories {
		if c.ID == "mcp_tools" {
			t.Errorf("3.9: mcp_tools category still present after turning mcp.fieldkit OFF")
		}
	}
}

func TestOrder16_Part3_UnknownWindowAndNoUsageProvider(t *testing.T) {
	rep := BuildContextUsage(ContextUsageInput{
		Model:        models.Model{ID: "custom-local", Name: "Custom Local", ContextWindow: 0},
		SystemPrompt: "hello prompt",
	})
	if rep.WindowKnown {
		t.Errorf("expected WindowKnown=false when ContextWindow=0")
	}
	for _, c := range rep.Categories {
		if c.ID == "free_space" {
			t.Errorf("should not invent free_space when window size is unknown")
		}
	}
	plain := FormatContextUsagePlain(rep, 80)
	if !strings.Contains(plain, "window size unknown") {
		t.Errorf("expected 'window size unknown' in output:\n%s", plain)
	}
}
