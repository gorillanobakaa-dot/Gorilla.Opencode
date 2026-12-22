package tools

import (
	"strings"
	"testing"
)

func TestCollapseProgressKeepsLastCarriageReturnState(t *testing.T) {
	in := "Preparing worktree\nUpdating files:  10% (485/4582)\rUpdating files:  50% (2291/4582)\rUpdating files: 100% (4582/4582), done.\nHEAD is now at abc\n"
	got := collapseProgress(in)
	want := "Preparing worktree\nUpdating files: 100% (4582/4582), done.\nHEAD is now at abc\n"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestCollapseProgressKeepsLastOfSeparateMeterLines(t *testing.T) {
	var b strings.Builder
	b.WriteString("start\n")
	for _, p := range []string{" 10% (1/10)", " 50% (5/10)", "100% (10/10), done."} {
		b.WriteString("Updating files: " + p + "\n")
	}
	b.WriteString("end")
	got := collapseProgress(b.String())
	if strings.Count(got, "Updating files") != 1 || !strings.Contains(got, "100% (10/10)") {
		t.Errorf("not collapsed: %q", got)
	}
}

func TestCollapseProgressLeavesPlainOutputAlone(t *testing.T) {
	in := "a\nb 50% done\nc\n"
	if got := collapseProgress(in); got != in {
		t.Errorf("changed plain output: %q", got)
	}
}

func TestDefaultBashTimeoutFitsASlowLaptop(t *testing.T) {
	if DefaultTimeout < 10*60*1000 {
		t.Errorf("default %d ms cuts a ~2 min guarded commit on a slow disk", DefaultTimeout)
	}
	if MaxTimeout < DefaultTimeout {
		t.Errorf("max %d below default %d", MaxTimeout, DefaultTimeout)
	}
}
