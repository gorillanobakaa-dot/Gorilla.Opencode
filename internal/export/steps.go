package export

// P146: the machine-readable twin of the export. One JSON object per line, in
// time order, with the fields Antigravity keeps for the same kind of run
// (step_index, source, type, status, created_at, model, input_tokens,
// cache_read_tokens, output_tokens, tool_calls, exit_code, error, thinking,
// content) plus what a troubleshooter needs on top (cost, the clock of each
// tool, what each call to the model carried and what was left out).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/trace"
)

// SchemaName is written in the header line so a reader knows the shape.
const SchemaName = "gorilla-session-jsonl/1"

// StepCall is one tool call asked for by a model turn, with its clock.
type StepCall struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Input       string `json:"input"`
	StartMS     int64  `json:"start_ms,omitempty"`
	EndMS       int64  `json:"end_ms,omitempty"`
	TimeoutMS   int64  `json:"timeout_ms,omitempty"`
	ExitCode    *int   `json:"exit_code,omitempty"`
	StatusShown string `json:"status_shown,omitempty"`
}

// Step is one line of the .jsonl.
type Step struct {
	StepIndex       int            `json:"step_index"`
	Source          string         `json:"source"`
	Type            string         `json:"type"`
	Status          string         `json:"status,omitempty"`
	CreatedAt       string         `json:"created_at"`
	Model           string         `json:"model,omitempty"`
	InputTokens     int64          `json:"input_tokens"`
	CacheReadTokens int64          `json:"cache_read_tokens"`
	OutputTokens    int64          `json:"output_tokens"`
	CostUSD         *float64       `json:"cost_usd,omitempty"`
	ToolCalls       []StepCall     `json:"tool_calls,omitempty"`
	ExitCode        *int           `json:"exit_code,omitempty"`
	Error           string         `json:"error,omitempty"`
	Thinking        string         `json:"thinking,omitempty"`
	Content         string         `json:"content,omitempty"`
	Session         string         `json:"session,omitempty"`
	Data            map[string]any `json:"data,omitempty"`

	at  int64 // sort key, milliseconds
	ord int
}

// toolClock is what the run noted about one tool call.
type toolClock struct {
	start, end int64
	timeoutMS  int64
	exit       *int
	status     string
	errText    string
}

func clocks(x Extras, sessID string) map[string]toolClock {
	out := map[string]toolClock{}
	for _, e := range x.Events {
		if e.Kind != trace.KindTool || (e.Session != sessID && e.Session != "") {
			continue
		}
		c := toolClock{start: num(e.Data, "start_ms"), end: num(e.Data, "end_ms"),
			timeoutMS: num(e.Data, "timeout_ms"), status: str(e.Data, "status_shown"), errText: str(e.Data, "error")}
		if e.Data["exit_code"] != nil {
			n := int(num(e.Data, "exit_code"))
			c.exit = &n
		}
		out[str(e.Data, "call_id")] = c
	}
	return out
}

// annotation is what the markdown adds to a model turn.
type annotation struct {
	in, cached, out int64
	cost            *float64
	request         map[string]any
}

// hookNote is one hook run, for the markdown to place under a tool call.
type hookNote struct {
	at   int64
	data map[string]any
}

// built is the whole record in order, plus what the markdown borrows.
type built struct {
	steps []Step
	turns map[string]annotation // by assistant message id
	hooks []hookNote
	// totals over the turns this export knows the tokens of
	in, cached, out int64
	cost            float64
	costKnown       bool
}

func ms(t time.Time) int64 { return t.UnixMilli() }

func stamp(msec int64) string { return time.UnixMilli(msec).Format(time.RFC3339Nano) }

func intp(n int) *int { return &n }

