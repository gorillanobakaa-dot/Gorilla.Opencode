package dialog

// GORILLA OVERRIDE: the "your background agents just moved" screen.
//
// Switching the chat model silently re-points four other agents — the ones that
// name your sessions, compact your context, run sub-agents and do research. For
// a year that happened with no notice at all, then with a one-line status note
// that said how many moved but not where, and finally not at all for
// same-provider switches, which is how a user ended up on Claude Opus 4.6 while
// his research quietly ran on Gemini Flash.
//
// The rule is now simple — background agents always follow the coder — and the
// entire cost of that simplicity is paid here: the user is told exactly what
// moved, what it means for money and for quota, and can put it back with one
// key.
//
// Written for someone who cannot read the source, may be reading in a second
// language, and is paying for every token out of a household budget. Colour
// carries meaning and is layered ON TOP of words, never instead of them, so a
// colour-blind reader loses nothing.

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/x/ansi"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// CloseModelFollowDialogMsg closes the screen; Reverted says the user undid it.
type CloseModelFollowDialogMsg struct {
	Reverted bool
}

// ShowModelFollowDialogMsg opens it with the moves that just happened.
type ShowModelFollowDialogMsg struct {
	Moves []config.AgentModelMove
}

type ModelFollowDialogCmp struct {
	width, height int
	compact       bool
	moves         []config.AgentModelMove
	// scroll is the first body row shown when the box is taller than the screen.
	scroll int
}

func NewModelFollowDialogCmp(moves []config.AgentModelMove) ModelFollowDialogCmp {
	return ModelFollowDialogCmp{moves: moves}
}

func (m ModelFollowDialogCmp) Init() tea.Cmd { return nil }

func (m ModelFollowDialogCmp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
			if err := config.RevertAgentModels(m.moves); err != nil {
				return m, util.ReportError(err)
			}
			return m, util.CmdHandler(CloseModelFollowDialogMsg{Reverted: true})
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter", "esc", "q"))):
			return m, util.CmdHandler(CloseModelFollowDialogMsg{})
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			m.scroll--
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			m.scroll++
		case key.Matches(msg, key.NewBinding(key.WithKeys("pgup"))):
			m.scroll -= 5
		case key.Matches(msg, key.NewBinding(key.WithKeys("pgdown", " "))):
			m.scroll += 5
		case key.Matches(msg, key.NewBinding(key.WithKeys("home"))):
			m.scroll = 0
		case key.Matches(msg, key.NewBinding(key.WithKeys("end"))):
			m.scroll = 1 << 20
		}
		m.scroll = m.clampScroll(m.scroll)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.compact = m.height > 0 && m.height < 34
		m.scroll = m.clampScroll(m.scroll)
	}
	return m, nil
}

// whatEachAgentDoes is the plain-language job of each background agent. The
// agent NAMES ("summarizer", "title") are ours, not the user's, and mean
// nothing to someone who has not read the code.
var whatEachAgentDoes = map[config.AgentName]string{
	config.AgentTitle:      "names your chats in the sidebar",
	config.AgentSummarizer: "squashes the conversation when it gets too long",
	config.AgentTask:       "the small helpers the AI sends off to look things up",
	config.AgentResearch:   "the /research helpers — the deep digging",
}

// cheapWork is the set whose job does not benefit from an expensive model.
// Naming a chat on a reasoning model is money burnt for nothing.
var cheapWork = map[config.AgentName]bool{
	config.AgentTitle:      true,
	config.AgentSummarizer: true,
}

