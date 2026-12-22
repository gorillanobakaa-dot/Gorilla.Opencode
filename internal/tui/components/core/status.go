package core

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/lsp"
	"github.com/opencode-ai/opencode/internal/lsp/protocol"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/pubsub"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

type StatusCmp interface {
	tea.Model
	// InfoBudget reports how many columns a status message survives here. The
	// app asks before showing one, because a notice that does not fit must also
	// be printed into the transcript rather than silently cut in half.
	DismissError() StatusCmp
	InfoBudget() int
}

type statusCmp struct {
	info       util.InfoMsg
	width      int
	messageTTL time.Duration
	lspClients map[string]*lsp.Client
	session    session.Session
	// liveHelperCost is what the helpers of a run IN FLIGHT have spent so far.
	//
	// GORILLA FIX (2026-08-23): the footer reads session.Cost, which is ONE
	// row. Helper turns credit the helper's own session and are only rolled
	// into the parent when the research tool returns, so during a seventeen
	// minute run this footer read "$0.01" against a measured $6.70 sitting in
	// eighteen sibling rows. The money was never lost; it was arriving after
	// the last moment anyone could act on it.
	//
	// Carried separately rather than added into session.Cost, because the
	// rollup DOES land at the end and adding it here too would then count the
	// same run twice.
	liveHelperCost float64
	// GORILLA OVERRIDE: show the "cost is an estimate" note once per run.
	costNoticeShown bool
	// costWarnStep is the last multiple of config CostWarnUSD already announced
	// for the session on screen, so each step is said once (see costWarning).
	costWarnStep int
	// GORILLA FIX (2026-08-18): msgSeq is the generation of the message
	// currently shown. Every message increments it and arms a clear stamped with
	// it; a clear only fires if its stamp still matches. Without this, each
	// message armed an independent 10s timer with no way to invalidate an older
	// one, so message A's timer would wipe message B early — the reported "footer
	// messages vanish quite fast these days", worst in a burst where the last
	// message could be cleared almost immediately by the first message's timer.
	msgSeq int
	// repeats counts identical messages in a row; the bar shows it once.
	repeats int
}

// truncateStatusMsg fits a status/error message into width terminal COLUMNS.
//
// GORILLA FIX: this was inline as `msg[:infoWidth]` — a BYTE offset applied
// against a COLUMN budget. The two agree only for pure ASCII, so any multi-byte
// rune straddling the cut was sawn in half and emitted as invalid UTF-8. The
// provider errors that land here now routinely carry "—" and "⟨⟩" (3 bytes
// each), which took the odds of cutting mid-rune from remote to routine. len()
// was wrong in the same direction: it overstated the length of any non-ASCII
// message and truncated ones that would have fitted.
//
// ansi.Truncate measures display width and never splits a rune — the same tool
// clampToWidth in tui.go already uses for this exact job.
//
// Extracted from View() so the behaviour can actually be tested: asserting that
// ansi.Truncate is rune-safe proves nothing about whether this file calls it.
// errorMessageTTL is how long an error stays in the status bar.
//
// Deliberately longer than messageTTL (10s): errors carry a model name, an HTTP
// status, an explanation and a command to run. Measured at ~150 characters for a
// provider entitlement failure — reading that, deciding, and typing /models does
// not fit in ten seconds.
const errorMessageTTL = 40 * time.Second

// shownMessage is the toast as drawn: the repeat count and, on an error, how
// to close it come first so truncation cannot cut them off.
func (m statusCmp) shownMessage() string {
	msg := m.info.Msg
	// G7.5a: a notice with several lines is one line per fact in the transcript;
	// the one-row bar shows the first and says how many more there are.
	if first, rest, ok := strings.Cut(msg, "\n"); ok {
		msg = fmt.Sprintf("%s (+%d more, see above)", first, strings.Count(rest, "\n")+1)
	}
	if m.info.Type == util.InfoTypeError {
		msg = "(esc closes) " + msg
	}
	if m.repeats > 1 {
		msg = fmt.Sprintf("(x%d) %s", m.repeats, msg)
	}
	return msg
}

// isDecoration reports a rune that only decorates a toast: emoji and pictograph
// symbols (category So and the emoji blocks), variation selectors, joiners and
// the keycap mark. Letters, digits and punctuation are never decoration.
func isDecoration(r rune) bool {
	switch {
	case r == 0x200D || r == 0x20E3 || (r >= 0xFE00 && r <= 0xFE0F):
		return true
	case r >= 0x1F000 && r <= 0x1FAFF:
		return true
	}
	return unicode.Is(unicode.So, r)
}

