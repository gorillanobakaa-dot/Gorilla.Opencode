package export

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/trace"
)

const base int64 = 1785228225 // 2026-07-28, stored in seconds

func ev(msAfter int64, kind string, d map[string]any) trace.Event {
	return trace.Event{Time: time.UnixMilli(base*1000 + msAfter), Session: "ses_abc123", Kind: kind, Data: d}
}

// fakeRun is a small session: a brief, a model turn that runs one shell call
// (exit 1, hook failed after it), a view whose result is also in its metadata,
// a /model switch, a clipboard copy, a prune and a compaction.
func fakeRun() (session.Session, []message.Message, Extras) {
	sess := session.Session{ID: "ses_abc123", Title: "Troubleshoot", CumulativePromptTokens: 5000, CumulativeCompletionTokens: 300, Cost: 0.0421}
	longText := strings.Repeat("the brief says to do job one. ", 10)
	msgs := []message.Message{
		{ID: "m1", Role: message.User, CreatedAt: base, Parts: []message.ContentPart{message.TextContent{Text: "Do JOB 1"}}},
		{ID: "m2", Role: message.Assistant, CreatedAt: base + 2, UpdatedAt: base + 4, Model: "helium",
			Parts: []message.ContentPart{
				message.ReasoningContent{Thinking: "I should view the brief, then run git fetch."},
				message.TextContent{Text: "Reading the brief."},
				message.ToolCall{ID: "c1", Name: "view", Input: `{"file_path":"brief.md"}`},
				message.ToolCall{ID: "c2", Name: "bash", Input: `{"command":"git fetch","timeout":60000}`},
				message.Finish{Reason: message.FinishReasonToolUse},
			}},
		{ID: "m3", Role: message.Tool, CreatedAt: base + 5, Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "c1", Name: "view", Content: longText, Metadata: `{"content":"` + longText + `","lines":3}`},
			message.ToolResult{ToolCallID: "c2", Name: "bash", Content: "From github\n\nExit code 1"},
		}},
	}
	x := Extras{
		Header: trace.Header{Version: "0.1.185", OS: "windows/amd64", Shell: "powershell.exe", ShellVersion: "5.1.26100",
			WorkDir: `C:\work`, StartModel: "Gemini Helium (Medium)", Thinking: "medium"},
		Events: []trace.Event{
			{Time: time.UnixMilli(base*1000 - 5000), Kind: trace.KindApp, Data: map[string]any{"name": "start_model", "detail": "Gemini Helium"}},
			{Time: time.UnixMilli(base*1000 + 500), Kind: trace.KindApp, Data: map[string]any{"name": "model_switch", "detail": "coder: helium"}},
			ev(2100, trace.KindRequest, map[string]any{"model": "helium", "messages_kept": 1, "context_tokens_sent": 4200, "tools_offered": 12, "first_kept_id": "m1"}),
			ev(3900, trace.KindUsage, map[string]any{"model": "helium", "input_tokens": 4200, "cached_tokens": 3000, "output_tokens": 150, "cost_usd": 0.0123, "priced": true}),
			ev(5100, trace.KindTool, map[string]any{"name": "view", "call_id": "c1", "start_ms": base*1000 + 5010, "end_ms": base*1000 + 5020, "timeout_ms": 0, "status_shown": "ok", "exit_code": nil}),
			ev(5200, trace.KindTool, map[string]any{"name": "bash", "call_id": "c2", "start_ms": base*1000 + 5030, "end_ms": base*1000 + 5190, "timeout_ms": 60000, "status_shown": "exit 1", "exit_code": 1}),
			ev(5300, trace.KindHook, map[string]any{"event": "after_tool", "name": "notify.cmd", "tool": "bash", "exit_code": 2, "start_ms": base*1000 + 5250, "stderr_head": "boom: no such file"}),
			ev(5600, trace.KindPrune, map[string]any{"reason": "no cache", "count": 2}),
			ev(5700, trace.KindApp, map[string]any{"name": "clipboard", "detail": "copied 10 messages"}),
			ev(5800, trace.KindApp, map[string]any{"name": "compaction", "detail": "/compact"}),
		},
		Logs: []logging.LogMessage{{Time: time.UnixMilli(base*1000 + 1000), Level: "warn", Message: "antigravity model refresh failed", Attributes: []logging.Attr{{Key: "error", Value: "401"}}}},
	}
	return sess, msgs, x
}

func lines(t *testing.T, s string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not JSON: %v\n%s", err, l)
		}
		out = append(out, m)
	}
	return out
}

func find(ls []map[string]any, typ string) []map[string]any {
	var out []map[string]any
	for _, l := range ls {
		if l["type"] == typ {
			out = append(out, l)
		}
	}
	return out
}

