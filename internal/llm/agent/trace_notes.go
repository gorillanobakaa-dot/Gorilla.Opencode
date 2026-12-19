package agent

import (
	"encoding/json"
	"github.com/opencode-ai/opencode/internal/streamjson"
	"regexp"
	"strconv"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/trace"
)

// P146: what the run did, noted for the session export. Every function here
// only writes a note; none can change or fail a turn.

var exitCodeRe = regexp.MustCompile(`^exit (-?\d+)$`)

// noteTool records one tool call: clock, timeout, exit code and the status the
// screen shows (the same label as tools.ResultStatus).
func noteTool(sessionID string, call message.ToolCall, start, end time.Time, res tools.ToolResponse, runErr error) {
	status := tools.ResultStatus(call.Name, res.Content, res.IsError || runErr != nil)
	d := map[string]any{
		"name":          call.Name,
		"call_id":       call.ID,
		"start_ms":      start.UnixMilli(),
		"end_ms":        end.UnixMilli(),
		"duration_ms":   end.Sub(start).Milliseconds(),
		"status_shown":  status,
		"is_error":      res.IsError || runErr != nil,
		"timeout_ms":    toolTimeoutMS(call.Name, call.Input),
		"exit_code":     nil,
		"exit_code_why": "this tool has no exit code",
	}
	if m := exitCodeRe.FindStringSubmatch(status); m != nil {
		n, _ := strconv.Atoi(m[1]) // safe: the regexp matched digits only
		d["exit_code"] = n
		d["exit_code_why"] = ""
	} else if call.Name == tools.BashToolName {
		if status == "ok" {
			d["exit_code"] = 0
			d["exit_code_why"] = ""
		} else {
			d["exit_code_why"] = "the tool reported " + status + " without an exit code"
		}
	}
	if runErr != nil {
		d["error"] = runErr.Error()
	}
	if streamjson.Active() {
		streamjson.Emit("tool_end", map[string]any{"tool": call.Name, "id": call.ID, "exit_code": d["exit_code"],
			"is_error": d["is_error"], "duration_ms": d["duration_ms"]})
	}
	trace.Add(sessionID, trace.KindTool, d)
}

// toolTimeoutMS is the timeout a call ran under: what the model asked for, else
// the default. 0 for a tool with no timeout.
func toolTimeoutMS(name, input string) int {
	if name != tools.BashToolName && name != tools.PowerShellToolName {
		return 0
	}
	var p struct {
		Timeout tools.FlexInt `json:"timeout"`
	}
	_ = json.Unmarshal([]byte(input), &p) // safe: bad input means the default timeout is shown
	t := int(p.Timeout)
	switch {
	case t <= 0:
		return tools.DefaultTimeout
	case t > tools.MaxTimeout:
		return tools.MaxTimeout
	}
	return t
}

// noteHook records one hook run.
func noteHook(sessionID, event, tool string, h config.Hook, o hookOutcome, start time.Time) {
	d := map[string]any{
		"event":       event,
		"name":        h.Command,
		"exit_code":   o.exitCode,
		"timed_out":   o.timedOut,
		"start_ms":    start.UnixMilli(),
		"duration_ms": time.Since(start).Milliseconds(),
	}
	if tool != "" {
		d["tool"] = tool
	}
	if o.startErr != nil {
		d["start_error"] = o.startErr.Error()
	}
	if o.exitCode != 0 || o.timedOut || o.startErr != nil {
		d["stderr_head"] = firstChars(o.output, 400)
	}
	trace.Add(sessionID, trace.KindHook, d)
}

func firstChars(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}

// noteRequest records what one call to the model carries.
func noteRequest(sessionID string, model models.Model, sent, estTokens, toolCount int, firstID, sessionSummaryID string, hist []message.Message) {
	d := map[string]any{
		"model":               string(model.ID),
		"messages_kept":       sent,
		"context_tokens_sent": estTokens,
		"tools_offered":       toolCount,
		"first_kept_id":       firstID,
	}
	if sessionSummaryID != "" {
		d["summary_id"] = sessionSummaryID
	}
	// Whether the person's first message of the run is still in what is sent:
	// "the brief was dropped from context" is proven or disproven by this.
	for _, m := range hist {
		if m.Role == message.User {
			d["first_user_message_id"] = m.ID
			d["first_user_message_kept"] = true
			break
		}
	}
	trace.Add(sessionID, trace.KindRequest, d)
}

// noteUsage records tokens and cost of the call that just ended.
func noteUsage(sessionID string, model models.Model, u provider.TokenUsage, costUSD float64, priced bool) {
	trace.Add(sessionID, trace.KindUsage, map[string]any{
		"model":         string(model.ID),
		"input_tokens":  u.InputTokens + u.CacheCreationTokens + u.CacheReadTokens,
		"cached_tokens": u.CacheReadTokens,
		"output_tokens": u.OutputTokens,
		"cost_usd":      costUSD,
		"priced":        priced,
	})
}

// notePrune records old tool outputs left out of what is sent: which messages,
// which calls, how many characters each held.
func notePrune(sessionID, reason string, before, after []message.Message) {
	var items []map[string]any
	for i := range before {
		if i >= len(after) || before[i].Role != message.Tool {
			continue
		}
		b, a := before[i].ToolResults(), after[i].ToolResults()
		for j := range b {
			if j < len(a) && a[j].Content != b[j].Content {
				items = append(items, map[string]any{
					"message_id": before[i].ID, "tool_call_id": b[j].ToolCallID,
					"chars_removed": len(b[j].Content),
				})
			}
		}
	}
	if len(items) == 0 {
		return
	}
	trace.Add(sessionID, trace.KindPrune, map[string]any{"reason": reason, "count": len(items), "items": items})
}