// plainToast makes a message one line and takes the emoji frame off both ends
// ("⚠️ text ⚠️" becomes "text"). Emoji inside the sentence are left alone.
func plainToast(msg string) string {
	msg = strings.Join(strings.Fields(msg), " ")
	trim := func(r rune) bool { return isDecoration(r) || unicode.IsSpace(r) }
	if plain := strings.TrimFunc(msg, trim); plain != "" {
		return plain
	}
	return msg
}

// DismissError closes an error that is still on the bar.
func (m statusCmp) DismissError() StatusCmp {
	if m.info.Type == util.InfoTypeError {
		m.info = util.InfoMsg{}
		m.msgSeq++
	}
	return m
}

func truncateStatusMsg(msg string, width int) string {
	if width <= 0 {
		return msg
	}
	return ansi.Truncate(msg, width, "...")
}

// statusMsgMaxRows caps how tall a long status message may make the footer.
const statusMsgMaxRows = 4

// wrapStatusMsg wraps msg to width columns on word boundaries, at most
// statusMsgMaxRows rows; only text past the last row is cut, with "...".
func wrapStatusMsg(msg string, width int) string {
	if width <= 0 {
		return msg
	}
	lines := strings.Split(ansi.Wrap(msg, width, " "), "\n")
	if len(lines) > statusMsgMaxRows {
		lines = lines[:statusMsgMaxRows]
		lines[statusMsgMaxRows-1] = ansi.Truncate(lines[statusMsgMaxRows-1], width-3, "") + "..."
	}
	return strings.Join(lines, "\n")
}

// fitPath shortens a path to width columns with an ellipsis in the middle, so
// the drive and the last folder (the two parts a person recognises) both
// survive. It never wraps and never returns more than width columns.
func fitPath(p string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(p) <= width {
		return p
	}
	if width <= 3 {
		return ansi.Truncate(p, width, "")
	}
	rs := []rune(p)
	keepHead := (width - 3) / 3
	keepTail := width - 3 - keepHead
	for keepTail > 0 {
		cand := string(rs[:min(keepHead, len(rs))]) + "..." + string(rs[max(0, len(rs)-keepTail):])
		if ansi.StringWidth(cand) <= width {
			return cand
		}
		keepTail--
	}
	return ansi.Truncate(p, width, "")
}

// clearMessageCmd clears the status message after ttl elapses — but only if it
// is still the message shown, via the seq stamp checked in the handler.
func (m statusCmp) clearMessageCmd(ttl time.Duration, seq int) tea.Cmd {
	return tea.Tick(ttl, func(time.Time) tea.Msg {
		return util.ClearStatusMsg{Seq: seq}
	})
}

func (m statusCmp) Init() tea.Cmd {
	return nil
}

