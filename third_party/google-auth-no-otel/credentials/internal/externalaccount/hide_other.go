//go:build !windows

package externalaccount

import "os/exec"

func hideWindow(cmd *exec.Cmd) *exec.Cmd {
	return cmd
}
