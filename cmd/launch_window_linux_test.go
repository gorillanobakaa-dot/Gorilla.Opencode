//go:build linux

package cmd

import (
	"strings"
	"testing"
)

// Every window command but the last-resort one must name the window
// windowAppID, and every one must run `launch` with the arguments inside the
// window. GNOME Terminal must never be on the list: its window name is fixed to
// "Gnome-terminal", so GNOME always shows the Terminal icon for it.
func TestWindowCommandsNameTheWindow(t *testing.T) {
	cmds := windowCommands("/usr/bin/gorilla-opencode", []string{"--plain"})
	for i, c := range cmds {
		line := strings.Join(c, " ")
		if !strings.HasSuffix(line, "/usr/bin/gorilla-opencode launch --plain") {
			t.Errorf("window command does not run launch with the arguments: %s", line)
		}
		if c[0] == "gnome-terminal" {
			t.Errorf("gnome-terminal cannot name its window; GNOME shows the Terminal icon: %s", line)
		}
		if i < len(cmds)-1 && !strings.Contains(line, " "+windowAppID+" ") {
			t.Errorf("window command does not name the window %s: %s", windowAppID, line)
		}
	}
	names := map[string]bool{}
	for _, c := range cmds {
		names[c[0]] = true
	}
	if !names["xterm"] {
		t.Error("xterm, the terminal the .deb depends on, is not a window command")
	}
}

// Inside our own window `launch` must never open another window.
func TestOpenOwnWindowStopsInsideItsWindow(t *testing.T) {
	t.Setenv(inWindowEnv, "1")
	if openOwnWindow("/bin/true", nil) {
		t.Error("openOwnWindow opened a window although it already runs in one")
	}
}