func (m statusCmp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case chat.SessionSelectedMsg:
		if msg.ID != m.session.ID {
			m.costWarnStep = 0
		}
		m.session = msg
	case chat.SessionClearedMsg:
		m.session = session.Session{}
		m.costWarnStep = 0
	case pubsub.Event[session.Session]:
		if msg.Type == pubsub.UpdatedEvent {
			if m.session.ID == msg.Payload.ID {
				m.session = msg.Payload
			}
		}
		// GORILLA (2026-10-21): past each multiple of costWarnUSD, say so loudly,
		// once per step, with the reason and what to do about it. A warning
		// takes the place of the one-time estimate note below.
		if warn, step := costWarning(m.session, m.session.Cost+m.liveHelperCost, costWarnUSD(), m.costWarnStep); warn != "" {
			m.costWarnStep = step
			m.costNoticeShown = true
			return m, util.CmdHandler(util.InfoMsg{Type: util.InfoTypeWarn, Msg: warn, TTL: errorMessageTTL})
		}
		// GORILLA OVERRIDE: the first time a session shows a non-zero
		// cost, remind the user (once) that it's only an estimate — on
		// a free or flat-rate tier the real bill is $0.
		if !m.costNoticeShown && m.session.Cost > 0 {
			m.costNoticeShown = true
			return m, util.CmdHandler(util.InfoMsg{
				Type: util.InfoTypeInfo,
				Msg:  "That cost is what these calls cost at API prices (dated price table) — on a free or flat-rate tier your real bill is $0, genius.",
				TTL:  10 * time.Second,
			})
		}
	case LiveHelperCostMsg:
		m.liveHelperCost = float64(msg)
	case util.InfoMsg:
		msg.Msg = plainToast(msg.Msg) // one line, no emoji frame
		if msg.Msg == m.info.Msg && msg.Type == m.info.Type {
			m.repeats++
		} else {
			m.repeats = 1
		}
		m.info = msg
		m.msgSeq++
		ttl := msg.TTL
		if ttl == 0 {
			ttl = m.messageTTL
			// GORILLA FIX: an error is not a toast. It was sharing the 10s
			// default with notices like "copied to clipboard", and a provider
			// failure is a ~150-character diagnosis you have to read, parse and
			// act on — reported 2026-08-05 as "flashes by so fast I barely had
			// time to read it; took two tries to screenshot".
			//
			// The transcript now keeps the full text permanently (see
			// FinishReasonError details), so this is only the notification. It
			// still has to be readable at a glance rather than a reflex test.
			if msg.Type == util.InfoTypeError {
				ttl = errorMessageTTL
			}
		}
		return m, m.clearMessageCmd(ttl, m.msgSeq)
	case util.ClearStatusMsg:
		// Only clear if no newer message has arrived since this clear was armed;
		// otherwise an older message's timer would wipe a newer one early.
		if msg.Seq == m.msgSeq {
			m.info = util.InfoMsg{}
		}
	}
	return m, nil
}

var helpWidget = ""

// getHelpWidget returns the help widget with current theme colors
func getHelpWidget() string {
	t := theme.CurrentTheme()
	helpText := "? help"

	return styles.Padded().
		Background(t.TextMuted()).
		Foreground(t.BackgroundDarker()).
		Render(helpText)
}

// formatTokensAndCost renders the two token facts that are NOT the same thing.
//
// GORILLA FIX (2026-08-23): they were sharing one label and one percentage.
//
// `context` is what is in the model's window RIGHT NOW, and is the only thing a
// context percentage may be computed from. `spent` is everything this
// conversation and its helpers have consumed, which is the true bill and was
// made visible on 2026-08-17 after a run burning 507,935 tokens across 17
// helper sessions displayed 44,688.
//
// Both are right and they were conflated: `spent` was being divided by the
// window, so a conversation holding 34.8K of a 250K window reported "169%" in
// red beside a header correctly reading "14%". Helper tokens were never in this
// model's window. Photographed on the owner's screen, both numbers at once.
//
// Third instance in one day of a TOTAL being used as a GAUGE. See
// A_Gauge_Is_Not_A_Total.
func formatTokensAndCost(context, spent, contextWindow int64, cost float64) string {
	// Format tokens in human-readable format (e.g., 110K, 1.2M)
	formattedTokens := humanTokens(context)

	// GORILLA OVERRIDE: the cost is a rough ESTIMATE computed from a
	// static, possibly-stale price table — it is NOT your actual bill.
	// On a free tier (e.g. Gemini's) or a flat-rate key (NVIDIA NIM) the
	// real cost is $0. Mark it so nobody mistakes it for money spent.
	var formattedCost string
	if cost > 0 {
		formattedCost = fmt.Sprintf("~$%.2f est", cost)
	} else {
		formattedCost = "$0.00"
	}

	// FROM OCCUPANCY, not from the spend. This was the line that printed
	// "⚠(169%)" in the footer while the header, computing the same thing from
	// the right field, read "14%".
	percentage := (float64(context) / float64(contextWindow)) * 100
	if percentage > 80 {
		// add the warning icon and percentage
		formattedTokens = fmt.Sprintf("%s(%d%%)", styles.WarningIcon, int(percentage))
	}

	out := fmt.Sprintf("Context: %s", formattedTokens)
	// Only when the helpers actually added something, so an ordinary chat keeps
	// the short footer it has always had.
	if spent > context {
		out += ", Spent: " + humanTokens(spent)
	}
	return out + ", Cost: " + formattedCost
}

// statusChrome is everything on the status line that is NOT the message: the
// help hint, the token/cost box, the helper count, the YOLO warning, the
// diagnostics and the model name. What is left over is the message's budget.
//
// GORILLA OVERRIDE (2026-08-21): extracted from View so the budget has ONE
// definition. The app needs to know, before rendering, whether a notice will be
// truncated here — that is what decides whether it is also printed into the
// transcript. Computing that with a second, parallel expression would be a
// guess that drifts the first time a widget is added to this line.
type statusChrome struct {
	tokens      string
	diagnostics string
	helpers     string
	yolo        string
	model       string
	// avail is the columns left for the message region.
	avail int
}

