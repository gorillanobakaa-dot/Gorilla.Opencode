// GORILLA OVERRIDE: this file did not exist upstream.
//
// It prints the session's identity ONCE, into the terminal's own scrollback, the
// way agy and Gemini CLI announce themselves when they start.
//
// It exists because that information used to live in the right-hand sidebar, and
// the sidebar is not drawn when the conversation lives in the scrollback — so the
// program's name, its version and the folder it was pointed at simply vanished.
// Nothing was broken; there was nowhere left for them to be. Searching the frame
// for them, including at a smaller font, finds nothing, which is exactly what was
// reported.
//
// Printed rather than kept in the footer because it never changes. A fixed footer
// is expensive real estate redrawn on every keystroke, and an identity banner has
// no reason to be redrawn at all — printing it once puts it at the top of the
// session, where it is also copied out with everything else.
package chat

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/version"
	"github.com/opencode-ai/opencode/internal/wtprofile"
)

// BannerModelLabel and BannerModelSuffix make the printed model line say it
// is the model at the start, not the model now (G7.5a).
const (
	BannerModelLabel  = "start model "
	BannerModelSuffix = "  (a switch prints a new line; the footer shows the live one)"
)

// SessionBanner is the block printed at the start of a session: what this program
// is, which version, where it is pointed, and which model will answer.
//
// Returns "" when the width is unknown, for the same reason nothing else prints
// then: the terminal would wrap it at a width we did not choose, and printed
// output cannot be withdrawn.
func SessionBanner(width int) string {
	if width <= 0 {
		return ""
	}
	t := theme.CurrentTheme()
	name := lipgloss.NewStyle().Bold(true).Foreground(t.Primary())
	dim := lipgloss.NewStyle().Foreground(t.TextMuted())

	lines := []string{
		name.Render("Gorilla OpenCode") + dim.Render("  "+version.Version),
		dim.Render("https://github.com/gorillanobakaa-dot/Gorilla.Opencode"),
	}

	if cfg := config.Get(); cfg != nil {
		if cfg.WorkingDir != "" {
			lines = append(lines, dim.Render("folder  ")+lipgloss.NewStyle().Foreground(t.Text()).Render(cfg.WorkingDir))
		}
		if agent, ok := cfg.Agents[config.AgentCoder]; ok {
			label := string(agent.Model)
			if m, ok := models.SupportedModels[agent.Model]; ok && m.Name != "" {
				label = models.DisplayNameWithEffort(m, agent.ReasoningEffort)
			}
			// G7.5a: this block is printed once and cannot be redrawn, so it
			// must not read as the live model. Screenshot 081543 showed
			// "model Claude Sonnet 5.5" here while Gemini answered after a
			// switch. It names the START model; each switch prints its own
			// "Model set to ..." line below, and the footer shows the live one.
			lines = append(lines, dim.Render(BannerModelLabel)+lipgloss.NewStyle().Foreground(t.Text()).Render(label+dim.Render(BannerModelSuffix)))
		}
	}
	// One plain sentence about the thing that is genuinely new, because a user who
	// upgraded has no other way to discover it.
	lines = append(lines, "", dim.Render("This conversation is ordinary terminal output: scroll it, select it, copy it."))

	// Wrong Windows Terminal tab: the font is not the clear one.
	if hint := wtprofile.WrongProfileHint(os.Getenv); hint != "" {
		lines = append(lines, "")
		for _, l := range strings.Split(ansi.Wrap(hint, width, ""), "\n") {
			lines = append(lines, dim.Render(l))
		}
	}

	out := make([]string, 0, len(lines))
	for _, l := range lines {
		// G17.14: wrap whole words onto the next line, never cut one
		// ("(a switch prin" in a narrow window, owner test 2026-12-19).
		out = append(out, wrapToWidth(l, width))
	}
	return strings.Join(out, "\n")
}

// wrapToWidth breaks a styled line at spaces so no word is cut; a single word
// longer than the width (a long folder path) is the only thing broken mid-way.
func wrapToWidth(s string, width int) string {
	if lipgloss.Width(s) <= width {
		return s
	}
	return ansi.Wrap(s, width, "")
}
