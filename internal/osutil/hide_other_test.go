//go:build !windows

package osutil

import (
	"os/exec"
	"testing"
)

func TestHideWindowNoop(t *testing.T) {
	if HideWindow(nil) != nil {
		t.Fatal("HideWindow(nil) should return nil")
	}
	cmd := exec.Command("echo", "ok")
	if got := HideWindow(cmd); got != cmd {
		t.Fatal("HideWindow must return the passed *exec.Cmd")
	}
}