// buildSteps turns messages and the run's record into ordered steps. label is
// the session id written on each line when it is not the main conversation.
func buildSteps(sessID string, msgs []message.Message, x Extras, label string) built {
	ordered := make([]message.Message, len(msgs))
	copy(ordered, msgs)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].CreatedAt < ordered[j].CreatedAt })

	b := built{turns: map[string]annotation{}}
	clk := clocks(x, sessID)
	names := toolNamesByCallID(ordered)

	// Where each stored message sits, to say what a call to the model left out.
	pos := map[string]int{}
	firstUser := -1
	for i, m := range ordered {
		pos[m.ID] = i
		if firstUser < 0 && m.Role == message.User {
			firstUser = i
		}
	}

	var requests, usages []trace.Event
	var extra []Step
	for _, e := range x.Events {
		if e.Session != sessID && e.Session != "" {
			continue
		}
		if e.Session == "" && label != "" {
			continue // the app's own events belong to the main conversation only
		}
		switch e.Kind {
		case trace.KindRequest:
			requests = append(requests, e)
		case trace.KindUsage:
			usages = append(usages, e)
		case trace.KindPrune:
			extra = append(extra, Step{Source: "SYSTEM", Type: "context_pruned", Status: "done",
				CreatedAt: stamp(ms(e.Time)), at: ms(e.Time), Session: label, Data: e.Data,
				Content: fmt.Sprintf("%d old tool output(s) left out of what is sent (%s). They stay in the transcript.",
					num(e.Data, "count"), str(e.Data, "reason"))})
		case trace.KindApp:
			extra = append(extra, Step{Source: "APP", Type: "app_event", Status: "done",
				CreatedAt: stamp(ms(e.Time)), at: ms(e.Time), Session: label,
				Content: str(e.Data, "name") + ": " + str(e.Data, "detail"), Data: e.Data})
		case trace.KindHook:
			b.hooks = append(b.hooks, hookNote{at: num(e.Data, "start_ms"), data: e.Data})
			st := "ok"
			var ex *int
			n := int(num(e.Data, "exit_code"))
			ex = &n
			errText := ""
			if n != 0 || boolean(e.Data, "timed_out") || str(e.Data, "start_error") != "" {
				st = "failed"
				errText = str(e.Data, "stderr_head")
				if errText == "" {
					errText = str(e.Data, "start_error")
				}
			}
			extra = append(extra, Step{Source: "HOOK", Type: "hook", Status: st,
				CreatedAt: stamp(num(e.Data, "start_ms")), at: num(e.Data, "start_ms"), Session: label,
				ExitCode: ex, Error: errText, Content: str(e.Data, "event") + " hook: " + str(e.Data, "name"), Data: e.Data})
		}
	}
	// Warnings and errors of this run (provider refresh failures, retries, ...).
	if label == "" {
		for _, l := range x.Logs {
			lvl := strings.ToLower(l.Level)
			if lvl != "warn" && lvl != "error" {
				continue
			}
			text := l.Message
			for _, a := range l.Attributes {
				if a.Key == "error" || a.Key == "err" || a.Key == "status" || a.Key == "command" || a.Key == "exit" {
					text += " " + a.Key + "=" + a.Value
				}
			}
			ty := "log"
			low := strings.ToLower(text)
			if strings.Contains(low, "refresh") || strings.Contains(low, "provider") {
				ty = "provider_error"
			}
			extra = append(extra, Step{Source: "APP", Type: ty, Status: lvl,
				CreatedAt: stamp(ms(l.Time)), at: ms(l.Time), Error: text})
		}
	}

	// Pair each model turn with the call that made it (in order, in time) and
	// with the usage the server reported for it.
	ri, ui := 0, 0
	for _, m := range ordered {
		if m.Role != message.Assistant {
			continue
		}
		lo, hi := m.CreatedAt*1000-1000, m.CreatedAt*1000+1000
		var req map[string]any
		for ri < len(requests) {
			t := ms(requests[ri].Time)
			if t < lo {
				ri++
				continue
			}
			if t < hi {
				req = requests[ri].Data
				ri++
			}
			break
		}
		ulo, uhi := m.CreatedAt*1000, (m.UpdatedAt+1)*1000
		if m.UpdatedAt < m.CreatedAt {
			uhi = (m.CreatedAt + 1) * 1000
		}
		var ann annotation
		for ui < len(usages) {
			t := ms(usages[ui].Time)
			if t < ulo {
				ui++
				continue
			}
			if t < uhi {
				d := usages[ui].Data
				ann.in, ann.cached, ann.out = num(d, "input_tokens"), num(d, "cached_tokens"), num(d, "output_tokens")
				if boolean(d, "priced") {
					c := flt(d, "cost_usd")
					ann.cost = &c
				}
				ui++
			}
			break
		}
		if ann.in == 0 && ann.out == 0 {
			if sp := m.Speed(); sp != nil { // after a restart the stored speed is all there is
				ann.in, ann.out = sp.PromptTokens, sp.OutputTokens
			}
		}
		if req != nil {
			ann.request = map[string]any{
				"messages_kept":                num(req, "messages_kept"),
				"context_tokens_sent_estimate": num(req, "context_tokens_sent"),
				"tools_offered":                num(req, "tools_offered"),
				"first_kept_id":                str(req, "first_kept_id"),
			}
			if k, ok := pos[str(req, "first_kept_id")]; ok {
				ann.request["messages_not_sent"] = k
				if firstUser >= 0 {
					ann.request["first_user_message_in_context"] = firstUser >= k
				}
			}
		}
		b.turns[m.ID] = ann
		b.in += ann.in
		b.cached += ann.cached
		b.out += ann.out
		if ann.cost != nil {
			b.cost += *ann.cost
			b.costKnown = true
		}
	}

	for i, m := range ordered {
		// Messages are stored in whole seconds, the run's own notes in milliseconds:
		// a message can sort up to a second early beside a note of the same second.
		// The clocks inside tool_calls and the tool_result data are exact.
		at := m.CreatedAt * 1000
		base := Step{CreatedAt: stamp(at), at: at, ord: i, Session: label}
		switch m.Role {
		case message.User:
			s := base
			s.Source, s.Type, s.Status, s.Content = "USER", "user_message", "done", m.Content().String()
			b.steps = append(b.steps, s)
		case message.System:
			s := base
			s.Source, s.Type, s.Status, s.Content = "SYSTEM", "system_message", "done", m.Content().String()
			b.steps = append(b.steps, s)
		case message.Assistant:
			ann := b.turns[m.ID]
			s := base
			s.Source, s.Type, s.Model = "MODEL", "assistant_message", string(m.Model)
			s.Status = "done"
			if fr := m.FinishReason(); fr != "" {
				s.Status = string(fr)
			}
			s.InputTokens, s.CacheReadTokens, s.OutputTokens = ann.in, ann.cached, ann.out
			s.CostUSD = ann.cost
			s.Content = m.Content().String()
			s.Thinking = strings.TrimSpace(m.ReasoningContent().String())
			if isAbnormal(m.FinishReason()) {
				s.Error = strings.TrimSpace(m.FinishPart().Details)
				if s.Error == "" && m.FinishReason() == message.FinishReasonError {
					s.Error = "no error text was recorded"
				}
			}
			d := map[string]any{"message_id": m.ID}
			for k, v := range ann.request {
				d[k] = v
			}
			if sp := m.Speed(); sp != nil {
				d["first_token_ms"], d["stream_ms"] = sp.FirstMS, sp.StreamMS
				if sp.ReasoningTokens > 0 {
					d["thinking_tokens"] = sp.ReasoningTokens
				}
			}
			s.Data = d
			for _, tc := range m.ToolCalls() {
				c := StepCall{ID: tc.ID, Name: tc.Name, Input: tc.Input}
				if k, ok := clk[tc.ID]; ok {
					c.StartMS, c.EndMS, c.TimeoutMS, c.ExitCode, c.StatusShown = k.start, k.end, k.timeoutMS, k.exit, k.status
				}
				s.ToolCalls = append(s.ToolCalls, c)
			}
			b.steps = append(b.steps, s)
		case message.Tool:
			for _, tr := range m.ToolResults() {
				name := resultToolName(tr, names)
				content, _ := tools.MaskSecrets(name, tr.Content)
				metadata, _ := tools.MaskSecrets(name, tr.Metadata)
				status := tools.ResultStatus(name, tr.Content, tr.IsError)
				s := base
				s.Source, s.Type, s.Status, s.Content = "TOOL", "tool_result", status, content
				d := map[string]any{"tool": name, "tool_call_id": tr.ToolCallID, "status_shown": status}
				if k, ok := clk[tr.ToolCallID]; ok {
					d["start_ms"], d["end_ms"], d["duration_ms"], d["timeout_ms"] = k.start, k.end, k.end-k.start, k.timeoutMS
					s.ExitCode = k.exit
					if k.errText != "" {
						s.Error = k.errText
					}
				}
				if md := newMetadata(content, metadata); md != "" {
					if json.Valid([]byte(md)) {
						d["metadata"] = json.RawMessage(md)
					} else {
						d["metadata"] = md
					}
				}
				if tr.IsError && s.Error == "" {
					s.Error = headLine(content)
				}
				s.Data = d
				b.steps = append(b.steps, s)
			}
		}
	}
	b.steps = append(b.steps, extra...)
	sort.SliceStable(b.steps, func(i, j int) bool { return b.steps[i].at < b.steps[j].at })
	return b
}

