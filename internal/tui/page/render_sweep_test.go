package page

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/tui/components/core"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
)

// P54: the render sweep. PR 317's test only checked that rectangles do not
// overlap. This one renders the REAL screens (chat page, model-change dialog,
// model picker, help, status bar) at every size from 60x20 to 300x80 and fails
// if a line is wider than the width, the frame is taller than the height, or a
// word is cut. A second test feeds it a deliberate overflow to prove it can fail.

type sweepScreen struct {
	name   string
	render func(w, h int) string
}

func sweepModels(t *testing.T) (cheap, dear models.ModelID) {
	t.Helper()
	cheap = models.ModelID("local.test/sweep-cheap-flash")
	dear = models.ModelID("local.test/sweep-dear-thinking")
	for id, nm := range map[models.ModelID]string{cheap: "Cheap Flash", dear: "Dear Thinking"} {
		in, out := 0.10, 0.40
		if id == dear {
			in, out = 15, 75
		}
		models.SupportedModels[id] = models.Model{
			ID: id, Name: nm, Provider: models.ProviderLocal,
			CostPer1MIn: in, CostPer1MOut: out, ContextWindow: 128000, DefaultMaxTokens: 4096,
		}
		models.RegisterLocalRouteForTestNamed(id, "http://127.0.0.1:1/v1", "k", "test-endpoint")
		id := id
		t.Cleanup(func() {
			delete(models.SupportedModels, id)
			models.ClearLocalRouteForTest(id)
		})
	}
	return cheap, dear
}

func sweepScreens(t *testing.T) []sweepScreen {
	chatApp := newTestChatPage(t).app // loads config in a temp dir
	// A short working folder: the status bar shows it, and a temp folder named after
	// this test would put test-name fragments on screen.
	short, err := os.MkdirTemp("", "sw")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(short) })
	config.Get().WorkingDir = short // Load keeps the first folder it was given
	cheap, dear := sweepModels(t)
	moves := []config.AgentModelMove{
		{Agent: config.AgentTitle, From: cheap, To: dear},
		{Agent: config.AgentSummarizer, From: cheap, To: dear},
		{Agent: config.AgentResearch, From: cheap, To: dear},
	}
	size := func(m tea.Model, w, h int) tea.Model {
		m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		return m
	}
	return []sweepScreen{
		{"chat", func(w, h int) string {
			p := NewChatPage(chatApp)
			p, _ = p.Update(tea.WindowSizeMsg{Width: w, Height: h})
			return p.View()
		}},
		{"model-change-dialog", func(w, h int) string {
			return size(dialog.NewModelFollowDialogCmp(moves), w, h).View()
		}},
		{"model-picker", func(w, h int) string {
			return size(dialog.NewModelDialogCmp(), w, h).View()
		}},
		{"help", func(w, h int) string {
			hp := dialog.NewHelpCmp()
			hp.SetBindings([]key.Binding{
				key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit the program")),
				key.NewBinding(key.WithKeys("ctrl+o"), key.WithHelp("ctrl+o", "choose another model")),
				key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "stop what is running")),
			})
			return size(hp, w, h).View()
		}},
		{"status-bar", func(w, h int) string {
			return size(core.NewStatusCmp(nil), w, h).View()
		}},
	}
}

func plainWords(s string) []string {
	return strings.FieldsFunc(ansi.Strip(s), func(r rune) bool { return !unicode.IsLetter(r) })
}

// sweepProblems returns what is wrong with one rendered frame.
func sweepProblems(name, out string, w, h int, known map[string]bool) []string {
	var bad []string
	for i, line := range strings.Split(out, "\n") {
		if got := ansi.StringWidth(line); got > w {
			bad = append(bad, fmt.Sprintf("%s: line %d is %d columns, wider than %d: %q", name, i, got, w, ansi.Strip(line)))
			break
		}
	}
	if got := lipgloss.Height(out); got > h {
		bad = append(bad, fmt.Sprintf("%s: frame is %d rows, taller than %d", name, got, h))
	}
	for _, wd := range plainWords(out) {
		// A word shortened with a visible ellipsis is a marked truncation, not a cut.
		if len([]rune(wd)) >= 5 && !known[wd] && !markedTruncation(out, wd, known) {
			bad = append(bad, fmt.Sprintf("%s: word cut or split: %q", name, wd))
			break
		}
	}
	return bad
}

func TestRenderSweepRealScreens(t *testing.T) {
	for _, sc := range sweepScreens(t) {
		type frame struct {
			w, h int
			out  string
		}
		var frames []frame
		// Reference: every whole word the screen shows at the widest size, at every height.
		known := map[string]bool{}
		for h := 20; h <= 80; h += 5 {
			for w := 60; w <= 300; w += 10 {
				out := sc.render(w, h)
				frames = append(frames, frame{w, h, out})
				if w == 300 { // widest: nothing is cut there, at any height
					for _, wd := range plainWords(out) {
						known[wd] = true
					}
				}
			}
		}
		for _, f := range frames {
			for _, p := range sweepProblems(fmt.Sprintf("%s %dx%d", sc.name, f.w, f.h), f.out, f.w, f.h, known) {
				t.Error(p)
			}
		}
	}
}

// The sweep must be able to fail: a frame one column too wide, one row too
// tall, and a cut word are each reported.
func TestRenderSweepDetectsDeliberateOverflow(t *testing.T) {
	known := map[string]bool{"Thinking": true}
	w, h := 60, 20
	wide := strings.Repeat("x", w+1)
	tall := strings.Repeat("ok\n", h) + "ok"
	cut := "Thinki"
	for name, out := range map[string]string{"wide": wide, "tall": tall, "cut": cut} {
		if len(sweepProblems(name, out, w, h, known)) == 0 {
			t.Errorf("the sweep accepted a deliberately broken frame (%s)", name)
		}
	}
	if bad := sweepProblems("fine", "Thinking\nok", w, h, known); len(bad) != 0 {
		t.Errorf("the sweep rejected a fine frame: %v", bad)
	}
}

// markedTruncation: wd is the start of a known word and the frame shows an ellipsis.
func markedTruncation(out, wd string, known map[string]bool) bool {
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "...") && !strings.Contains(plain, "\u2026") {
		return false
	}
	for k := range known {
		if strings.HasPrefix(k, wd) {
			return true
		}
	}
	return false
}
