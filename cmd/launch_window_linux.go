//go:build linux

// GORILLA OVERRIDE (2026-12-17): the program's own window on the Linux desktop.
//
// The desktop entry used to say Terminal=true. GNOME then opened a GNOME Terminal
// window, and every GNOME Terminal window is named "Gnome-terminal": the name is
// compiled into gnome-terminal-server (g_set_prgname / gdk_set_program_class), and
// neither --class nor --app-id changes it. GNOME matches that name to the Terminal
// application, so the dock, the Activities overview and Alt+Tab showed the
// terminal icon, never the gorilla.
//
// So the entry now says Terminal=false, claims the window name windowAppID with
// StartupWMClass, and runs `launch` with no terminal at all. `launch` sees that
// stdin is not a terminal and opens a terminal that CAN name its window (foot,
// kitty, alacritty, xterm), named windowAppID. GNOME matches the name to the
// entry and shows the gorilla icon. Proven on the VAIO screen, 2026-12-17: an
// xterm with -class org.gorilla.OpenCode plus an entry with
// StartupWMClass=org.gorilla.OpenCode showed the gorilla in the dock, the
// overview and Alt+Tab. The .deb depends on xterm (or one of the others), so one
// is always there; x-terminal-emulator is the last resort (a window, but with
// that terminal's icon).
package cmd

import (
	"os"
	"os/exec"
	"syscall"
)

// windowAppID names the program's window for the desktop. It must equal
// StartupWMClass in both desktop entries (desktop_entry_test.go checks it).
const windowAppID = "org.gorilla.OpenCode"

// inWindowEnv marks the process started inside our own window, so a launch that
// still has no terminal there never opens a second window in a loop.
const inWindowEnv = "GORILLA_OPENCODE_IN_WINDOW"

const windowTitle = "Gorilla OpenCode"

// windowCommands lists, in order of preference, the commands that open the
// program in its own window. Each runs `self launch ARGS` inside the window.
// Every one but the last names the window windowAppID.
func windowCommands(self string, args []string) [][]string {
	inner := append([]string{self, "launch"}, args...)
	with := func(head ...string) []string { return append(head, inner...) }
	return [][]string{
		with("foot", "--app-id", windowAppID, "--title", windowTitle),
		with("kitty", "--class", windowAppID, "--title", windowTitle),
		with("alacritty", "--class", windowAppID, "--title", windowTitle, "-e"),
		with("xterm", "-name", windowAppID, "-class", windowAppID, "-title", windowTitle,
			"-tn", "xterm-256color", "-fa", "Monospace", "-fs", "11",
			"-bg", "black", "-fg", "white", "-geometry", "120x36",
			"-xrm", "XTerm*selectToClipboard: true", "-e"),
		with("x-terminal-emulator", "-e"),
	}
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
