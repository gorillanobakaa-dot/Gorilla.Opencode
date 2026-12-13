package fileutil

import "testing"

func TestSkipHiddenAgentWorktrees(t *testing.T) {
	for _, p := range []string{".claude/worktrees/x/main.go", "a/.claude/worktrees"} {
		if !SkipHidden(p) {
			t.Errorf("%q must be skipped (G0.3)", p)
		}
	}
	if SkipHidden("internal/worktrees/x.go") {
		t.Error("a plain folder named worktrees is real source")
	}
}
