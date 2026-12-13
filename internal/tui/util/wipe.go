package util

import tea "github.com/charmbracelet/bubbletea"

// WipeScreen empties the screen for a new conversation in scrollback mode.
//
// GORILLA (2026-12-13, plan G4.3): erasing the screen alone left the old text
// and old status bars above it (Windows Terminal moves an erased screen into
// scrollback), so /clear looked like it had not cleared and showed the bar two
// or three times. Unless the person keeps history, the scrollback is erased
// too: home, erase screen, erase scrollback. It goes through Println so the
// renderer writes it in order and repaints its one frame underneath.
func WipeScreen(keepHistory bool) tea.Cmd {
	if keepHistory {
		return tea.ClearScreen
	}
	return tea.Println("\x1b[H\x1b[2J\x1b[3J")
}
