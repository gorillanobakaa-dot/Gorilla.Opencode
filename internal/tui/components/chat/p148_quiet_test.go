package chat

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/tools/bgjob"
	"github.com/opencode-ai/opencode/internal/message"
)

// P148: a running background command is ONE live line, replaced when it ends;
// its output is never in that line.
func TestBackgroundCommandIsOneLiveLine(t *testing.T) {
	bgjob.SetDir(t.TempDir())
	t.Cleanup(bgjob.Reset)
	if bgStatusText(time.Now()) != "" {
		t.Fatalf("nothing runs, the line must be empty")
	}
	id := bgjob.NextID()
	j := &bgjob.Job{ID: id, Command: "go test ./...", Log: bgjob.LogPath(id), Started: time.Now().Add(-134 * time.Second)}
	bgjob.Register(j, nil)
	got := bgStatusText(time.Now())
	if !strings.HasPrefix(got, "running: go test ./... 2m1") || strings.Contains(got, "\n") {
		t.Errorf("want one line like %q, got %q", "running: go test ./... 2m14s", got)
	}
	bgjob.AppendLog(j.Log, "line one\nline two\n")
	if strings.Contains(bgStatusText(time.Now()), "line one") {
		t.Errorf("the output must never be in the live line")
	}
	bgjob.Finish(id, 0, false, "")
	done := bgStatusText(time.Now())
	if !strings.HasPrefix(done, "done: go test ./... exit 0, ") || strings.Contains(done, "running") {
		t.Errorf("the running line must be replaced by the done line, got %q", done)
	}
	if bgStatusText(time.Now().Add(time.Minute)) != "" {
		t.Errorf("the done line should leave after a while")
	}
}

// P148: the notice reaches the model whole, the screen shows its first line only.
func TestFinishedNoticeShowsOneLine(t *testing.T) {
	bgjob.SetDir(t.TempDir())
	t.Cleanup(bgjob.Reset)
	id := bgjob.NextID()
	bgjob.Register(&bgjob.Job{ID: id, Command: "make all", Log: bgjob.LogPath(id), Started: time.Now().Add(-3 * time.Second)}, nil)
	bgjob.Finish(id, 2, false, "")
	j, _ := bgjob.Get(id)
	full := bgjob.NoticePrefix + bgjob.Event{Job: j, Tail: "boom\nmore"}.Notice()
	line, ok := backgroundNoticeLine(full)
	if !ok || !strings.HasPrefix(line, "failed: make all exit 2") || strings.Contains(line, "\n") {
		t.Fatalf("want a one-line failed step, got %q %v", line, ok)
	}
	if !strings.Contains(full, "exit code 2") || !strings.Contains(full, "boom") {
		t.Errorf("the model must get the exit code and the log tail: %q", full)
	}
	drawn := ansi.Strip(renderNoticeLine(line, 80))
	if strings.Contains(drawn, "boom") || strings.Count(drawn, "\n") != 0 {
		t.Errorf("the screen line must be one line without the output: %q", drawn)
	}
	if !strings.HasPrefix(drawn, "x ") && !strings.HasPrefix(drawn, "●") {
		t.Errorf("failure must carry a marker shape, not colour alone: %q", drawn)
	}
	if _, ok := backgroundNoticeLine("a normal user message"); ok {
		t.Errorf("a normal message must not be taken for a notice")
	}
}

// P148: several tool calls in one assistant turn run and render as ONE grouped line.
func TestSeveralReadsInOneTurnRenderAsOneLine(t *testing.T) {
	setupCompactTest(t)
	var calls []message.ToolCall
	var results []message.Message
	for i := 0; i < 4; i++ {
		id := fmt.Sprintf("c%d", i)
		in, _ := json.Marshal(map[string]string{"file_path": fmt.Sprintf("/work/file%d.go", i)})
		calls = append(calls, message.ToolCall{ID: id, Name: "view", Input: string(in), Finished: true})
		results = append(results, message.Message{Role: message.Tool, Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: id, Name: "view", Content: "package x\n"}}})
	}
	out := ansi.Strip(renderToolSteps(calls, results, 100))
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Fatalf("four reads in one turn must be one line, got %d:\n%s", len(lines), out)
	}
	if !strings.Contains(lines[0], "4") {
		t.Errorf("the grouped line should carry the count: %q", lines[0])
	}
}