func (m statusCmp) chrome() statusChrome {
	t := theme.CurrentTheme()
	// A nil config is startup order, not corruption: the status bar can be
	// asked for its widths before Load() has run. It used to dereference
	// straight through and panic. There is nothing to name yet — render the
	// line without a model rather than take the app down over a label.
	var model models.Model
	if cfg := config.Get(); cfg != nil {
		model = models.SupportedModels[cfg.Agents[config.AgentCoder].Model]
	}

	c := statusChrome{model: m.model()}

	tokenInfoWidth := 0
	shortTokens := ""
	bareTokens := "" // the token box alone: the last thing to give way
	if m.session.ID != "" {
		// GORILLA FIX (2026-08-17): count the helpers too. This read
		// m.session.PromptTokens + CompletionTokens, which is the CONVERSATION
		// alone — a run that burned 507,935 tokens across 17 helper sessions
		// displayed 44,688 and the owner had to total the database by hand to
		// discover it. TotalTokens() falls back to the same two fields when no
		// helpers exist, so an ordinary chat is unaffected.
		totalTokens := m.session.TotalTokens()
		// THE GAUGE READS OCCUPANCY. totalTokens includes the helpers, which
		// were never in this model's window; dividing it by the window is what
		// printed "169%" beside a header saying 14%.
		contextTokens := m.session.PromptTokens + m.session.CompletionTokens
		spend := m.session.Cost + m.liveHelperCost
		tokens := formatTokensAndCost(contextTokens, totalTokens, model.ContextWindow, spend)
		tokensStyle := styles.Padded().
			Background(t.Text()).
			Foreground(t.BackgroundSecondary())
		percentage := (float64(contextTokens) / float64(model.ContextWindow)) * 100
		if percentage > 80 {
			tokensStyle = tokensStyle.Background(t.Warning())
		}
		// Past the cost threshold the chip stays red until the session ends:
		// the warning message scrolls away, the colour does not.
		if overCostThreshold(spend, costWarnUSD()) {
			tokensStyle = tokensStyle.Background(t.Error()).Foreground(t.Background())
		}
		// The "why" (re-reading share, last call, unpriced calls) goes first
		// when the line is short: see the narrow-terminal block below.
		if f := paidForecast(m.session, model, contextTokens, time.Now()); f != "" {
			tokens += " | " + f
		}
		short := tokens
		if d := costDetail(m.session); d != "" {
			tokens += " (" + d + ")"
		}
		// GORILLA (2026-10-24): how fast the newest call was. On a local
		// model this, not dollars, is the cost the person feels. Its own
		// chip, white on bright red, so it reads on dark and white terminals
		// alike; kept on narrow screens too, where the cost detail goes.
		speed := ""
		// GORILLA (2026-12-17): while the model streams, the chip is the live
		// running count (about four updates a second); at the end it becomes
		// the measured summary.
		if s, ok := agent.LiveSpeed(m.session.ID); ok {
			speed = styles.Padded().Background(styles.SpeedBg).
				Foreground(lipgloss.Color("#FFFFFF")).Render(s.LiveSummary())
		} else if s, ok := agent.LastSpeed(m.session.ID); ok {
			speed = styles.Padded().Background(styles.SpeedBg).
				Foreground(lipgloss.Color("#FFFFFF")).Render(s.Summary())
		}
		tokenInfoWidth = lipgloss.Width(tokens) + 2 + lipgloss.Width(speed)
		c.tokens = tokensStyle.Render(tokens) + speed
		shortTokens = tokensStyle.Render(short) + speed
		bareTokens = tokensStyle.Render(short)
	}

	// GORILLA OVERRIDE (2026-10-28, owner): the mode chip (AUTO, EDITS, PLAN)
	// and this chip sit on the same red as the empty bar, in bold white, so the
	// bar is one red piece up to the model name. On the MacBook Air the theme's
	// colours drew "AUTO - approving without asking" black on black: the one
	// warning that must stay readable was invisible.
	c.diagnostics = styles.Padded().
		Background(styles.SpeedBg).
		Foreground(lipgloss.Color("#FFFFFF")).
		Render(m.projectDiagnostics())

	// GORILLA OVERRIDE: live helper-agent count, session spawn telemetry, and
	// persistent Gorilla Nuclear Option confirmation. Transparency — the user
	// always sees whether solo/nuclear mode is active and how many sub-agents
	// are running or were spawned in this session.
	helpersWidth := 0
	sessionStats := agent.SessionAgentTelemetry(m.session.ID)
	if config.MaxSubAgents() == config.SubAgentsNuclear {
		c.helpers = styles.Padded().
			Background(styles.SpeedBg).
			Foreground(lipgloss.Color("#FFFFFF")).
			Render("SOLO (0 helpers)")
		helpersWidth = lipgloss.Width(c.helpers)
	} else if n := agent.ActiveSubAgentCount(); n > 0 {
		label := fmt.Sprintf("🦍 %d helper(s) | /tasks", n)
		if sessionStats.TotalSpawned > n {
			label = fmt.Sprintf("🦍 %d active (%d spawned) | /tasks", n, sessionStats.TotalSpawned)
		}
		c.helpers = styles.Padded().
			Background(t.Warning()).
			Foreground(t.Background()).
			Render(label)
		helpersWidth = lipgloss.Width(c.helpers)
	} else if sessionStats.TotalSpawned > 0 {
		c.helpers = styles.Padded().
			Background(t.BackgroundSecondary()).
			Foreground(t.TextMuted()).
			Render(fmt.Sprintf("agents: %d spawned | /tasks", sessionStats.TotalSpawned))
		helpersWidth = lipgloss.Width(c.helpers)
	}

	// GORILLA OVERRIDE: while YOLO is on, say so on every single frame. It
	// switches off the prompt that stands between an agent and the user's
	// files, so it must never be something you can forget you enabled — the
	// same reasoning as the helper count beside it, one step louder.
	// GORILLA OVERRIDE (2026-10-11): the standing mode too (/mode, Shift+Tab):
	// anything other than "ask" is a standing grant, so it stays on screen.
	yoloWidth := 0
	switch permission.EffectiveMode(m.session.ID) {
	case config.PermissionAuto:
		c.yolo = styles.Padded().
			Background(styles.SpeedBg).
			Foreground(lipgloss.Color("#FFFFFF")).
			// ASCII on purpose: the radiation sign is double-width in a
			// Windows console and pushed this chip off the end of the line.
			Render("AUTO - approving without asking")
	case config.PermissionAcceptEdits:
		c.yolo = styles.Padded().
			Background(styles.SpeedBg).
			Foreground(lipgloss.Color("#FFFFFF")).
			Render("EDITS auto-approved")
	case config.PermissionPlan:
		c.yolo = styles.Padded().
			Background(styles.SpeedBg).
			Foreground(lipgloss.Color("#FFFFFF")).
			Render("PLAN — read-only")
	default:
		c.yolo = ""
	}
	yoloWidth = lipgloss.Width(c.yolo)

	// GORILLA FIX (2026-10-19): the help chip was subtracted as helpWidget, a
	// package variable that is never set, so its 13 columns were counted as free.
	helpW := lipgloss.Width(getHelpWidget())
	c.avail = max(0, m.width-helpW-lipgloss.Width(c.model)-lipgloss.Width(c.diagnostics)-tokenInfoWidth-helpersWidth-yoloWidth)

	// GORILLA FIX (2026-10-19): a narrow terminal (80x24, the default on the
	// owner's 11-inch MacBook Air) left the message 1 column: "/mode" printed
	// "P". The chips that only repeat a state give way first: the mode chip keeps
	// its word, an empty diagnostics chip goes. What the AI may do stays on screen.
	if c.avail-infoPadding < minStatusMsg {
		if shortTokens != "" {
			c.tokens = shortTokens
			tokenInfoWidth = lipgloss.Width(shortTokens)
		}
		switch permission.EffectiveMode(m.session.ID) {
		case config.PermissionAuto:
			c.yolo = styles.Padded().Background(styles.SpeedBg).Foreground(lipgloss.Color("#FFFFFF")).Render("AUTO")
		case config.PermissionAcceptEdits:
			c.yolo = styles.Padded().Background(styles.SpeedBg).Foreground(lipgloss.Color("#FFFFFF")).Render("EDITS")
		case config.PermissionPlan:
			c.yolo = styles.Padded().Background(styles.SpeedBg).Foreground(lipgloss.Color("#FFFFFF")).Render("PLAN")
		}
		if m.projectDiagnostics() == "No diagnostics" {
			c.diagnostics = ""
		}
		c.avail = max(0, m.width-helpW-lipgloss.Width(c.model)-lipgloss.Width(c.diagnostics)-tokenInfoWidth-helpersWidth-lipgloss.Width(c.yolo))
		// Still no room for the working folder: drop the speed chip (the token
		// box stays) rather than let the folder wrap down to nothing.
		if c.avail < minFolder && bareTokens != "" {
			c.tokens = bareTokens
			tokenInfoWidth = lipgloss.Width(bareTokens)
			c.avail = max(0, m.width-helpW-lipgloss.Width(c.model)-lipgloss.Width(c.diagnostics)-tokenInfoWidth-helpersWidth-lipgloss.Width(c.yolo))
		}
	}
	return c
}

