package agent

import (
	"context"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

type nameOnlyTool struct{ name string }

func (n nameOnlyTool) Info() tools.ToolInfo { return tools.ToolInfo{Name: n.name} }
func (n nameOnlyTool) Run(context.Context, tools.ToolCall) (tools.ToolResponse, error) {
	return tools.ToolResponse{}, nil
}

func withRename(t *testing.T, on bool) {
	old := shellRenameActive
	shellRenameActive = on
	t.Cleanup(func() { shellRenameActive = old })
}

func TestShellIsAdvertisedAsPowerShellButStaysBashInside(t *testing.T) {
	withRename(t, true)
	list := []tools.BaseTool{nameOnlyTool{"view"}, nameOnlyTool{tools.BashToolName}}
	wire := withAdvertisedShell(list)
	if wire[0].Info().Name != "view" || wire[1].Info().Name != "powershell" {
		t.Fatalf("wire names: %s %s", wire[0].Info().Name, wire[1].Info().Name)
	}
	if list[1].Info().Name != "bash" {
		t.Fatal("the internal tool must keep the name bash")
	}
	for _, tl := range wire {
		if tl.Info().Name == "bash" {
			t.Fatal("the tool list sent to the model must have no bash")
		}
	}
}

func TestShellNamesRoundTrip(t *testing.T) {
	withRename(t, true)
	if storedShellName("powershell") != "bash" || storedShellName("bash") != "bash" || storedShellName("powershell2") != "powershell2" {
		t.Fatal("only the exact name powershell maps to bash")
	}
	calls := storedToolCalls([]message.ToolCall{{ID: "1", Name: "powershell"}, {ID: "2", Name: "view"}})
	if calls[0].Name != "bash" || calls[1].Name != "view" {
		t.Fatalf("got %+v", calls)
	}
	hist := []message.Message{{Role: message.Assistant, Parts: []message.ContentPart{
		message.ToolCall{ID: "1", Name: "bash"},
		message.ToolResult{ToolCallID: "1", Name: "bash"},
	}}}
	wire := withWireShellNames(hist)
	if wire[0].Parts[0].(message.ToolCall).Name != "powershell" || wire[0].Parts[1].(message.ToolResult).Name != "powershell" {
		t.Fatal("history sent to the model must say powershell")
	}
	if hist[0].Parts[0].(message.ToolCall).Name != "bash" {
		t.Fatal("the stored history must not change")
	}
}

func TestShellRenameOffLeavesEverythingAlone(t *testing.T) {
	withRename(t, false)
	list := []tools.BaseTool{nameOnlyTool{tools.BashToolName}}
	if withAdvertisedShell(list)[0].Info().Name != "bash" || storedShellName("powershell") != "powershell" {
		t.Fatal("non-Windows must keep bash")
	}
}

func TestPowerShellNameDoesNotResolveWhenRenameOff(t *testing.T) {
	withRename(t, false)
	idx, _, _ := findTool([]toolNamer{toolInfoNamer{nameOnlyTool{"bash"}}}, "powershell")
	if idx >= 0 {
		t.Fatal("findTool must stay exact")
	}
}