func headLine(s string) string {
	s = strings.TrimSpace(s)
	first, _, _ := strings.Cut(s, "\n")
	if r := []rune(first); len(r) > 300 {
		first = string(r[:300]) + "…"
	}
	return first
}

// newMetadata is the metadata that is not the result text again. A view result
// was stored twice, once as the text and once inside its metadata (about a
// quarter of a real export); the text is written once and the rest here. "" when
// nothing else is left.
func newMetadata(content, metadata string) string {
	metadata = strings.TrimSpace(metadata)
	if metadata == "" || metadata == "{}" {
		return ""
	}
	probe := strings.TrimSpace(content)
	if len(probe) < 80 {
		return metadata
	}
	probe = probe[:80]
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(metadata), &obj); err != nil {
		if strings.Contains(metadata, probe) {
			return ""
		}
		return metadata
	}
	for k, v := range obj {
		var sv string
		if json.Unmarshal(v, &sv) == nil && strings.Contains(sv, probe) {
			delete(obj, k)
		}
	}
	if len(obj) == 0 {
		return ""
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return ""
	}
	return string(out)
}

// header is the first line.
func (b built) headerLine(sess session.Session, nmsgs int, x Extras, now time.Time) map[string]any {
	h := x.Header
	d := map[string]any{
		"record": "header", "schema": SchemaName,
		"session_id": sess.ID, "title": sess.Title,
		"exported_at": now.Format(time.RFC3339),
		"messages":    nmsgs, "steps": len(b.steps),
		"app_version": h.Version, "os": h.OS, "shell": h.Shell, "shell_version": h.ShellVersion,
		"working_folder": h.WorkDir, "start_model": h.StartModel, "thinking_level": h.Thinking,
		"input_tokens": b.in, "cache_read_tokens": b.cached, "output_tokens": b.out,
		"session_input_tokens": sess.CumulativePromptTokens, "session_output_tokens": sess.CumulativeCompletionTokens,
		"session_cost_usd": sess.Cost, "events_lost": x.Lost,
	}
	if b.costKnown {
		d["cost_usd_of_known_turns"] = b.cost
	}
	return d
}

// RenderJSONL is the twin of Render: one JSON object per line. branches are the
// helper sessions, written after the main conversation's lines, each line
// carrying its session id.
func RenderJSONL(sess session.Session, msgs []message.Message, branches []Branch, x Extras, now time.Time) string {
	main := buildSteps(sess.ID, msgs, x, "")
	all := main.steps
	n := len(msgs)
	for _, br := range branches {
		bb := buildSteps(br.Session.ID, br.Messages, x, br.Session.ID)
		all = append(all, bb.steps...)
		n += len(br.Messages)
		main.in += bb.in
		main.cached += bb.cached
		main.out += bb.out
		main.cost += bb.cost
		main.costKnown = main.costKnown || bb.costKnown
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].at < all[j].at })
	for i := range all {
		all[i].StepIndex = i + 1
	}
	main.steps = all

	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(main.headerLine(sess, n, x, now))
	for _, s := range all {
		_ = enc.Encode(s)
	}
	return out.String()
}