// Item 1 + 7 + 9: the twin has the Antigravity fields, tokens, cost, thinking.
func TestJSONLCarriesAntigravityFields(t *testing.T) {
	sess, msgs, x := fakeRun()
	ls := lines(t, RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0)))
	asst := find(ls, "assistant_message")
	if len(asst) != 1 {
		t.Fatalf("want 1 assistant step, got %d", len(asst))
	}
	a := asst[0]
	for _, k := range []string{"step_index", "source", "type", "status", "created_at", "model", "input_tokens", "cache_read_tokens", "output_tokens", "tool_calls", "thinking", "content"} {
		if _, ok := a[k]; !ok {
			t.Errorf("assistant step lacks %q: %v", k, a)
		}
	}
	if a["input_tokens"].(float64) != 4200 || a["cache_read_tokens"].(float64) != 3000 || a["output_tokens"].(float64) != 150 {
		t.Errorf("tokens wrong: %v", a)
	}
	if a["cost_usd"].(float64) != 0.0123 {
		t.Errorf("cost wrong: %v", a["cost_usd"])
	}
	if !strings.Contains(a["thinking"].(string), "git fetch") {
		t.Errorf("thinking text missing")
	}
	h := ls[0]
	if h["record"] != "header" || h["session_cost_usd"].(float64) != 0.0421 || h["input_tokens"].(float64) != 4200 {
		t.Errorf("header totals wrong: %v", h)
	}
}

// Item 2: what each call carried, and whether the first message was still in it.
func TestJSONLSaysWhatTheCallCarried(t *testing.T) {
	sess, msgs, x := fakeRun()
	ls := lines(t, RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0)))
	d := find(ls, "assistant_message")[0]["data"].(map[string]any)
	if d["messages_kept"].(float64) != 1 || d["context_tokens_sent_estimate"].(float64) != 4200 {
		t.Errorf("request facts wrong: %v", d)
	}
	if d["first_user_message_in_context"] != true {
		t.Errorf("the brief was sent; got %v", d["first_user_message_in_context"])
	}
	// now the call starts at the second message: the brief is proven dropped
	x.Events[2].Data["first_kept_id"] = "m2"
	ls = lines(t, RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0)))
	d = find(ls, "assistant_message")[0]["data"].(map[string]any)
	if d["first_user_message_in_context"] != false || d["messages_not_sent"].(float64) != 1 {
		t.Errorf("dropped brief not proven: %v", d)
	}
	pr := find(ls, "context_pruned")
	if len(pr) != 1 || !strings.Contains(pr[0]["content"].(string), "2 old tool output") {
		t.Errorf("prune not recorded: %v", pr)
	}
}

// Item 3: app events in time order.
func TestJSONLAppEventsInTimeOrder(t *testing.T) {
	sess, msgs, x := fakeRun()
	ls := lines(t, RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0)))
	var seen []string
	for _, l := range ls[1:] {
		switch l["type"] {
		case "app_event":
			seen = append(seen, strings.SplitN(l["content"].(string), ":", 2)[0])
		case "provider_error":
			seen = append(seen, "provider_error")
		}
	}
	want := "start_model,model_switch,provider_error,clipboard,compaction"
	if strings.Join(seen, ",") != want {
		t.Errorf("order = %v, want %s", seen, want)
	}
	prev := ""
	for _, l := range ls[1:] {
		c := l["created_at"].(string)
		tm, _ := time.Parse(time.RFC3339Nano, c)
		if prev != "" {
			p, _ := time.Parse(time.RFC3339Nano, prev)
			if tm.Before(p) {
				t.Fatalf("lines are not in time order at step %v", l["step_index"])
			}
		}
		prev = c
	}
}

// Item 4: the hook, its exit code, the stderr head, after its tool call.
func TestHookAfterItsToolCall(t *testing.T) {
	sess, msgs, x := fakeRun()
	ls := lines(t, RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0)))
	hk := find(ls, "hook")
	if len(hk) != 1 || hk[0]["exit_code"].(float64) != 2 || !strings.Contains(hk[0]["error"].(string), "no such file") ||
		!strings.Contains(hk[0]["content"].(string), "notify.cmd") {
		t.Fatalf("hook line wrong: %v", hk)
	}
	idx := func(typ string) float64 { return find(ls, typ)[len(find(ls, typ))-1]["step_index"].(float64) }
	if idx("hook") <= idx("tool_result") {
		t.Errorf("hook must come after the tool result it followed")
	}
	md := RenderWith(sess, msgs, time.Unix(base+60, 0), x)
	i, j := strings.Index(md, "**← bash**"), strings.Index(md, "after_tool hook `notify.cmd` → exit 2")
	if i < 0 || j < i || !strings.Contains(md, "boom: no such file") {
		t.Errorf("markdown must show the hook under the bash result (i=%d j=%d)", i, j)
	}
}

