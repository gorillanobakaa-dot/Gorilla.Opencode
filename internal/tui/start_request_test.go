package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// --start: the request is sent once, when the window gets its size, and a later
// resize does not send it again.
func TestStartRequestIsSentOnce(t *testing.T) {
	r := newStartupRun(t)
	r.a.startPrompt = "hello from --start"
	r.send(tea.WindowSizeMsg{Width: 120, Height: 30})
	r.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	got := r.sent()
	if len(got) != 1 || got[0] != `message "hello from --start"` {
		t.Fatalf("sent %v", got)
	}
}