// minStatusMsg is the fewest columns a status message may get before the chips
// beside it are shortened.
const minStatusMsg = 30

// minFolder is the fewest columns the working folder may get before the speed
// chip is dropped.
const minFolder = 12

// InfoBudget is how many COLUMNS a status message actually gets before
// truncateStatusMsg cuts it — the same number View passes to that function, not
// an estimate of it. Zero or less means "not measurable yet" (no WindowSizeMsg
// has arrived), which is also the case where View does not truncate at all.
func (m statusCmp) InfoBudget() int {
	return m.chrome().avail - infoPadding
}

// infoPadding is the margin View subtracts from the message region before
// truncating: the padded style's own two columns plus room for the "..."
// marker and the widths this line cannot predict (emoji that measure one column
// and draw two).
const infoPadding = 10

func (m statusCmp) View() string {
	c := m.chrome()

	// Initialize the help widget
	status := getHelpWidget()
	status += c.tokens
	extra := ""

	// GORILLA OVERRIDE (2026-10-28, owner): the empty middle of the bar was the
	// theme's near-black, a black gap between the red speed chip and the blue
	// model name. At rest it is now the same red, so the bar reads as one
	// piece; a message takes the space in a fixed high-contrast pair.
	if m.info.Msg != "" {
		infoStyle := styles.Padded().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(styles.StatusInfoBg).
			Width(c.avail)

		switch m.info.Type {
		case util.InfoTypeWarn:
			infoStyle = infoStyle.Foreground(lipgloss.Color("#000000")).Background(styles.StatusWarnBg)
		case util.InfoTypeError:
			infoStyle = infoStyle.Background(styles.StatusErrorBg)
		}

		full := m.shownMessage()
		msg := truncateStatusMsg(full, c.avail-infoPadding)
		status += infoStyle.MaxWidth(max(c.avail, 1)).Render(msg)
		if msg != full && m.width > 0 {
			// The footer grows so the whole message can be read: wrapped on
			// word boundaries, up to statusMsgMaxRows rows (owner 2026-12-18: the
			// one extra row still cut long messages short).
			extra = infoStyle.Width(m.width).MaxWidth(m.width).Render(wrapStatusMsg(full, m.width-4))
		}
	} else {
		status += styles.Padded().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(styles.SpeedBg).
			Width(c.avail).
			MaxWidth(max(c.avail, 1)).
			Render(fitPath(workingFolderLabel(), c.avail-2))
	}

	status += c.yolo
	status += c.helpers
	status += c.diagnostics
	status += c.model

	row := lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(1).
		Render(status)
	if extra != "" {
		return row + "\n" + extra
	}
	return row
}

