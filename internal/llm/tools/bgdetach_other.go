//go:build !windows

package tools

import (
	"os/exec"
	"syscall"
)

// detach puts the command in its own session and process group, so it is not
// stopped with the app terminal.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
