//go:build linux

// GORILLA OVERRIDE (2026-12-17): the program's own window on the Linux desktop.
//
// The desktop entry used to say Terminal=true. GNOME then opened a plain GNOME
// Terminal window, and that window belongs to the Terminal application: the dock,
// the Activities overview and Alt+Tab showed the terminal icon, never the gorilla.
// GNOME Terminal has no per-window class on Wayland (--class is ignored); the only
// thing that names a window there is the application id of the server process
// that draws it.
//
// So the entry now says Terminal=false and runs `launch` with no terminal at all.
// `launch` sees that stdin is not a terminal, starts a GNOME Terminal server under
// our own application id (windowAppID), and opens the window from that server.
// The window's Wayland app_id (or X11 WM_CLASS) is then windowAppID, which the
// desktop entry claims with StartupWMClass, so GNOME shows the gorilla icon.
// Machines without GNOME Terminal fall back to xterm -class (same matching) and
// then to x-terminal-emulator (a window, but with that terminal's icon).
package cmd

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

// windowAppID names the program's window for the desktop. It must equal
// StartupWMClass in both desktop entries (desktop_entry_test.go checks it).
const windowAppID = "org.gorilla.OpenCode"

// inWindowEnv marks the process started inside our own window, so a launch that
// still has no terminal there never opens a second window in a loop.
const inWindowEnv = "GORILLA_OPENCODE_IN_WINDOW"

// gnomeTerminalServer is where Debian, Ubuntu and Fedora install the server.
var gnomeTerminalServer = []string{
	"/usr/libexec/gnome-terminal-server",
	"/usr/lib/gnome-terminal/gnome-terminal-server",
	"/usr/lib/gnome-terminal-server",
}

// windowCommands lists, in order of preference, the commands that open the
// program in its own window. Each runs `self launch ARGS` inside the window.
func windowCommands(self string, args []string) [][]string {
	inner := append([]string{self, "launch"}, args...)
	var out [][]string
	out = append(out, append([]string{"gnome-terminal", "--app-id", windowAppID,
		"--title", "Gorilla OpenCode", "--"}, inner...))
	out = append(out, append([]string{"xterm", "-class", windowAppID,
		"-title", "Gorilla OpenCode", "-e"}, inner...))
	out = append(out, append([]string{"x-terminal-emulator", "-e"}, inner...))
	return out
}

// openOwnWindow opens the program in a window of its own and reports whether it
// did. It is used only when `launch` has no terminal (a click in the app grid).
func openOwnWindow(self string, args []string) bool {
	if os.Getenv(inWindowEnv) != "" {
		return false
	}
	env := append(os.Environ(), inWindowEnv+"=1")
	for _, c := range windowCommands(self, args) {
		bin, err := exec.LookPath(c[0])
		if err != nil {
			continue
		}
		if c[0] == "gnome-terminal" {
			server := firstExisting(gnomeTerminalServer)
			if server == "" {
				continue
			}
			if startGnomeTerminal(server, bin, c[1:], env) {
				return true
			}
			continue
		}
		cmd := exec.Command(bin, c[1:]...)
		cmd.Env = env
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if cmd.Start() == nil {
			_ = cmd.Process.Release()
			return true
		}
	}
	return false
}

// startGnomeTerminal starts a GNOME Terminal server under windowAppID (a second
// copy exits on its own when one already holds the name) and asks it for a
// window. The server needs a moment to take its name on the session bus, so the
// request is retried for a few seconds.
func startGnomeTerminal(server, client string, clientArgs, env []string) bool {
	srv := exec.Command(server, "--app-id", windowAppID)
	srv.Env = env
	srv.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if srv.Start() == nil {
		_ = srv.Process.Release()
	}
	for i := 0; i < 30; i++ {
		cmd := exec.Command(client, clientArgs...)
		cmd.Env = env
		if cmd.Run() == nil {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

func firstExisting(paths []string) string {
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}
