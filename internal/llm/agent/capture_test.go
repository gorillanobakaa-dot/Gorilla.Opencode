package agent

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/message"
)

func TestCaptureIsOffUnlessAFileIsNamed(t *testing.T) {
	t.Setenv(captureEnv, "")
	if captureTarget() != "" {
		t.Fatal("capture must be off by default")
	}
	t.Setenv(captureEnv, "https://example.org/x")
	if captureTarget() != "" {
		t.Fatal("a URL must be refused: the capture stays on this machine")
	}
	f := filepath.Join(t.TempDir(), "c.jsonl")
	t.Setenv(captureEnv, f)
	if captureTarget() != f {
		t.Fatal("a local file must be accepted")
	}
}

func TestCaptureListsLinuxCuesWithWhereTheySit(t *testing.T) {
	sys := "You are on Windows. Never write to /tmp. Use ls -la only on Linux."
	rec := buildCapture("s1", "coder", "m1", sys, nil,
		[]message.Message{{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "hello there"}}}},
		time.Unix(0, 0))
	if rec.SystemChars != len(sys) || rec.HistoryCount != 1 || rec.HistoryChars != len("hello there") {
		t.Errorf("sizes wrong: %+v", rec)
	}
	var found []string
	for _, c := range rec.LinuxCues {
		if c.Where != "system prompt" {
			t.Errorf("cue %q placed at %q", c.Cue, c.Where)
		}
		found = append(found, strings.ToLower(c.Cue))
	}
	if got := strings.Join(found, ","); !strings.Contains(got, "/tmp") || !strings.Contains(got, "ls -l") {
		t.Errorf("cues found: %q", got)
	}
}

func TestCaptureRecordCountsTokensFromChars(t *testing.T) {
	rec := buildCapture("s1", "coder", "m1", "sys", nil, nil, time.Unix(0, 0))
	if rec.Time == "" || rec.ApproxTokens != len("sys")/4 {
		t.Fatalf("record: %+v", rec)
	}
}