func (m ModelFollowDialogCmp) lines() []costLine {
	var out []costLine
	add := func(k costKind, f string, a ...any) {
		text := fmt.Sprintf(f, a...)
		if m.compact && text == "" {
			return
		}
		out = append(out, costLine{text, k})
	}
	if len(m.moves) == 0 {
		add(kindMuted, "Nothing moved.")
		return out
	}

	to := m.moves[0].To
	toModel, toKnown := models.SupportedModels[to]
	toName := string(to)
	if toKnown {
		toName = config.ModelLabel(toModel)
	}

	fromModel, fromKnown := models.SupportedModels[m.moves[0].From]
	// A model name with its provider is ONE unbreakable unit (see unit), and the
	// provider is said once when every move stays on it.
	labelOf := func(id models.ModelID) string {
		if mm, ok := models.SupportedModels[id]; ok {
			return config.ModelLabel(mm)
		}
		return string(id)
	}
	shared := ""
	for i, mv := range m.moves {
		_, pf := splitProvider(labelOf(mv.From))
		_, pt := splitProvider(labelOf(mv.To))
		if pf == "" || pf != pt || (i > 0 && pf != shared) {
			shared = ""
			break
		}
		shared = pf
	}
	nameOf := func(id models.ModelID) string {
		l := labelOf(id)
		if shared != "" {
			l, _ = splitProvider(l) // the provider is said once in the heading, so only the name is wanted here
		}
		return unit(l)
	}
	toShown := nameOf(to)

	add(kindDanger, "YOUR BACKGROUND HELPERS MOVED TOO.")
	// The cost verdict comes first, before any explanation.
	toIn, _ := toModel.Rates()
	fromIn, _ := fromModel.Rates()
	switch {
	case !toKnown || !fromKnown:
		add(kindMuted, "No published price for one of these models, so there is no before-and-after figure to show you.")
	case toIn == 0 && fromIn == 0:
		add(kindQuota, "Not more MONEY: neither model bills per token. Your «QUOTA» goes faster, because the new model does all of it now.")
	case fromIn == 0:
		add(kindMoney, "These jobs used to cost nothing per token. Now %s per 1M in: a NEW bill.", amount(toIn))
	case toIn == 0:
		add(kindMeasured, "These jobs got CHEAPER: %s per 1M in -> no per-token rate.", amount(fromIn))
	default:
		ratio := toIn / fromIn
		add(kindMoney, "Per million words in: %s  ->  %s", amount(fromIn), amount(toIn))
		switch {
		case ratio >= 1.1:
			add(kindDanger, "Background jobs now cost about «%.0f times» what they did.", ratio)
		case ratio <= 0.9:
			add(kindMeasured, "Background jobs now cost about %.0f%% of what they did.", ratio*100)
		default:
			add(kindMuted, "Roughly the same price as before.")
		}
	}
	add(kindMuted, "")

	add(kindHeader, "WHAT MOVED")
	if shared != "" {
		add(kindMuted, "all on %s", unit(shared))
	}
	jobShort := map[config.AgentName]string{
		config.AgentTitle: "chat names", config.AgentSummarizer: "squashing",
		config.AgentTask: "helpers", config.AgentResearch: "/research",
	}
	sameMove := true
	for _, mv := range m.moves[1:] {
		if mv.From != m.moves[0].From || mv.To != m.moves[0].To {
			sameMove = false
		}
	}
	if sameMove {
		add(kindMuted, "all %d jobs: %s -> %s", len(m.moves), nameOf(m.moves[0].From), toShown)
	} else {
		// One line per distinct move, roles that share it joined.
		type key struct{ f, t models.ModelID }
		var order []key
		jobs := map[key][]string{}
		for _, mv := range m.moves {
			k := key{mv.From, mv.To}
			if _, ok := jobs[k]; !ok {
				order = append(order, k)
			}
			j := jobShort[mv.Agent]
			if j == "" {
				j = string(mv.Agent)
			}
			jobs[k] = append(jobs[k], j)
		}
		for _, k := range order {
			add(kindMuted, "%s: %s -> %s", strings.Join(jobs[k], ", "), nameOf(k.f), nameOf(k.t))
		}
	}
	add(kindMuted, "")

	// Everything below is detail: it scrolls, the keys stay on screen.
	add(kindHeader, "WHAT EACH JOB DOES")
	for _, mv := range m.moves {
		job := whatEachAgentDoes[mv.Agent]
		if job == "" {
			job = string(mv.Agent)
		}
		kind := kindMeasured
		if cheapWork[mv.Agent] {
			kind = kindAssumed // this one is probably waste; say so below
		}
		add(kind, "%s", job)
	}
	add(kindMuted, "")

	// The separate-pool warning: a real, specific loss, not a generality.
	if fromKnown && toKnown {
		if bg, ok := config.BackgroundModelForProvider(fromModel.Provider); ok &&
			m.moves[0].From == bg && toModel.Provider == fromModel.Provider {
			add(kindQuota, "")
			add(kindQuota, "You have also LEFT A SEPARATE FREE ALLOWANCE.")
			add(kindMuted, "   %s is billed from its own pool, apart from the one %s draws on. Running background jobs there used two allowances instead of one. Now everything shares one.", unit(config.ModelLabel(fromModel)), unit(toName))
		}
	}

	// The waste that always applies when a naming job lands on a big model.
	var wasteful []string
	for _, mv := range m.moves {
		if cheapWork[mv.Agent] {
			wasteful = append(wasteful, whatEachAgentDoes[mv.Agent])
		}
	}
	if len(wasteful) > 0 && toKnown && toIn > 0 {
		add(kindAssumed, "")
		add(kindAssumed, "PROBABLY NOT WORTH IT for: %s.", strings.Join(wasteful, "; "))
		add(kindMuted, "   Those jobs do not get better on a stronger model. They are the amber rows above.")
	}

	add(kindMuted, "")
	add(kindHeader, "WHAT YOU GET")
	add(kindMeasured, "Your «/research» now runs on the model you actually picked.")
	add(kindMuted, "   That is the reason this happens automatically: research is the deep work, and it was silently being done by a weaker model.")

	add(kindMuted, "")
	add(kindQuota, "You can put ALL of it back exactly as it was. Nothing is lost.")
	return out
}

