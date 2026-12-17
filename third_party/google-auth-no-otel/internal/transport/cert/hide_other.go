//go:build !windows

package cert

import "os/exec"

func hideWindow(cmd *exec.Cmd) *exec.Cmd {
	return cmd
}
