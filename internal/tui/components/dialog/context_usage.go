package dialog

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// ContextTab selects which view of the unified /context page is active.
type ContextTab int

const (
	ContextTabLoadout ContextTab = iota
	ContextTabUsage
)

func (m *loadoutDialogCmp) SetTab(tab ContextTab) {
	m.activeTab = tab
	m.usageDrillIdx = -1
	m.usageScroll = 0
}

func (m *loadoutDialogCmp) ActiveTab() ContextTab {
	return m.activeTab
}

func (m *loadoutDialogCmp) SetUsageReport(rep agent.ContextUsageReport) {
	m.usageReport = rep
	m.usageHasReport = true
	m.usageSelected = 0
	m.usageDrillIdx = -1
	m.usageScroll = 0
}

func (m *loadoutDialogCmp) updateUsageKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab":
		m.activeTab = ContextTabLoadout
		m.usageDrillIdx = -1
		return m, nil
	case "esc":
		if m.usageDrillIdx >= 0 {
			m.usageDrillIdx = -1
			m.usageScroll = 0
			return m, nil
		}
		return m, util.CmdHandler(CloseLoadoutDialogMsg{})
	case "up", "k":
		if m.usageDrillIdx >= 0 {
			if m.usageScroll > 0 {
				m.usageScroll--
			}
		} else {
			if m.usageSelected > 0 {
				m.usageSelected--
			} else if m.usageScroll > 0 {
				m.usageScroll--
			}
		}
		return m, nil
	case "down", "j":
		if m.usageDrillIdx >= 0 {
			m.usageScroll++
		} else {
			if m.usageSelected < len(m.usageReport.Categories)-1 {
				m.usageSelected++
			} else {
				m.usageScroll++
			}
		}
		return m, nil
	case "pgup", "b":
		m.usageScroll = max(0, m.usageScroll-8)
		return m, nil
	case "pgdown", "f":
		m.usageScroll += 8
		return m, nil
	case "enter":
		if m.usageDrillIdx < 0 && m.usageSelected >= 0 && m.usageSelected < len(m.usageReport.Categories) {
			m.usageDrillIdx = m.usageSelected
			m.usageScroll = 0
		}
		return m, nil
	}
	return m, nil
}

func usageColorForKey(t theme.Theme, key string) lipgloss.AdaptiveColor {
	switch key {
	case "primary":
		return t.Primary()
	case "secondary":
		return t.Secondary()
	case "accent":
		return t.Accent()
	case "info":
		return t.Info()
	case "warning":
		return t.Warning()
	case "error":
		return t.Error()
	case "success":
		return t.Success()
	default:
		return t.TextMuted()
	}
}

