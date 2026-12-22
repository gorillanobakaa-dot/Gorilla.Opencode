//go:build windows

package bgjob

import (
	"fmt"
	"os/exec"

	"golang.org/x/sys/windows"
)

// ProcessAlive says whether a process with this id still exists.
func ProcessAlive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if windows.GetExitCodeProcess(h, &code) != nil {
		return false
	}
	return code == 259 // STILL_ACTIVE
}

// KillTree ends a process and everything it started.
func KillTree(pid int) error {
	out, err := exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(pid)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("taskkill: %v: %s", err, out)
	}
	return nil
}
