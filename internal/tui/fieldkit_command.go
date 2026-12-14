package tui

// GORILLA (G6.3): /fieldkit (or /fk) shows what Fieldkit is, searches it, shows
// a manual page and runs a read-only tool, without a model.

import (
	"context"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/opencode-ai/opencode/internal/fieldkit"
	"github.com/opencode-ai/opencode/internal/helppages"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
)

// fieldkitPageMsg carries a finished page back to the screen.
type fieldkitPageMsg struct{ page helppages.Page }

// fieldkitPage builds the page for what was typed after /fieldkit. It may start
// fieldkit, so it runs off the screen's own loop.
func fieldkitPage(ctx context.Context, typed string) helppages.Page {
	words := strings.Fields(typed)
	_, lookErr := exec.LookPath("fieldkit")
	switch {
	case len(words) == 0:
		var areas []string
		tools := 0
		if hs, err := fieldkit.Harnesses(); err == nil {
			for _, h := range hs {
				areas = append(areas, h.Title)
				tools += h.Tools
			}
		}
		return helppages.FieldkitHome(lookErr == nil, areas, tools)
	case words[0] == "run" && len(words) == 2:
		out, err := agent.RunFieldkitReadOnly(ctx, words[1])
		if err != nil {
			out = err.Error()
		}
		return helppages.FieldkitText("Fieldkit run "+words[1], out)
	case words[0] == "help" && len(words) > 1:
		// G14.41: the page made from the embedded catalogue comes first, so it
		// works with no fieldkit on the machine and no model.
		if page, err := fieldkit.Man(strings.Join(words[1:], " ")); err == nil {
			return helppages.FieldkitText("Fieldkit: "+strings.Join(words[1:], " "), page)
		}
		if lookErr != nil {
			return helppages.FieldkitHome(false, nil, 0)
		}
		out, err := exec.CommandContext(ctx, "fieldkit", append([]string{"man"}, words[1:]...)...).CombinedOutput()
		text := string(out)
		if err != nil && text == "" {
			text = err.Error()
		}
		return helppages.FieldkitText("Fieldkit: "+strings.Join(words[1:], " "), text)
	}
	hits, err := fieldkit.Find(typed)
	var b strings.Builder
	switch {
	case err != nil:
		b.WriteString(err.Error())
	case len(hits) == 0:
		b.WriteString("Nothing matches. Try other everyday words, or /find.")
	default:
		for _, h := range hits {
			b.WriteString(h.Name + ": " + h.Summary + "\n")
			if h.Read != "" {
				b.WriteString("  more: " + h.Read + "\n")
			}
			b.WriteString("\n")
		}
	}
	return helppages.FieldkitText("Fieldkit: "+typed, b.String())
}

func fieldkitCommand(typed string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return fieldkitPageMsg{fieldkitPage(ctx, typed)}
	}
}

func (a *appModel) showFieldkitPage(p helppages.Page) {
	a.infoPage = dialog.NewInfoPageCmp(p)
	a.infoPage.SetSize(a.width, a.height)
	a.showInfoPage = true
}