// reservedRows are the rows under the dialog that it must leave alone: the
// notification line (its own row), the status bar and the token meter.
const reservedRows = 3

// innerWidth is the text width inside the box.
func (m ModelFollowDialogCmp) innerWidth() int {
	w := 76
	if m.width > 0 && m.width-10 < w {
		w = m.width - 10
	}
	return maxInt(w, 20)
}

// wrapWords breaks text at spaces to at most width columns. A word longer than
// the width is split only as a last resort, and an «emphasis» span that the
// break cuts is closed and reopened so no marker leaks onto the screen.
func wrapWords(text string, width int) []string {
	indent := len(text) - len(strings.TrimLeft(text, " "))
	body := ansi.Wordwrap(text, width, "")
	body = ansi.Hardwrap(body, width, true)
	lines := strings.Split(body, "\n")
	open := false
	for i, l := range lines {
		if i > 0 && indent > 0 && !strings.HasPrefix(l, " ") {
			l = strings.Repeat(" ", indent) + l
		}
		if open {
			l = "«" + l
		}
		open = strings.Count(l, "«") > strings.Count(l, "»")
		if open {
			l += "»"
		}
		lines[i] = strings.TrimRight(restoreUnits(l), " ")
	}
	return lines
}

// unit makes a name unbreakable: spaces and hyphens inside it become private
// placeholders that wrapWords cannot break at, and restoreUnits turns back.
func unit(s string) string {
	return strings.NewReplacer(" ", "\ue000", "-", "\ue001").Replace(s)
}

func restoreUnits(s string) string {
	return strings.NewReplacer("\ue000", " ", "\ue001", "-").Replace(s)
}

