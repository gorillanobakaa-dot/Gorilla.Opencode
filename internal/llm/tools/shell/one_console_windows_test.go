//go:build windows

package shell

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 2026-12-07: a program started from a process with no console got a visible
// terminal window, and so did each of its children (about 410 windows from one
// review run). The agent's shell must bring one hidden console of its own, and
// everything it starts must share that one.
//
// The test process has a console, so the check runs in a copy of itself that
// is started with none, as a headless OpenCode is.
const oneConsoleHelper = "GORILLA_ONE_CONSOLE_HELPER"

func TestShellAndItsChildrenShareOneHiddenConsole(t *testing.T) {
	if os.Getenv(oneConsoleHelper) == "1" {
		fmt.Println(consoleOfShell())
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestShellAndItsChildrenShareOneHiddenConsole$", "-test.v")
	cmd.Env = append(os.Environ(), oneConsoleHelper+"=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("helper: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "RESULT visible=false shared=true") {
		t.Fatalf("the shell's console is visible, or its children do not share it:\n%s", out)
	}
}

// consoleOfShell starts the shell with five children, joins the shell's console
// and reports whether it has a visible window and who is on it.
func consoleOfShell() string {
	k32 := windows.NewLazySystemDLL("kernel32.dll")
	u32 := windows.NewLazySystemDLL("user32.dll")
	if cp, _, _ := k32.NewProc("GetConsoleCP").Call(); cp != 0 {
		return "the helper has a console of its own: the test proves nothing"
	}
	cmd, job, stdin, err := startShell("cmd.exe", []string{"/d", "/q", "/k"}, os.TempDir())
	if err != nil {
		return err.Error()
	}
	defer func() {
		_ = stdin.Close()
		job.Close()
		_ = cmd.Process.Kill()
	}()
	const children = 5
	for i := 0; i < children; i++ {
		fmt.Fprint(stdin, "start /b ping -n 30 127.0.0.1 >nul\r\n")
	}
	end := time.Now().Add(20 * time.Second)
	for {
		if ok, _, _ := k32.NewProc("AttachConsole").Call(uintptr(cmd.Process.Pid)); ok != 0 {
			break
		}
		if time.Now().After(end) {
			return "could not join the console of the shell"
		}
		time.Sleep(50 * time.Millisecond)
	}
	pids := make([]uint32, 64)
	var n uintptr
	for time.Now().Before(end) {
		n, _, _ = k32.NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
		if n >= children+2 { // the shell, its children and this helper
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	visible := false
	if w, _, _ := k32.NewProc("GetConsoleWindow").Call(); w != 0 {
		v, _, _ := u32.NewProc("IsWindowVisible").Call(w)
		visible = v != 0
	}
	return fmt.Sprintf("RESULT visible=%v shared=%v (%d processes on one console)", visible, n >= children+2, n)
}
