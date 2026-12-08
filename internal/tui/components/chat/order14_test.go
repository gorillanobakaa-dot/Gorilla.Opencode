package chat

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/message"
)

func TestOrder14a_PowerShellNonTerminatingErrorMarksStepFailed(t *testing.T) {
	setupCompactTest(t)
	psErr := "Get-ChildItem : Access to the path 'C:\\$Recycle.Bin' is denied.\n" +
		"    + CategoryInfo          : PermissionDenied: (C:\\$Recycle.Bin:String) [Get-ChildItem], UnauthorizedAccessException\n" +
		"    + FullyQualifiedErrorId : DirUnauthorizedAccessError,Microsoft.PowerShell.Commands.GetChildItemCommand"
	tc := message.ToolCall{ID: "c1", Name: "bash", Input: `{"command":"Get-Location; Get-ChildItem -Force C:\\$Recycle.Bin"}`, Finished: true}
	asst := message.Message{
		ID: "a1", Role: message.Assistant,
		Parts: []message.ContentPart{
			tc,
			message.Finish{Reason: message.FinishReasonToolUse},
		},
	}
	res := message.Message{
		ID: "t1", Role: message.Tool,
		Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "c1", Content: psErr, IsError: false},
		},
	}

	out := ansi.Strip(RenderForScrollback(asst, 0, []message.Message{asst, res}, nil, 100))
	if !strings.Contains(out, "failed") {
		t.Errorf("Order 14a: PowerShell non-terminating error was not marked failed:\n%s", out)
	}
	if !strings.Contains(out, "PermissionDenied") && !strings.Contains(out, "Access to the path") {
		t.Errorf("Order 14a: error details missing under failed step:\n%s", out)
	}
}

func TestOrder14e_PeteHolmesLineIncludesGorilla(t *testing.T) {
	setupCompactTest(t)
	tc := message.ToolCall{ID: "c1", Name: "view", Input: `{"file_path":"a.go"}`, Finished: true}
	asst := message.Message{
		ID: "a1", Role: message.Assistant,
		Parts: []message.ContentPart{
			tc,
			message.Finish{Reason: message.FinishReasonToolUse},
		},
	}
	res := message.Message{
		ID: "t1", Role: message.Tool,
		Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "c1", Content: "ok"},
		},
	}

	out := ansi.Strip(RenderForScrollback(asst, 0, []message.Message{asst, res}, nil, 120))
	if !strings.Contains(out, "🦍 Gorilla is analyzing this... with science... Pete Holmes stylez.") {
		t.Errorf("Order 14e: Pete Holmes line missing gorilla emoji:\n%s", out)
	}
}
