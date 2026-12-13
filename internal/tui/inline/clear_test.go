package inline

import (
	"io"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/opencode-ai/opencode/internal/tui/util"
)

type chatter struct{ scroller }

type clearNow struct{}
type say string

func (m chatter) Init() tea.Cmd { return nil }

func (m chatter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case say:
		return m, tea.Println(string(v))
	case clearNow:
		return m, util.WipeScreen(false)
	}
	return m, nil
}

// Plan G4.3: five /clear in a row leave one prompt, one status bar and no old
// text, on the screen and in the scrollback.
func TestFiveClearsLeaveOnePromptAndNoOldText(t *testing.T) {
	const cols, rows = 80, 20
	out := &safeBuf{}
	in, _ := io.Pipe()
	p := tea.NewProgram(chatter{scroller{footerRows: 3}}, tea.WithInput(in), tea.WithOutput(out), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, err := p.Run(); done <- err }()
	pause := func() { time.Sleep(60 * time.Millisecond) }
	p.Send(tea.WindowSizeMsg{Width: cols, Height: rows})
	pause()
	for range 5 {
		for range 30 {
			p.Send(say("OLD-TEXT"))
		}
		pause()
		p.Send(clearNow{})
		pause()
	}
	p.Send(say("NEW-LINE"))
	snapshot := waitSettled(out, "NEW-LINE", 100*time.Millisecond, 15*time.Second)
	p.Kill()
	<-done

	tm := newTerm(cols, rows)
	tm.Write(snapshot)
	if n := tm.CountEverywhere("FOOTER-PROMPT>"); n != 1 {
		t.Errorf("the prompt appears %d times, want 1:\n%s", n, strings.Join(tm.All(), "\n"))
	}
	if n := tm.CountEverywhere("OLD-TEXT"); n != 0 {
		t.Errorf("%d old lines survived /clear", n)
	}
	if tm.CountOnScreen("NEW-LINE") != 1 {
		t.Error("the new conversation's line is not on screen")
	}
}
