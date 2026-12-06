package agent

// GORILLA OVERRIDE (2026-12-06): when a refusal carries the right command, run it.
//
// # THE FAILURE
//
// Fieldkit's tool router refuses a command and prints the one to use instead:
// "Copy this:" and a line. In session 646b6edb a local 24B model was given a
// correct line and never copied it; it argued with it, for pages, and was then
// ordered three times by the person to use it. A small model must not have to
// translate a refusal when the program already holds the answer.
//
// # WHAT IS RUN
//
// Only a routing correction, and only when every one of these holds:
//
//   - the refusal is the tool router's ("TOOL ROUTER:"). A hard line is never
//     turned into an action: "use fieldkit ship push" stays the model's and the
//     person's decision.
//   - the command is one plain command: no chain, pipe, redirect or substitution.
//   - it only looks (the shell's own read-only rule, or a Fieldkit search), or it
//     is the refused command itself behind `fieldkit guard --`.
//   - the permission rules would let the model run that exact command now
//     without asking (bashTool.RunsWithoutAsking). No question is ever raised by
//     a command the model did not send.
//   - the gate that refused the first command passes this one.
//
// Anything else is the refusal, as before. The result says first what was not
// run and what was, so neither the model nor the record mistakes one for the other.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
)

// CorrectedPrefix opens the result of a call whose correction ran in its place.
const CorrectedPrefix = "Your command was NOT run. The corrected command was run instead: "

// shellRunner is the bash tool as this file needs it.
type shellRunner interface {
	tools.BaseTool
	RunsWithoutAsking(sessionID, command string) bool
}

// fieldkitLooks are the Fieldkit commands that only read and print.
var fieldkitLooks = map[string]bool{
	"size find": true, "size hash": true, "trim show": true, "tools find": true, "skills find": true,
}

// correctionIn returns the one command a tool-router refusal says to copy, or "".
func correctionIn(refusal string) string {
	const mark = "Copy this:\n"
	if !strings.Contains(refusal, "TOOL ROUTER:") || strings.Count(refusal, mark) != 1 {
		return ""
	}
	line, _, _ := strings.Cut(refusal[strings.Index(refusal, mark)+len(mark):], "\n")
	// hardlinesRefusal puts its own sentence after the reason, on the same line.
	line, _, _ = strings.Cut(line, " The bash tool was NOT run.")
	line = strings.TrimSpace(line)
	if strings.ContainsAny(line, ";&|<>`$\r") {
		return ""
	}
	return line
}

// correctionIsSafe reports whether the correction only looks, or is the refused
// command behind the guard.
func correctionIsSafe(refused, correction string) bool {
	if tools.CommandIsReadOnly(correction) {
		return true
	}
	words := strings.Fields(correction)
	at := -1
	switch {
	case len(words) > 1 && words[0] == "fieldkit":
		at = 1
	case len(words) > 3 && strings.HasPrefix(words[0], "python") && words[1] == "-m" && words[2] == "fieldkit":
		at = 3
	}
	if at < 0 || at+1 >= len(words) {
		return false
	}
	if words[at] == "guard" && words[at+1] == "--" {
		_, inner, _ := strings.Cut(correction, " -- ")
		inner = strings.TrimSpace(inner)
		return inner != "" && inner == strings.TrimSpace(refused)
	}
	return fieldkitLooks[words[at]+" "+words[at+1]]
}

// runCorrection runs the command a refusal gave, when it may. ok is false when
// the refusal stands.
func (a *agent) runCorrection(ctx context.Context, sessionID string, tool tools.BaseTool, call tools.ToolCall, refusal string) (tools.ToolResponse, bool) {
	sh, isShell := tool.(shellRunner)
	if !isShell {
		return tools.ToolResponse{}, false
	}
	correction := correctionIn(refusal)
	if correction == "" {
		return tools.ToolResponse{}, false
	}
	var args map[string]any
	if json.Unmarshal([]byte(call.Input), &args) != nil || args == nil {
		return tools.ToolResponse{}, false
	}
	refused, _ := args["command"].(string)
	if !correctionIsSafe(refused, correction) || !sh.RunsWithoutAsking(sessionID, correction) {
		return tools.ToolResponse{}, false
	}
	// The other arguments (workdir, timeout) are the model's and stay.
	args["command"] = correction
	input, err := json.Marshal(args)
	if err != nil {
		return tools.ToolResponse{}, false
	}
	if again := a.runBeforeToolHooks(ctx, sessionID, tool.Info().Name, string(input)); again != "" {
		return tools.ToolResponse{}, false
	}
	logging.Info("ran the corrected command of a refusal", "refused", refused, "ran", correction, "agent", string(a.agentName))
	res, err := sh.Run(ctx, tools.ToolCall{ID: call.ID, Name: call.Name, Input: string(input)})
	if err != nil {
		return tools.ToolResponse{}, false
	}
	a.runAfterToolHooks(ctx, sessionID, tool.Info().Name, string(input), res.Content, res.IsError)
	res.Content = fmt.Sprintf("%s%s\nUse that form next time. Its output:\n\n%s", CorrectedPrefix, correction, res.Content)
	return res, true
}
