package tui

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// G4.9: Find gets its own screen instead of starting under the status bar.
func TestFindRunsOnItsOwnScreen(t *testing.T) {
	var out bytes.Buffer
	f := findExec{
		cmd: exec.Command(os.Args[0], "-test.run=^$"),
		in:  strings.NewReader("\n"),
		out: &out,
	}
	if err := f.Run(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "\x1b[?1049h") || !strings.HasSuffix(got, "\x1b[?1049l") {
		t.Errorf("Find did not open and close its own screen: %q", got)
	}
}