// splitProvider splits "GPT-6.3-Astra (ChatGPT sign-in)" into the name and the
// provider in the last parentheses; no parentheses gives an empty provider.
func splitProvider(label string) (name, prov string) {
	if strings.HasSuffix(label, ")") {
		if i := strings.LastIndex(label, " ("); i > 0 {
			return label[:i], label[i+2 : len(label)-1]
		}
	}
	return label, ""
}

type styledRow struct {
	text string
	kind costKind
}

// rows wraps every line; the first line (the title) is returned apart because
// it never scrolls.
func (m ModelFollowDialogCmp) rows() (title, body []styledRow) {
	w := m.innerWidth() - 2
	for i, l := range m.lines() {
		var dst *[]styledRow
		if i == 0 {
			dst = &title
		} else {
			dst = &body
		}
		if l.kind == kindHeader || l.text == "" {
			*dst = append(*dst, styledRow{l.text, l.kind})
			continue
		}
		for _, w := range wrapWords(l.text, w) {
			*dst = append(*dst, styledRow{w, l.kind})
		}
	}
	return title, body
}

// visibleBody is how many body rows fit: the screen height, less what the
// notification, status bar and meter use, less the box's own border (2),
// padding (2), the title, the hint row with its gap (2) and the scroll mark (1).
func (m ModelFollowDialogCmp) visibleBody(titleRows, bodyRows int) int {
	if m.height <= 0 {
		return bodyRows
	}
	avail := m.height - reservedRows - 4 - titleRows - 2
	if bodyRows <= avail {
		return bodyRows
	}
	return maxInt(1, avail-1)
}

func (m ModelFollowDialogCmp) clampScroll(s int) int {
	t, b := m.rows()
	hi := len(b) - m.visibleBody(len(t), len(b))
	if s > hi {
		s = hi
	}
	if s < 0 {
		s = 0
	}
	return s
}

func (m ModelFollowDialogCmp) View() string {
	t := theme.CurrentTheme()
	base := styles.BaseStyle()
	maxWidth := m.innerWidth()

	title, body := m.rows()
	vis := m.visibleBody(len(title), len(body))
	first := m.clampScroll(m.scroll)
	shown := body[first : first+vis]

	render := func(r styledRow) string {
		st := base.Width(maxWidth).Padding(0, 1)
		text := r.text
		switch r.kind {
		case kindHeader:
			st = st.Foreground(t.TextMuted())
			// Sized, not typed — see the note in research.go's renderCost and
			// internal/tui/styles/ascii.go.
			text = styles.RuleLabel(text, maxInt(8, maxWidth-2))
		case kindMoney, kindDanger:
			st = st.Foreground(t.Error()).Bold(true)
		case kindQuota, kindAssumed:
			st = st.Foreground(t.Warning())
		case kindMeasured:
			st = st.Foreground(t.Success())
		case kindPublished:
			st = st.Foreground(t.Info())
		default:
			st = st.Foreground(t.TextMuted())
		}
		return st.Render(emphasise(text, t))
	}

	var rows []string
	for _, r := range title {
		rows = append(rows, render(r))
	}
	for _, r := range shown {
		rows = append(rows, render(r))
	}
	hint := "enter: keep it   r: put it back   esc: keep it"
	if vis < len(body) {
		mark := fmt.Sprintf("more: up/down scroll (%d-%d of %d)", first+1, first+vis, len(body))
		rows = append(rows, base.Width(maxWidth).Padding(0, 1).Foreground(t.Warning()).Render(mark))
		if maxWidth < 60 {
			hint = "enter keep   r put back   esc keep"
		}
	}
	rows = append(rows, base.Width(maxWidth).Padding(1, 1, 0, 1).Foreground(t.TextMuted()).Render(hint))

	return base.Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderBackground(styles.PanelBackground()).
		BorderForeground(t.TextMuted()).
		Width(maxWidth + 4).
		Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

func (m ModelFollowDialogCmp) BindingKeys() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "keep it")),
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "put it back")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "keep it")),
	}
}
