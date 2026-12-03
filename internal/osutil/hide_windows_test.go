//go:build windows

package osutil

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestHideWindow(t *testing.T) {
	if HideWindow(nil) != nil {
		t.Fatal("HideWindow(nil) should return nil")
	}

	cmd := exec.Command("cmd", "/c", "echo", "ok")
	if got := HideWindow(cmd); got != cmd {
		t.Fatal("HideWindow must return the passed *exec.Cmd")
	}
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow {
		t.Fatal("expected HideWindow=true on Windows")
	}
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("expected CREATE_NO_WINDOW in CreationFlags, got %#x", cmd.SysProcAttr.CreationFlags)
	}

	// Existing SysProcAttr flags must be preserved.
	const suspendFlag uint32 = 0x00000004
	cmd2 := exec.Command("cmd", "/c", "echo", "ok")
	cmd2.SysProcAttr = &syscall.SysProcAttr{CreationFlags: suspendFlag}
	HideWindow(cmd2)
	if !cmd2.SysProcAttr.HideWindow {
		t.Fatal("expected HideWindow=true when SysProcAttr was pre-populated")
	}
	if cmd2.SysProcAttr.CreationFlags&(suspendFlag|createNoWindow) != (suspendFlag | createNoWindow) {
		t.Fatalf("expected both existing and CREATE_NO_WINDOW flags, got %#x", cmd2.SysProcAttr.CreationFlags)
	}
}
