//go:build linux

package cmd

import (
	"strings"
	"testing"
)

// The first choice must open GNOME Terminal under the program's own application
// id, and every command must run `launch` again inside the window, or the window
// is named after the terminal and GNOME shows the terminal icon.
func TestWindowCommandsNameTheWindow(t *testing.T) {
	cmds := windowCommands("/usr/bin/gorilla-opencode", []string{"--plain"})
	first := strings.Join(cmds[0], " ")
	if !strings.HasPrefix(first, "gnome-terminal --app-id "+windowAppID+" ") {
		t.Errorf("first window command does not name the window %s: %s", windowAppID, first)
	}
	for _, c := range cmds {
		line := strings.Join(c, " ")
		if !strings.HasSuffix(line, "/usr/bin/gorilla-opencode launch --plain") {
			t.Errorf("window command does not run launch with the arguments: %s", line)
		}
	}
	if !strings.Contains(strings.Join(cmds[1], " "), "-class "+windowAppID) {
		t.Errorf("xterm fallback does not set the window class: %v", cmds[1])
	}
}

// Inside our own window `launch` must never open another window.
func TestOpenOwnWindowStopsInsideItsWindow(t *testing.T) {
	t.Setenv(inWindowEnv, "1")
	if openOwnWindow("/bin/true", nil) {
		t.Error("openOwnWindow opened a window although it already runs in one")
	}
}
