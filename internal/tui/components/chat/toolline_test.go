package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/message"
)

func TestToolRunLine(t *testing.T) {
	got := toolRunLine("gorilla-audit", 130*time.Second, 40*time.Second)
	for _, want := range []string{"gorilla-audit running", "model waits for the tool", "past runs ~", "esc cancels"} {
		if !strings.Contains(got, want) {
			t.Errorf("line lacks %q: %q", want, got)
		}
	}
	if got := toolRunLine("ls", 3*time.Second, 0); strings.Contains(got, "past runs") || !strings.Contains(got, "model waits for the tool") {
		t.Errorf("no history: %q", got)
	}
}

func TestToolWatchLearnsFromARun(t *testing.T) {
	asst := message.Message{Role: message.Assistant, Parts: []message.ContentPart{
		message.ToolCall{ID: "c1", Name: "bash", Finished: true}}}
	done := message.Message{Role: message.Tool, Parts: []message.ContentPart{
		message.ToolResult{ToolCallID: "c1"}}}
	var w toolWatch
	t0 := time.Now()
	if l := w.Observe(t0, []message.Message{{Role: message.User}, asst}); !strings.Contains(l, "esc cancels") {
		t.Fatalf("pending tool shows no line: %q", l)
	}
	if l := w.Observe(t0.Add(30*time.Second), []message.Message{{Role: message.User}, asst, done}); l != "" {
		t.Errorf("finished tool still shows %q", l)
	}
	if pastToolRuns.typical("bash") != 30*time.Second {
		t.Errorf("run not learned: %v", pastToolRuns.typical("bash"))
	}
}
