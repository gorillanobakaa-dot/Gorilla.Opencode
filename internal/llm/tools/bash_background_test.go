package tools

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/tools/bgjob"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
)

func sleepThen(seconds int, after string) string {
	if shell.IsWindowsPowerShell() {
		return "Start-Sleep " + p148Itoa(seconds) + "; " + after
	}
	return "sleep " + p148Itoa(seconds) + "; " + after
}

func p148Itoa(n int) string { return strconv.Itoa(n) }

func catchEnd(t *testing.T) chan bgjob.Event {
	t.Helper()
	bgjob.SetDir(t.TempDir())
	ch := make(chan bgjob.Event, 4)
	bgjob.OnEnd = func(e bgjob.Event) { ch <- e }
	t.Cleanup(func() { bgjob.OnEnd = nil; bgjob.Reset() })
	return ch
}

// P148: a 2-second background command returns at once, and its exit code
// reaches the conversation when it ends.
func TestBackgroundCommandReportsItsExitCode(t *testing.T) {
	ch := catchEnd(t)
	start := time.Now()
	job, err := startBackground("sess-1", sleepThen(2, "exit 7"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 1500*time.Millisecond {
		t.Errorf("startBackground waited for the command (%s)", time.Since(start))
	}
	if j, _ := bgjob.Get(job.ID); !j.Running {
		t.Errorf("the command should be running right after the start")
	}
	if msg := backgroundStarted(job); !strings.Contains(msg, "id ") || !strings.Contains(msg, "NOT stopped by the clock") {
		t.Errorf("start message lacks the id or the no-limit promise: %q", msg)
	}
	select {
	case e := <-ch:
		if e.Job.ExitCode != 7 || e.Job.Running {
			t.Fatalf("want ended with exit 7, got %+v", e.Job)
		}
		n := e.Notice()
		if !strings.Contains(n, "exit code 7") || !strings.Contains(n, "FAILED") || !strings.Contains(n, "bash_output") {
			t.Errorf("notice must say the exit code in plain words: %q", n)
		}
		if e.Job.SessionID != "sess-1" {
			t.Errorf("notice is for the wrong session: %q", e.Job.SessionID)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("no notice when the command ended")
	}
}

// P148: no clock stops a background command; only bash_stop does, on request.
func TestBackgroundCommandRunsUntilAskedToStop(t *testing.T) {
	ch := catchEnd(t)
	job, err := startBackground("sess-2", sleepThen(120, "echo never"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(1500 * time.Millisecond)
	if j, _ := bgjob.Get(job.ID); !j.Running {
		t.Fatalf("still within its life, it must run: %+v", j)
	}
	list, _ := NewBashOutputTool().Run(context.Background(), ToolCall{Input: `{}`})
	if !strings.Contains(list.Content, "running:") {
		t.Errorf("list should show one running line: %q", list.Content)
	}
	if r, _ := NewBashStopTool().Run(context.Background(), ToolCall{Input: `{"id":` + p148Itoa(job.ID) + `}`}); r.IsError {
		t.Fatalf("stop refused: %q", r.Content)
	}
	select {
	case e := <-ch:
		if e.Job.ID != job.ID {
			t.Errorf("wrong job ended")
		}
	case <-time.After(60 * time.Second):
		t.Fatal("stop did not end the command")
	}
}

// P148: a foreground command that reaches its limit keeps running as a
// background command, and is reported at its end. Real shell, real OnDetach.
func TestForegroundTimeoutMovesToBackgroundAndFinishes(t *testing.T) {
	ch := catchEnd(t)
	dir := t.TempDir()
	shell.ResetPersistentShell(dir)
	t.Cleanup(func() { shell.ResetPersistentShell(dir) })
	sh := shell.GetPersistentShell(dir)
	if sh == nil {
		t.Skip("no shell")
	}
	marker := filepath.Join(dir, "m.txt")
	after := "echo ok > '" + marker + "'"
	if shell.IsWindowsPowerShell() {
		after = "Set-Content -Path '" + marker + "' -Value ok"
	}
	ctx := context.WithValue(context.Background(), SessionIDContextKey, "sess-3")
	_, _, _, interrupted, det, err := sh.ExecDetach(ctx, sleepThen(3, after), 700)
	if err != nil || det == nil {
		t.Fatalf("want the command moved to the background, got %v %v", det, err)
	}
	if interrupted {
		t.Errorf("must not be reported as interrupted")
	}
	msg := detachedMessage(det.ID, det.Limit, det.Log)
	if !strings.Contains(msg, "STILL RUNNING") || !strings.Contains(msg, "NOT stopped") {
		t.Errorf("message must say it still runs: %q", msg)
	}
	select {
	case e := <-ch:
		if e.Job.ExitCode != 0 || e.Job.SessionID != "sess-3" {
			t.Errorf("want exit 0 for sess-3, got %+v", e.Job)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the moved command never reported its end")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the command did not finish its work: %v", err)
	}
}

func TestBashDescriptionTeachesBackgroundAndBatching(t *testing.T) {
	d := bashDescription()
	for _, want := range []string{"background:true", "no time limit", "keeps running", "bash_output", "parallel"} {
		if !strings.Contains(d, want) {
			t.Errorf("description lacks %q", want)
		}
	}
	if MaxTimeout < 12*60*60*1000 {
		t.Errorf("a model must be able to ask for hours; max is %d ms", MaxTimeout)
	}
	if _, ok := (&bashTool{}).Info().Parameters["background"]; !ok {
		t.Errorf("schema lacks the background flag")
	}
}