// Item 5: every tool, not only bash, with clock, exit code, timeout, screen status.
func TestEveryToolHasItsClock(t *testing.T) {
	sess, msgs, x := fakeRun()
	ls := lines(t, RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0)))
	calls := find(ls, "assistant_message")[0]["tool_calls"].([]any)
	byName := map[string]map[string]any{}
	for _, c := range calls {
		m := c.(map[string]any)
		byName[m["name"].(string)] = m
	}
	if byName["view"]["start_ms"] == nil || byName["view"]["end_ms"] == nil {
		t.Errorf("view has no clock: %v", byName["view"])
	}
	b := byName["bash"]
	if b["exit_code"].(float64) != 1 || b["timeout_ms"].(float64) != 60000 || b["status_shown"] != "exit 1" || b["end_ms"].(float64)-b["start_ms"].(float64) != 160 {
		t.Errorf("bash clock wrong: %v", b)
	}
	md := RenderWith(sess, msgs, time.Unix(base+60, 0), x)
	if !strings.Contains(md, "timeout 60 s · exit code 1 · the screen showed: exit 1") {
		t.Errorf("markdown lacks the clock line:\n%s", md)
	}
}

// Item 6 + 7 in the markdown: header facts, time line first, totals.
func TestMarkdownHeaderAndTimeLine(t *testing.T) {
	sess, msgs, x := fakeRun()
	md := RenderWith(sess, msgs, time.Unix(base+60, 0), x)
	for _, want := range []string{"**App version:** 0.1.185", "**System:** windows/amd64", "**Shell:** powershell.exe 5.1.26100",
		`**Working folder:** C:\work`, "**Started on model:** Gemini Helium (Medium)", "**Thinking level:** medium",
		"**Tokens (whole run):** 5,000 in / 300 out", "**Cost (whole run):** $0.0421", "tokens 4,200 in (3,000 cached) / 150 out"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q", want)
		}
	}
	p, tl, first := strings.Index(md, "## Last problems"), strings.Index(md, "## Time line"), strings.Index(md, "## [")
	if !(p >= 0 && p < tl && tl < first) {
		t.Errorf("order must be problems box, time line, messages (%d %d %d)", p, tl, first)
	}
	for _, want := range []string{"model_switch", "clipboard", "compaction", "FAILED", "left out of what is sent"} {
		if !strings.Contains(md[tl:first], want) {
			t.Errorf("time line lacks %q", want)
		}
	}
}

// Item 8: the view result text is stored once.
func TestResultTextStoredOnce(t *testing.T) {
	sess, msgs, x := fakeRun()
	md := RenderWith(sess, msgs, time.Unix(base+60, 0), x)
	if n := strings.Count(md, "the brief says to do job one."); n != 10 {
		t.Errorf("the text must appear once (10 sentences), found %d", n)
	}
	if !strings.Contains(md, `"lines":3`) {
		t.Errorf("the rest of the metadata must stay")
	}
	js := RenderJSONL(sess, msgs, nil, x, time.Unix(base+60, 0))
	if n := strings.Count(js, "the brief says to do job one."); n != 10 {
		t.Errorf("jsonl: text must appear once, found %d", n)
	}
	if got := newMetadata(strings.Repeat("x", 200), `{"content":"`+strings.Repeat("x", 200)+`"}`); got != "" {
		t.Errorf("metadata that is only the text must go, got %q", got)
	}
}

// With no record, the export is what it always was.
func TestRenderWithoutExtrasUnchanged(t *testing.T) {
	sess, msgs := fixture()
	if Render(sess, msgs, time.Unix(base, 0)) != RenderWith(sess, msgs, time.Unix(base, 0), Extras{}) {
		t.Error("Render must equal RenderWith with empty Extras")
	}
	if strings.Contains(Render(sess, msgs, time.Unix(base, 0)), "## Time line") {
		t.Error("a plain export has no time line")
	}
}

func TestWriteSessionTreeWritesTheTwin(t *testing.T) {
	dir := t.TempDir()
	sess, msgs, x := fakeRun()
	path, _, err := WriteSessionTreeWith(dir, sess, msgs, nil, time.Unix(base+60, 0), x)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, ".md") {
		t.Fatalf("path %s", path)
	}
	twin := strings.TrimSuffix(path, ".md") + ".jsonl"
	b, err := readFile(twin)
	if err != nil || len(lines(t, b)) < 5 {
		t.Fatalf("twin missing or short: %v", err)
	}
}

func readFile(p string) (string, error) {
	b, err := os.ReadFile(p)
	return string(b), err
}
