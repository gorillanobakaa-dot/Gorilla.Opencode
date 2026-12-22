package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

func TestHookFailureNoteNamesHookExitAndStderr(t *testing.T) {
	h := config.Hook{Event: config.HookAfterTool, Command: "python check.py"}
	n := hookFailureNote(config.HookAfterTool, h, hookOutcome{exitCode: 3, output: "boom: bad\nline2"})
	for _, want := range []string{"python check.py", "code 3", "boom: bad", "after_tool"} {
		if !strings.Contains(n, want) {
			t.Errorf("note lacks %q: %q", want, n)
		}
	}
	if hookFailureNote(config.HookAfterTool, h, hookOutcome{}) != "" {
		t.Error("a passing hook must give no note")
	}
}

func TestTitleFromRequestUsesTheFirstRequest(t *testing.T) {
	if got := TitleFromRequest("  Do JOB 1\nfrom the brief  "); got != "Do JOB 1 from the brief" {
		t.Errorf("got %q", got)
	}
	if TitleFromRequest("   ") != "" {
		t.Error("blank request must give no title")
	}
}
