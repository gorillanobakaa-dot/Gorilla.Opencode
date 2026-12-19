package chat

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEditorLargePasteOver300LinesAndImmediateEscCancel(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	m := NewEditorCmp(nil).(*editorCmp)
	m.now = func() time.Time { return now }
	m.settleAfter = func(d time.Duration, msg tea.Msg) tea.Cmd {
		return func() tea.Msg { return msg }
	}
	m.SetSize(100, 12)
	m.SetHeightCeiling(12)

	var wantLines []string
	for i := 1; i <= 360; i++ {
		wantLines = append(wantLines, fmt.Sprintf("line %03d: fieldkit/observe/check", i))
	}
	fullText := strings.Join(wantLines, "\n")

	// Simulate Windows ConPTY character-by-character paste with occasional 35ms
	// render/scheduling hiccups (> old 8ms pasteBurstGap).
	for idx, r := range fullText {
		if idx > 0 && idx%80 == 0 {
			now = now.Add(35 * time.Millisecond)
		} else {
			now = now.Add(500 * time.Microsecond)
		}
		if r == '\n' {
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		} else if r == ' ' {
			m.Update(tea.KeyMsg{Type: tea.KeySpace})
		} else {
			m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
	}
	// Settle the paste
	now = now.Add(enterSettle + 10*time.Millisecond)
	m.Update(measureMsg{})

	if got := m.Value(); got != fullText {
		t.Fatalf("360-line paste corrupted or truncated: got %d lines (%d bytes), want %d lines (%d bytes)",
			strings.Count(got, "\n")+1, len(got), len(wantLines), len(fullText))
	}
	if m.pendingEnter != 0 {
		t.Fatal("paste left a pendingEnter that could accidentally send")
	}

	// Now start a second paste and hit Esc mid-paste: buffered paste + trailing
	// ConPTY keys within pasteCancelDrain must be discarded immediately.
	m.textarea.Reset()
	now = now.Add(time.Second)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	now = now.Add(time.Millisecond)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	now = now.Add(time.Millisecond)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	// Trailing queued ConPTY character right after Esc:
	now = now.Add(5 * time.Millisecond)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	if strings.Contains(m.Value(), "b") || strings.Contains(m.Value(), "z") {
		t.Fatalf("Esc did not discard in-flight/trailing paste buffer: got %q", m.Value())
	}
}

func TestBracketedPasteDoesNotAccidentallySend(t *testing.T) {
	m := NewEditorCmp(nil).(*editorCmp)
	m.SetSize(80, 10)
	pasted := "first line\r\nsecond line\nthird line"
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(pasted), Paste: true})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter, Paste: true})
	m.flushPaste()
	want := "first line\nsecond line\nthird line\n"
	if got := m.Value(); got != want {
		t.Fatalf("bracketed paste = %q, want %q", got, want)
	}
}