func (m *loadoutDialogCmp) renderUsageView() string {
	t := theme.CurrentTheme()
	base := styles.BaseStyle()
	ascii := lipgloss.ColorProfile() == termenv.Ascii

	w := m.termWidth - 6
	if w < 64 {
		w = 64
	}
	if w > 180 {
		w = 180
	}
	// Rows inside the border and padding, taken from the real terminal: a floor
	// here drew a box taller than a short window and cut its own header off.
	maxH := 22
	if m.termHeight > 0 {
		maxH = m.termHeight - 4 - FooterExtraRows()
	}

	fit := func(s string) string {
		if lipgloss.Width(s) > w {
			return ansi.Truncate(s, w, "...")
		}
		return s
	}

	// wrap returns text under a label, continuation lines indented to the text,
	// one entry per screen line so that scrolling counts what is drawn.
	wrap := func(style lipgloss.Style, label, text string) []string {
		indent := lipgloss.Width(label)
		parts := strings.Split(ansi.Wrap(text, max(10, w-indent), ""), "\n")
		for i, part := range parts {
			if i == 0 {
				parts[i] = style.Render(label + part)
			} else {
				parts[i] = style.Render(strings.Repeat(" ", indent) + part)
			}
		}
		return parts
	}

	rep := m.usageReport
	// Fixed header (always stays visible even when body scrolls on short windows).
	tabBar := base.Foreground(t.Primary()).Bold(true).Render("[Usage]") +
		base.Foreground(t.TextMuted()).Render("  Loadout   (Tab switches view | Enter opens row | Esc closes)")
	var headLines []string
	headLines = append(headLines, fit(tabBar))

	if rep.WindowKnown {
		topLine := fmt.Sprintf("%s — ~%s / %s tokens (%.1f%%)",
			rep.ModelName, commaInt(rep.UsedTokens), commaInt(rep.Window), rep.UsedPercent)
		if rep.MeasuredInputTokens > 0 {
			topLine += fmt.Sprintf("  |  measured last: %s", commaInt(int(rep.MeasuredInputTokens)))
		}
		headLines = append(headLines, fit(base.Foreground(t.Text()).Bold(true).Render(topLine)))
	} else {
		headLines = append(headLines, fit(base.Foreground(t.Text()).Bold(true).Render(
			fmt.Sprintf("%s — ~%s tokens (window size unknown)", rep.ModelName, commaInt(rep.UsedTokens)))))
	}

	// Colored grid: 50 cells of 2% each, two full-width rows, with a legend.
	if rep.WindowKnown {
		headLines = append(headLines, renderUsageGrid(rep, t, ascii, w)...)
	}

	// Auto-compact line + last summary line.
	metaParts := []string{agent.SummaryLine(rep)}
	if rep.LastSummary != nil {
		mins := int(rep.Now.Sub(rep.LastSummary.At).Minutes())
		if mins < 0 {
			mins = 0
		}
		metaParts = append(metaParts, fmt.Sprintf("Summarized %d minutes ago, from %s to %s tokens",
			mins, commaInt(rep.LastSummary.FromTokens), commaInt(rep.LastSummary.ToTokens)))
	} else {
		metaParts = append(metaParts, "Last summary: not yet")
	}
	headLines = append(headLines, fit(base.Foreground(t.TextMuted()).Render(strings.Join(metaParts, "  |  "))))

	// Scrollable body: either drill-down or overview.
	var body []string
	if m.usageDrillIdx >= 0 && m.usageDrillIdx < len(rep.Categories) {
		cat := rep.Categories[m.usageDrillIdx]
		body = append(body, fit(base.Foreground(t.Primary()).Bold(true).Render(
			fmt.Sprintf("Details: %s (~%s tokens) — Esc to go back", cat.Name, commaInt(cat.Tokens)))))
		for _, part := range strings.Split(ansi.Wordwrap(agent.CategoryHelp(cat.ID)+" "+agent.TokenHint, w, ""), "\n") {
			body = append(body, base.Foreground(t.TextMuted()).Render(part))
		}
		body = append(body, "")
		// One layout for every details page: number, size, then the words. The
		// size comes first so a long name cannot push the columns apart.
		for i, p := range cat.Parts {
			text := p.Name
			if p.Detail != "" {
				text += " — " + p.Detail
			}
			label := fmt.Sprintf("  %2d. ~%7s tok  ", i+1, commaInt(p.Tokens))
			body = append(body, wrap(base.Foreground(t.Text()), label, text)...)
		}
	} else {
		// Category rows.
		body = append(body, fit(base.Foreground(t.Primary()).Bold(true).Render("Categories (Up/Down select, Enter for parts):")))
		for i, c := range rep.Categories {
			swatch := "■"
			if ascii {
				swatch = "#"
			}
			if c.ColorKey == "free" {
				swatch = "□"
				if ascii {
					swatch = "."
				}
			}
			col := usageColorForKey(t, c.ColorKey)
			prefix := "~"
			if c.ID == "not_explained" {
				prefix = ""
			}
			pctStr := ""
			if rep.WindowKnown {
				pctStr = fmt.Sprintf(" (%5.1f%%)", c.Percent)
			}
			drillHint := ""
			if len(c.Parts) > 0 {
				drillHint = fmt.Sprintf("  [%d parts]", len(c.Parts))
			}
			cursor := "  "
			if i == m.usageSelected {
				cursor = "> "
			}
			rowText := fmt.Sprintf("%s%s %-34s %s%7s%s%s", cursor, swatch, c.Name, prefix, commaInt(c.Tokens), pctStr, drillHint)
			if i == m.usageSelected {
				body = append(body, fit(base.Foreground(t.Primary()).Bold(true).Render(rowText)))
			} else {
				swatchStyled := lipgloss.NewStyle().Foreground(col).Render(swatch)
				rest := fmt.Sprintf(" %-34s %s%7s%s%s", c.Name, prefix, commaInt(c.Tokens), pctStr, drillHint)
				body = append(body, fit(cursor+swatchStyled+base.Foreground(t.Text()).Render(rest)))
			}
		}

		if rep.ToolsAvailable > 0 {
			body = append(body, "")
			body = append(body, fit(base.Foreground(t.TextMuted()).Render(agent.ToolsCostLine(rep))))
		}

		// Deferred tools apart (NOT in the sum).
		if rep.DeferredTokens > 0 {
			body = append(body, "")
			body = append(body, fit(base.Foreground(t.TextMuted()).Render(
				fmt.Sprintf("Deferred (not loaded yet, NOT in sum): ~%s tokens (%d built-in, %d MCP)",
					commaInt(rep.DeferredTokens), len(rep.DeferredBuiltIn), len(rep.DeferredMCP)))))
		}

		// "Who spends the most"
		body = append(body, "")
		body = append(body, fit(base.Foreground(t.Primary()).Bold(true).Render("Who spends the most:")))
		if len(rep.TopItems) == 0 {
			body = append(body, fit(base.Foreground(t.TextMuted()).Render("  No messages in this session yet.")))
		} else {
			for i, it := range rep.TopItems {
				label := fmt.Sprintf("  %2d. ~%7s tok  ", i+1, commaInt(it.Tokens))
				body = append(body, wrap(base.Foreground(t.Text()), label,
					fmt.Sprintf("%s, Q#%d: %s", it.Kind, it.QuestionNum, it.Label))...)
			}
		}

		if len(rep.RepeatedReads) > 0 {
			body = append(body, "")
			body = append(body, fit(base.Foreground(t.Warning()).Bold(true).Render("Files read more than once:")))
			for _, rr := range rep.RepeatedReads {
				body = append(body, wrap(base.Foreground(t.Text()), "  ",
					fmt.Sprintf("%s — %d reads (~%s repeat tokens)", rr.Path, rr.Count, commaInt(rr.RepeatTokens)))...)
			}
		}

		// Session totals, wrapped so no word is cut.
		body = append(body, "")
		for _, line := range agent.SessionLines(rep.SessionSpend) {
			for _, part := range strings.Split(ansi.Wordwrap(line, w, ""), "\n") {
				body = append(body, base.Foreground(t.Text()).Render(part))
			}
		}

		// Helpers apart.
		if len(rep.Helpers) > 0 {
			body = append(body, "")
			body = append(body, fit(base.Foreground(t.Primary()).Bold(true).Render("Helpers (apart from this window):")))
			for _, h := range rep.Helpers {
				body = append(body, fit(base.Foreground(t.Text()).Render(
					fmt.Sprintf("  %-20s model=%-22s ~%s tokens", h.Name, h.Model, commaInt(h.Tokens)))))
			}
		}

		// Advice (advice only, never switches anything).
		if len(rep.Advice) > 0 {
			body = append(body, "")
			for _, adv := range rep.Advice {
				body = append(body, wrap(base.Foreground(t.Warning()), "Advice: ", adv)...)
			}
		}
	}

	// Scroll body while keeping header fixed.
	// The blank line under the header and the scroll note take the other two.
	bodyBudget := max(1, maxH-len(headLines)-2)
	if m.usageScroll > len(body)-bodyBudget {
		m.usageScroll = max(0, len(body)-bodyBudget)
	}
	end := min(len(body), m.usageScroll+bodyBudget)
	visibleBody := body[m.usageScroll:end]

	footerNote := ""
	if len(body) > bodyBudget {
		footerNote = base.Foreground(t.TextMuted()).Render(
			fmt.Sprintf("showing %d-%d of %d lines (Up/Down/PgUp/PgDn to scroll)", m.usageScroll+1, end, len(body)))
	}

	all := append([]string{}, headLines...)
	all = append(all, "")
	all = append(all, visibleBody...)
	if footerNote != "" {
		all = append(all, footerNote)
	}

	return base.
		Width(w+4).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Primary()).
		Render(strings.Join(all, "\n"))
}

