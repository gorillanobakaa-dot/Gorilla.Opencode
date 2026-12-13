package dialog

// GORILLA (G6.2): "install now? y / n / never" for one missing helper.

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/arsenal"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

// installOfferArm: keys typed before the question could be read do not answer
// it, so a "y" typed into the prompt never installs anything.
const installOfferArm = time.Second

// InstallOffer is the open question. The zero value is closed.
type InstallOffer struct {
	Offer arsenal.Offer
	since time.Time
}

// OpenInstallOffer shows o from now.
func OpenInstallOffer(o arsenal.Offer, now time.Time) InstallOffer {
	return InstallOffer{Offer: o, since: now}
}

// Open reports whether a question is on screen.
func (d InstallOffer) Open() bool { return d.Offer.ID != "" }

// Key answers the question. install is true only for a deliberate y; closed
// says the question is gone.
func (d InstallOffer) Key(msg tea.KeyMsg, now time.Time) (next InstallOffer, install, closed bool) {
	armed := now.Sub(d.since) >= installOfferArm
	switch msg.String() {
	case "y", "Y":
		if armed {
			return InstallOffer{}, true, true
		}
	case "n", "N", "esc", "ctrl+c":
		return InstallOffer{}, false, true
	case "v", "V":
		if armed {
			_ = arsenal.SetNever(d.Offer.ID) // failing only means it is asked again
			return InstallOffer{}, false, true
		}
	}
	return d, false, false
}

// View renders the question, wrapped to width.
func (d InstallOffer) View(width int) string {
	t := theme.CurrentTheme()
	base := styles.BaseStyle()
	w := min(max(width-8, 30), 90)
	text := "Missing helper: " + d.Offer.Title + "\nIt gives: " + d.Offer.Gives +
		"\n\nInstall now with:\n  " + strings.Join(d.Offer.Commands, "\n  ") +
		"\n\n[y] yes, run it   [n] not now   [v] never ask for this one"
	return base.Padding(1, 2).Width(w + 4).
		Border(lipgloss.RoundedBorder()).BorderForeground(t.Primary()).
		Render(ansi.Wrap(text, w, ""))
}
