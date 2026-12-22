package agent

import (
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/trace"
)

func TestNoteToolRecordsExitTimeoutAndScreenStatus(t *testing.T) {
	trace.Reset()
	defer trace.Reset()
	t0 := time.UnixMilli(1000)
	noteTool("s", message.ToolCall{ID: "c1", Name: "bash", Input: `{"command":"x","timeout":60000}`}, t0, t0.Add(250*time.Millisecond),
		tools.ToolResponse{Content: "oops\n\nExit code 3"}, nil)
	noteTool("s", message.ToolCall{ID: "c2", Name: "view", Input: `{}`}, t0, t0.Add(5*time.Millisecond), tools.ToolResponse{Content: "text"}, nil)
	ev := trace.Events("s")
	if len(ev) != 2 {
		t.Fatalf("got %d events", len(ev))
	}
	d := ev[0].Data
	if d["exit_code"] != 3 || d["timeout_ms"] != 60000 || d["duration_ms"] != int64(250) || d["status_shown"] != "exit 3" {
		t.Errorf("bash note wrong: %v", d)
	}
	if v := ev[1].Data; v["start_ms"] != int64(1000) || v["exit_code"] != nil || v["timeout_ms"] != 0 {
		t.Errorf("view note wrong: %v", v)
	}
	if toolTimeoutMS("bash", `{"command":"x"}`) != tools.DefaultTimeout {
		t.Error("default timeout must be shown when none was asked for")
	}
}

func TestNotePruneNamesTheMessagesAndCalls(t *testing.T) {
	trace.Reset()
	defer trace.Reset()
	long := make([]byte, 1000)
	before := []message.Message{{ID: "t1", Role: message.Tool, Parts: []message.ContentPart{message.ToolResult{ToolCallID: "c1", Content: string(long)}}}}
	after, n := elideOldToolResults(before, 1)
	if n != 1 {
		t.Fatal("setup: nothing elided")
	}
	notePrune("s", "test", before, after)
	ev := trace.Events("s")
	if len(ev) != 1 || ev[0].Kind != trace.KindPrune || ev[0].Data["count"] != 1 {
		t.Fatalf("%+v", ev)
	}
	items := ev[0].Data["items"].([]map[string]any)
	if items[0]["message_id"] != "t1" || items[0]["tool_call_id"] != "c1" || items[0]["chars_removed"] != 1000 {
		t.Errorf("%v", items)
	}
}

func TestNoteHookKeepsNameExitAndStderrHead(t *testing.T) {
	trace.Reset()
	defer trace.Reset()
	noteHook("s", "after_tool", "bash", configHook("notify.cmd"), hookOutcome{exitCode: 2, output: "boom"}, time.Now())
	d := trace.Events("s")[0].Data
	if d["name"] != "notify.cmd" || d["exit_code"] != 2 || d["stderr_head"] != "boom" || d["tool"] != "bash" {
		t.Errorf("%v", d)
	}
}

func configHook(cmd string) config.Hook { return config.Hook{Command: cmd} }