// The grid is usageGridRows rows of usageGridCols cells: 50 cells, 2% each.
const (
	usageGridRows = 2
	usageGridCols = 25
)

// renderUsageGrid draws the window as coloured cells across the whole width,
// then a legend saying which colour is which category.
func renderUsageGrid(rep agent.ContextUsageReport, t theme.Theme, ascii bool, width int) []string {
	const cells = usageGridRows * usageGridCols
	if rep.Window <= 0 || width < usageGridCols {
		return nil
	}
	full, empty := "■", "□"
	if ascii {
		full, empty = "#", "."
	}
	paint := func(col lipgloss.TerminalColor, s string) string {
		if ascii {
			return s
		}
		return lipgloss.NewStyle().Foreground(col).Render(s)
	}

	keys := make([]string, 0, cells) // colour key per filled cell
	var legend []string
	for _, c := range rep.Categories {
		if c.ID == "free_space" || c.Tokens <= 0 {
			continue
		}
		legend = append(legend, paint(usageColorForKey(t, c.ColorKey), full)+" "+c.Name)
		n := int(float64(c.Tokens) / float64(rep.Window) * cells)
		if n == 0 {
			n = 1
		}
		for ; n > 0 && len(keys) < cells; n-- {
			keys = append(keys, c.ColorKey)
		}
	}
	legend = append(legend, paint(t.TextMuted(), empty)+" Free space")

	cellW := width / usageGridCols
	draw := func(col lipgloss.TerminalColor, ch string) string {
		if cellW < 2 {
			return paint(col, ch)
		}
		return paint(col, strings.Repeat(ch, cellW-1)) + " "
	}
	var lines []string
	for row := 0; row < usageGridRows; row++ {
		var b strings.Builder
		for i := row * usageGridCols; i < (row+1)*usageGridCols; i++ {
			if i < len(keys) {
				b.WriteString(draw(usageColorForKey(t, keys[i]), full))
			} else {
				b.WriteString(draw(t.TextMuted(), empty))
			}
		}
		lines = append(lines, b.String())
	}

	line := ""
	for _, item := range append(legend, "each cell = 2%") {
		if line != "" && lipgloss.Width(line)+3+lipgloss.Width(item) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += "   "
		}
		line += item
	}
	return append(lines, line)
}
