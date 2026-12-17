package agent

import (
	"runtime"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// F28: on Windows the shell tool is ADVERTISED to the model as "powershell".
//
// WHY: a small local model saw a tool called "bash", wrote Linux commands and
// ignored the description that said the shell is PowerShell. The name is the
// loudest cue it gets.
//
// WHY ONLY THE WIRE: inside the program the tool stays "bash" (tools.BashToolName).
// Permissions, Fieldkit hook matchers, command families, saved sessions and the
// TUI labels all key on that name, so nothing there changes. The rename happens
// at the provider boundary in both directions, and nowhere else:
//
//	out: the tool list and the tool calls already in the history say "powershell"
//	in:  a tool call named "powershell" is stored and dispatched as "bash"
//
// This is one fixed pair, exact match, Windows only. It is not a fuzzy match
// (see toolname.go): no other name reaches the bash tool.
var shellRenameActive = runtime.GOOS == "windows"

// wireShellName is the name the model sees for a stored tool name.
func wireShellName(stored string) string {
	if shellRenameActive && stored == tools.BashToolName {
		return tools.PowerShellToolName
	}
	return stored
}

// storedShellName is the internal name for a name the model sent.
func storedShellName(wire string) string {
	if shellRenameActive && wire == tools.PowerShellToolName {
		return tools.BashToolName
	}
	return wire
}

// advertisedShell presents the bash tool to the provider as "powershell".
type advertisedShell struct{ tools.BaseTool }

func (a advertisedShell) Info() tools.ToolInfo {
	info := a.BaseTool.Info()
	info.Name = tools.PowerShellToolName
	return info
}

// withAdvertisedShell returns the tool list for the wire with the shell renamed.
func withAdvertisedShell(list []tools.BaseTool) []tools.BaseTool {
	if !shellRenameActive {
		return list
	}
	out := make([]tools.BaseTool, len(list))
	for i, t := range list {
		if t.Info().Name == tools.BashToolName {
			out[i] = advertisedShell{t}
		} else {
			out[i] = t
		}
	}
	return out
}

// withWireShellNames returns a copy of the history whose shell tool calls and
// results use the advertised name, so the model sees one consistent name.
func withWireShellNames(msgs []message.Message) []message.Message {
	if !shellRenameActive {
		return msgs
	}
	out := make([]message.Message, len(msgs))
	copy(out, msgs)
	for i, m := range out {
		var parts []message.ContentPart
		for j, p := range m.Parts {
			switch v := p.(type) {
			case message.ToolCall:
				if v.Name == tools.BashToolName {
					if parts == nil {
						parts = append([]message.ContentPart(nil), m.Parts...)
					}
					v.Name = tools.PowerShellToolName
					parts[j] = v
				}
			case message.ToolResult:
				if v.Name == tools.BashToolName {
					if parts == nil {
						parts = append([]message.ContentPart(nil), m.Parts...)
					}
					v.Name = tools.PowerShellToolName
					parts[j] = v
				}
			}
		}
		if parts != nil {
			out[i].Parts = parts
		}
	}
	return out
}

// storedToolCalls maps the names of tool calls the model sent back to internal names.
func storedToolCalls(calls []message.ToolCall) []message.ToolCall {
	if !shellRenameActive {
		return calls
	}
	out := make([]message.ToolCall, len(calls))
	for i, c := range calls {
		c.Name = storedShellName(c.Name)
		out[i] = c
	}
	return out
}
