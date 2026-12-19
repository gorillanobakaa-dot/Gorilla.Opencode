//go:build windows

package tools

import (
	"os/exec"
	"syscall"
)

// detach gives the command its own process group and no console window.
func detach(cmd *exec.Cmd) {
	const createNewProcessGroup = 0x00000200
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNewProcessGroup | createNoWindow}
}