func (m *statusCmp) projectDiagnostics() string {
	t := theme.CurrentTheme()

	// Check if any LSP server is still initializing
	initializing := false
	for _, client := range m.lspClients {
		if client.GetServerState() == lsp.StateStarting {
			initializing = true
			break
		}
	}

	// If any server is initializing, show that status
	if initializing {
		return lipgloss.NewStyle().
			Background(t.BackgroundDarker()).
			Foreground(t.Warning()).
			Render(fmt.Sprintf("%s Initializing LSP...", styles.SpinnerIcon))
	}

	errorDiagnostics := []protocol.Diagnostic{}
	warnDiagnostics := []protocol.Diagnostic{}
	hintDiagnostics := []protocol.Diagnostic{}
	infoDiagnostics := []protocol.Diagnostic{}
	for _, client := range m.lspClients {
		for _, d := range client.GetDiagnostics() {
			for _, diag := range d {
				switch diag.Severity {
				case protocol.SeverityError:
					errorDiagnostics = append(errorDiagnostics, diag)
				case protocol.SeverityWarning:
					warnDiagnostics = append(warnDiagnostics, diag)
				case protocol.SeverityHint:
					hintDiagnostics = append(hintDiagnostics, diag)
				case protocol.SeverityInformation:
					infoDiagnostics = append(infoDiagnostics, diag)
				}
			}
		}
	}

	if len(errorDiagnostics) == 0 && len(warnDiagnostics) == 0 && len(hintDiagnostics) == 0 && len(infoDiagnostics) == 0 {
		return "No diagnostics"
	}

	diagnostics := []string{}

	if len(errorDiagnostics) > 0 {
		errStr := lipgloss.NewStyle().
			Background(t.BackgroundDarker()).
			Foreground(t.Error()).
			Render(fmt.Sprintf("%s %d", styles.ErrorIcon, len(errorDiagnostics)))
		diagnostics = append(diagnostics, errStr)
	}
	if len(warnDiagnostics) > 0 {
		warnStr := lipgloss.NewStyle().
			Background(t.BackgroundDarker()).
			Foreground(t.Warning()).
			Render(fmt.Sprintf("%s %d", styles.WarningIcon, len(warnDiagnostics)))
		diagnostics = append(diagnostics, warnStr)
	}
	if len(hintDiagnostics) > 0 {
		hintStr := lipgloss.NewStyle().
			Background(t.BackgroundDarker()).
			Foreground(t.Text()).
			Render(fmt.Sprintf("%s %d", styles.HintIcon, len(hintDiagnostics)))
		diagnostics = append(diagnostics, hintStr)
	}
	if len(infoDiagnostics) > 0 {
		infoStr := lipgloss.NewStyle().
			Background(t.BackgroundDarker()).
			Foreground(t.Info()).
			Render(fmt.Sprintf("%s %d", styles.InfoIcon, len(infoDiagnostics)))
		diagnostics = append(diagnostics, infoStr)
	}

	return strings.Join(diagnostics, " ")
}

