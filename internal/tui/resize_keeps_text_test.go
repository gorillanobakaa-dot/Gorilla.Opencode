package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// P54: a resize must not lose anything already printed. The model draws a
// 3-line frame (full-width divider, prompt, full-width status) through the real
// frameTracker and the real bubbletea renderer, onto a terminal that rewraps.

type printMsg []string
type spinMsg struct{}

type resizeProbe struct {
	frames *frameTracker
	w      int
	spin   int
}

func (m resizeProbe) Init() tea.Cmd { return nil }

func (m resizeProbe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = msg.Width
		if repair := m.frames.resized(msg.Width, true); repair != "" {
			return m, tea.Println("\r" + repair) // as tui.go does
		}
	case printMsg:
		var cmds []tea.Cmd
		for _, l := range msg {
			cmds = append(cmds, tea.Println("\r"+l)) // as chat.printLine does
		}
		return m, tea.Sequence(cmds...)
	case spinMsg:
		m.spin++
	}
	return m, nil
}

func (m resizeProbe) View() string {
	w := m.w
	if w <= 0 {
		w = 80
	}
	status := fmt.Sprintf(" working %d", m.spin)
	status += strings.Repeat(" ", max(0, w-ansi.StringWidth(status)))
	view := strings.Join([]string{strings.Repeat("─", w), " >", status}, "\n")
	return m.frames.frame(view, w)
}

func settle() { time.Sleep(150 * time.Millisecond) }

// paragraph returns n printed lines, each one marker plus filler, wrapped to the
// width the app currently has (the app wraps to its own width).
func paragraph(tag string, n, w int) []string {
	var out []string
	for i := 0; i < n; i++ {
		s := fmt.Sprintf("%s-%03d ", tag, i) + strings.Repeat("word ", 40)
		out = append(out, strings.TrimRight(s[:min(len(s), w-1)], " "))
	}
	return out
}

func runResizeScenario(t *testing.T, sizes [][2]int, lag time.Duration) {
	t.Helper()
	term := newReflowTerm(sizes[0][0], sizes[0][1])
	m := resizeProbe{frames: &frameTracker{}, w: sizes[0][0]}
	p := tea.NewProgram(m, tea.WithOutput(term), tea.WithInput(nil), tea.WithoutSignals())
	done := make(chan struct{})
	go func() { _, _ = p.Run(); close(done) }()
	defer func() { p.Kill(); <-done }()
	p.Send(tea.WindowSizeMsg{Width: sizes[0][0], Height: sizes[0][1]})
	settle()

	var want []string
	for i, sz := range sizes {
		if i > 0 {
			term.Resize(sz[0], sz[1]) // the terminal reflows at once ...
			time.Sleep(lag)           // ... the program hears about it later
			p.Send(spinMsg{})
			p.Send(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			settle()
		}
		batch := paragraph(fmt.Sprintf("S%d", i), 8, sz[0])
		for _, l := range batch {
			want = append(want, strings.Fields(l)[0])
		}
		p.Send(printMsg(batch))
		settle()
		p.Send(spinMsg{})
		settle()
	}
	for _, tag := range want {
		if got := term.Count(tag + " "); got != 1 {
			t.Errorf("%s appears %d times after the resizes, want exactly 1\n%s", tag, got,
				strings.Join(term.Logical(), "\n"))
			return
		}
	}
}

func TestResizeNeverLosesPrintedLines(t *testing.T) {
	cases := map[string][][2]int{
		"maximise then restore": {{120, 30}, {239, 64}, {120, 30}},
		"shrink then grow":      {{169, 43}, {80, 24}, {169, 43}},
		"many steps":            {{120, 30}, {200, 50}, {90, 40}, {239, 64}, {100, 30}, {160, 45}},
		"width only":            {{150, 40}, {60, 40}, {150, 40}},
	}
	for name, sizes := range cases {
		for _, lag := range []time.Duration{0, 300 * time.Millisecond} {
			t.Run(fmt.Sprintf("%s lag %v", name, lag), func(t *testing.T) {
				runResizeScenario(t, sizes, lag)
			})
		}
	}
}
