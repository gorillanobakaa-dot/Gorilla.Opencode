package tui

// GORILLA (2026-12-07): /find opens Fieldkit's own search in this terminal, so a
// person has the same Find here as in a terminal: everyday sentences, their
// language, one decision at a time. The model's hint (internal/fieldkit) is a
// separate thing; the person never saw a search of their own.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// findArgs: the person's words stay words; "--" keeps one that starts with a
// dash from being read as an option.
func findArgs(typed string) []string {
	words := strings.Fields(typed)
	if len(words) == 0 {
		return []string{"find"}
	}
	return append([]string{"find", "--"}, words...)
}

// findExec uses the process's own console, not the reader bubbletea offers:
// Fieldkit asks questions only when it sees a real terminal.
type findExec struct {
	cmd *exec.Cmd
	in  io.Reader
	out io.Writer
}

// Run draws Find on its own screen. Inline mode leaves the chat and its status
// bar where they are, so without this Find started underneath them.
func (f findExec) Run() error {
	// Windows consoles ignore the screen codes unless asked; a no-op elsewhere.
	if restore, err := termenv.EnableVirtualTerminalProcessing(termenv.DefaultOutput()); err == nil {
		defer func() { _ = restore() }()
	}
	fmt.Fprint(f.out, "\x1b[?1049h\x1b[H\x1b[2J")
	defer fmt.Fprint(f.out, "\x1b[?1049l")

	f.cmd.Stdin, f.cmd.Stdout, f.cmd.Stderr = f.in, f.out, f.out
	err := f.cmd.Run()
	fmt.Fprint(f.out, "\nPress Enter to go back to the chat. ")
	_, _ = bufio.NewReader(f.in).ReadString('\n')
	return err
}

func (findExec) SetStdin(io.Reader)  {}
func (findExec) SetStdout(io.Writer) {}
func (findExec) SetStderr(io.Writer) {}

func findCommand(typed string) tea.Cmd {
	path, err := exec.LookPath("fieldkit")
	if err != nil {
		return util.ReportWarn("/find needs Fieldkit, and it is not on this computer.")
	}
	cmd := exec.Command(path, findArgs(typed)...)
	cmd.Env = findEnv(os.Environ())
	return tea.Exec(findExec{cmd: cmd, in: os.Stdin, out: os.Stdout}, func(err error) tea.Msg {
		// 3 is Fieldkit's "something was found to fix", not a failure.
		if exit, ok := err.(*exec.ExitError); err == nil || (ok && exit.ExitCode() == 3) {
			return nil
		}
		return util.InfoMsg{Type: util.InfoTypeError, Msg: "Find stopped: " + err.Error()}
	})
}

// findEnv: Gorilla OpenCode speaks English, so Find opens in English unless the
// person chose another language there (Fieldkit keeps that choice) or set
// FIELDKIT_LANG. GORILLA (2026-12-09, qwen.4 trial, plan G3.1): /find opened in
// Romanian on an English computer and the owner could not tell why.
func findEnv(env []string) []string {
	for _, kv := range env {
		if strings.HasPrefix(kv, "FIELDKIT_LANG_DEFAULT=") {
			return env
		}
	}
	return append(env, "FIELDKIT_LANG_DEFAULT=en")
}
