package tui

import (
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/opencode-ai/opencode/internal/arsenal"
)

type installDoneMsg struct {
	title string
	err   error
}

// installCommand runs exactly the commands the question showed, one after the
// other, stopping at the first failure.
func installCommand(o arsenal.Offer) *exec.Cmd {
	line := strings.Join(o.Commands, " && ")
	if runtime.GOOS == "windows" {
		return exec.Command("cmd", "/c", line)
	}
	return exec.Command("sh", "-c", line)
}

// runInstall hands the terminal to the package manager (it may ask for a
// password) and reports how it went.
func runInstall(o arsenal.Offer) tea.Cmd {
	return tea.ExecProcess(installCommand(o), func(err error) tea.Msg {
		return installDoneMsg{title: o.Title, err: err}
	})
}
