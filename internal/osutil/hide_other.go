//go:build !windows

package osutil

import "os/exec"

// HideWindow is a no-op off Windows.
func HideWindow(cmd *exec.Cmd) *exec.Cmd {
	return cmd
}