func (m statusCmp) availableFooterMsgWidth(diagnostics, tokenInfo string) int {
	tokensWidth := 0
	if m.session.ID != "" {
		tokensWidth = lipgloss.Width(tokenInfo) + 2
	}
	return max(0, m.width-lipgloss.Width(helpWidget)-lipgloss.Width(m.model())-lipgloss.Width(diagnostics)-tokensWidth)
}

func (m statusCmp) model() string {
	t := theme.CurrentTheme()

	cfg := config.Get()
	if cfg == nil {
		return "Unknown"
	}

	coder, ok := cfg.Agents[config.AgentCoder]
	if !ok {
		return "Unknown"
	}
	model := models.SupportedModels[coder.Model]

	return styles.Padded().
		Background(t.Secondary()).
		Foreground(t.Background()).
		Render(models.DisplayNameWithEffort(model, coder.ReasoningEffort))
}

func NewStatusCmp(lspClients map[string]*lsp.Client) StatusCmp {
	helpWidget = getHelpWidget()

	return &statusCmp{
		messageTTL: 10 * time.Second,
		lspClients: lspClients,
	}
}

// LiveHelperCostMsg carries the in-flight helper spend to the footer. Zero when
// no run is live, which is why the footer falls straight back to the session's
// own total the moment a run finishes and the rollup lands.
type LiveHelperCostMsg float64

// humanTokens renders a token count compactly. Extracted so the context figure
// and the spend figure cannot drift into two different formats.
func humanTokens(n int64) string {
	var s string
	switch {
	case n >= 1_000_000:
		s = fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		s = fmt.Sprintf("%.1fK", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
	s = strings.Replace(s, ".0K", "K", 1)
	return strings.Replace(s, ".0M", "M", 1)
}

// costWarnUSD is the configured warning step in dollars; 0 when off or before
// the configuration is loaded.
func costWarnUSD() float64 {
	if cfg := config.Get(); cfg != nil {
		return cfg.CostWarnUSD
	}
	return 0
}

// workingFolderLabel is the folder the agent works in, shown in the idle middle
// of the bar so a -p or -c run never leaves the user guessing where it is.
func workingFolderLabel() string {
	if cfg := config.Get(); cfg == nil {
		return ""
	}
	return config.WorkingDirectory()
}
