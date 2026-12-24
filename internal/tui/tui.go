package tui

import (
	"context"
	"errors"
	"fmt"
	"github.com/opencode-ai/opencode/internal/checkpoint"
	"github.com/opencode-ai/opencode/internal/words"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/arsenal"
	"github.com/opencode-ai/opencode/internal/auth"
	"github.com/opencode-ai/opencode/internal/commands"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/export"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/llm/cost"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/pubsub"
	"github.com/opencode-ai/opencode/internal/quota"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/components/core"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
	"github.com/opencode-ai/opencode/internal/tui/layout"
	"github.com/opencode-ai/opencode/internal/tui/page"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/tui/util"
	"github.com/opencode-ai/opencode/internal/usage"
)

type keyMap struct {
	Logs            key.Binding
	Quit            key.Binding
	Help            key.Binding
	SwitchSession   key.Binding
	Commands        key.Binding
	Filepicker      key.Binding
	Models          key.Binding
	SwitchTheme     key.Binding
	CycleMode       key.Binding
	ToggleSelection key.Binding
	CopyTranscript  key.Binding
	StepDetails     key.Binding
}

// ReopenProviderPortal reopens the every-launch provider picker from inside a
// session. Set by cmd at startup; nil in tests and in any build that does not
// wire it.
//
// GORILLA OVERRIDE: the escape hatch. The portal only ran at launch, so a
// provider that turned out not to work left the user stuck unless they knew to
// quit and relaunch — and the people this is built for are exactly the ones who
// do not know that. /connect, /login and /model between them can do the same
// job, but they are three commands and none of them is the screen the user was
// just shown.
//
// It is a hook rather than a direct call because internal/tui cannot import
// cmd: cmd imports this package.
var ReopenProviderPortal func() error

// ReopenConnectionPicker opens the connection profile picker from inside a
// session. Set by cmd at startup; nil in builds that do not wire it.
//
// GORILLA OVERRIDE (2026-08-20): the profile only offered itself on first run or
// on a two-rung mismatch, deliberately, so it does not nag. That leaves no way
// to reach it on purpose — and "my connection got worse and turns are failing"
// is exactly when someone wants it and has no reason to know it lives in
// /settings. Same hook shape as ReopenProviderPortal, and for the same reason:
// internal/tui cannot import cmd.
var ReopenConnectionPicker func() error

// ConnectionSwitchSummary reports what a profile change actually altered. Set by
// cmd, like ReopenConnectionPicker, because internal/tui cannot import cmd.
var ConnectionSwitchSummary = func() string { return "" }

// portalExec runs the provider portal while bubbletea has released the
// terminal. The portal is its own tea.Program and needs the screen to itself;
// tea.Exec is the same mechanism the editor already uses for $EDITOR.
type portalExec struct{ run func() error }

func (p portalExec) Run() error        { return p.run() }
func (portalExec) SetStdin(io.Reader)  {}
func (portalExec) SetStdout(io.Writer) {}
func (portalExec) SetStderr(io.Writer) {}

type startCompactSessionMsg struct{}

// helperHeartbeatMsg drives the "still alive" notice while helpers are working.
//
// GORILLA OVERRIDE (2026-08-17): a research lane went quiet for 23 minutes and
// came back with 19,118 tokens — it had been thinking the entire time. On a
// slow model over a slow link, a healthy run is indistinguishable from a hang:
// the screen simply stops. The owner's field experience is the extreme case of
// this — deployed, on a satellite uplink of a few KB/s, where everything looks
// broken and almost nothing is. So the program says so, out loud, on a timer.
//
// It only ticks while helpers are actually running, so it costs nothing at
// rest — the same rule the spinner now follows.
type helperHeartbeatMsg struct{}

// helperHeartbeatEvery is long enough not to nag and short enough that nobody
// concludes the program is dead. Silence on these models routinely runs to
// minutes; five would be too long, thirty seconds would be pestering.
const helperHeartbeatEvery = 90 * time.Second

func helperHeartbeatCmd() tea.Cmd {
	return tea.Tick(helperHeartbeatEvery, func(time.Time) tea.Msg { return helperHeartbeatMsg{} })
}

// helperHeartbeatLines rotate so the notice does not read as a stuck string —
// which would defeat the entire point of a liveness signal.
var helperHeartbeatLines = []string{
	"🦍 Still alive, bitch. %d helper(s) still working, longest %s. Nothing has crashed.",
	"🦍 Still working: %d helper(s) out, longest %s. A slow model looks EXACTLY like a hang. It is not one.",
	"🦍 Still here. %d helper(s), longest %s. /tasks to watch them or X to kill the lot.",
}

// austereHeartbeatLine is shown ONLY on the austere connection profile.
//
// GORILLA FIX (2026-08-23): it used to be a fourth entry in the rotation above,
// so it fired for everybody. The owner, on a fast line by his own explicit
// choice, was told "welcome to austere: slow model, SLOW LINE, quiet screen".
//
// That is the program stating a fact about the user's setup that the user had
// already contradicted in the settings. It is a small line and it is the same
// fault as a full green bar for an allowance that does not exist: confident,
// specific, and not true. A liveness notice exists to stop the user distrusting
// the screen, so a liveness notice that is wrong about them costs double.
//
// The line itself is good and stays, for the people it was written for: the
// satellite uplink where everything looks broken and almost nothing is.
const austereHeartbeatLine = "🦍 %d helper(s) grinding, longest %s. Welcome to austere: slow model, slow line, quiet screen, real work."

// heartbeatLines returns the rotation valid for the ACTIVE profile.
func heartbeatLines() []string {
	if config.CurrentConnProfile().ID == config.ProfileAustere {
		return append(append([]string(nil), helperHeartbeatLines...), austereHeartbeatLine)
	}
	return helperHeartbeatLines
}

const (
	quitKey = "q"
)

var keys = keyMap{
	Logs: key.NewBinding(
		key.WithKeys("ctrl+l"),
		key.WithHelp("ctrl+l", "logs"),
	),

	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
	// GORILLA FIX (2026-10-23): ctrl+? cannot be typed in macOS Terminal.app
	// (it is not an ASCII control code, and Cmd belongs to Terminal's menus), so
	// the owner on the MacBook Air had no way to open help. "?" on an empty
	// prompt (chat.ToggleHelpMsg, sent by the editor) works on every terminal
	// and is what the status bar shows; F1 is an alias; ctrl+? still works
	// where the terminal sends it.
	Help: key.NewBinding(
		key.WithKeys("f1", "ctrl+_", "ctrl+h"),
		key.WithHelp("? / f1", "toggle help (? on an empty prompt)"),
	),

	SwitchSession: key.NewBinding(
		key.WithKeys("ctrl+s"),
		key.WithHelp("ctrl+s", "switch session"),
	),

	Commands: key.NewBinding(
		key.WithKeys("ctrl+k"),
		key.WithHelp("ctrl+k", "commands"),
	),
	Filepicker: key.NewBinding(
		key.WithKeys("ctrl+f"),
		key.WithHelp("ctrl+f", "select files to upload"),
	),
	Models: key.NewBinding(
		key.WithKeys("ctrl+o"),
		key.WithHelp("ctrl+o", "model selection"),
	),
	StepDetails: key.NewBinding(
		key.WithKeys("ctrl+g"),
		key.WithHelp("ctrl+g", "toggle step details"),
	),

	SwitchTheme: key.NewBinding(
		key.WithKeys("ctrl+t"),
		key.WithHelp("ctrl+t", "switch theme"),
	),
	// GORILLA OVERRIDE (2026-10-11): Shift+Tab cycles the permission mode,
	// the key other coding agents use for the same thing. See /mode.
	CycleMode: key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("shift+tab", "permission mode"),
	),
	ToggleSelection: key.NewBinding(
		key.WithKeys("ctrl+y"),
		key.WithHelp("ctrl+y", "toggle selection mode"),
	),
	// GORILLA OVERRIDE (2026-09-01): Ctrl+A copies the conversation.
	//
	// On Windows this keystroke reaches the program rather than the
	// console, so the console can never answer it and the program has to.
	// Binding the key the user already presses costs nothing and is the
	// only way select-all can exist here at all. See copyTranscript.
	CopyTranscript: key.NewBinding(
		key.WithKeys("ctrl+a"),
		key.WithHelp("ctrl+a", "copy the whole conversation"),
	),
}

var helpEsc = key.NewBinding(
	key.WithKeys("?"),
	key.WithHelp("?", "toggle help"),
)

var returnKey = key.NewBinding(
	key.WithKeys("esc"),
	key.WithHelp("esc", "close"),
)

var logsKeyReturnKey = key.NewBinding(
	key.WithKeys("esc", "backspace", quitKey),
	key.WithHelp("esc/q", "go back"),
)

// isReturnKey: Esc closes whatever is open; on the logs page q and Backspace go
// back too. GORILLA FIX (2026-10-20): the second half read key.Matches(msg) with
// no binding, which is always false, so q and Backspace never left the logs
// page (found in a July cloud-session branch that never merged). The logs keys
// count ONLY on the logs page: Backspace while typing must never close a dialog.
func isReturnKey(msg tea.KeyMsg, onLogsPage bool) bool {
	return key.Matches(msg, returnKey) || (onLogsPage && key.Matches(msg, logsKeyReturnKey))
}

type appModel struct {
	width, height int
	// frames repairs the inline frame after the window is made narrower; see reflow.go.
	frames *frameTracker
	// GORILLA OVERRIDE: scrollback means the alternate screen is OFF, so the
	// conversation is printed into the terminal's own output and only the prompt is
	// drawn in place. Dialogs still need a whole screen, so they are shown by
	// entering the alternate screen briefly and leaving it again — see
	// anyOverlayOpen in overlay_state.go.
	scrollback bool
	// bannerShown keeps the identity banner to exactly one printing per session.
	bannerShown bool
	// quotaFractions is the last-seen remaining fraction per Antigravity quota
	// group, seeded by the session-start fetch. After each completed response
	// the tier check compares a fresh reading against these and announces any
	// banana-tier crossing — otherwise a session that burns through 50% in one
	// long tool loop crosses every threshold invisibly between /usage calls.
	quotaFractions  map[string]float64
	lastQuotaCheck  time.Time
	selectionMode   bool
	currentPage     page.PageID
	previousPage    page.PageID
	pages           map[page.PageID]tea.Model
	loadedPages     map[page.PageID]bool
	status          core.StatusCmp
	app             *app.App
	selectedSession session.Session

	showPermissions bool
	// permissionQueue holds requests raised while another prompt is on screen.
	// The dialog shows one at a time; see the pubsub case in Update.
	permissionQueue []permission.PermissionRequest
	permissions     dialog.PermissionDialogCmp

	showHelp bool
	help     dialog.HelpCmp

	showQuit bool
	quit     dialog.QuitDialog

	showSessionDialog bool
	sessionDialog     dialog.SessionDialog

	showCommandDialog bool
	commandDialog     dialog.CommandDialog
	// commandHelp is the /help and /commands plain-language reference.
	// GORILLA OVERRIDE.
	commandHelp dialog.CommandHelpDialog
	commands    []dialog.Command

	showModelDialog bool
	modelDialog     dialog.ModelDialog

	// GORILLA OVERRIDE: context loadout menu (/context)
	showLoadoutDialog bool
	loadoutDialog     dialog.LoadoutDialog

	// GORILLA OVERRIDE: live sub-agent monitor (/tasks)
	showTasksDialog bool
	tasksDialog     dialog.TasksDialog

	// GORILLA OVERRIDE: provider connection manager (/connect)
	showConnectDialog bool
	connectDialog     dialog.ConnectDialog

	// GORILLA OVERRIDE: /add-dir and /cd — workspace roots.
	showAddDirDialog   bool
	showCommandHelp    bool
	showStepDetails    bool
	stepDetailsContent string
	stepDetailsScroll  int
	// GORILLA OVERRIDE: /export now asks where to write and what to call it.
	showExportDialog bool
	// loginURL is the pending sign-in URL, shown as an overlay. GORILLA OVERRIDE.
	loginURL     string
	addDirDialog dialog.AddDirDialog
	exportDialog dialog.ExportDialog

	// GORILLA OVERRIDE: /prompts — view, edit, section-toggle the system prompts.
	showPromptsDialog bool
	promptsDialog     dialog.PromptsDialog

	// GORILLA OVERRIDE: /reset — scoped undo of configuration changes.
	showResetDialog bool
	resetDialog     dialog.ResetDialog

	// GORILLA OVERRIDE: /settings — every tunable option with its range and default.
	showSettingsDialog bool
	settingsDialog     dialog.SettingsDialog

	showInitDialog bool
	// offerGate keeps the start-up "Initialize Project" offer from taking keys
	// typed for the chat (init_offer.go).
	offerGate initOfferGate
	now       func() time.Time // nil = time.Now; tests set it

	// GORILLA OVERRIDE: /research mode chooser.
	researchDialog     dialog.ResearchDialogCmp
	showResearchDialog bool

	// GORILLA OVERRIDE: the "still alive" heartbeat while helpers run.
	heartbeatRunning bool
	heartbeatBeat    int

	// GORILLA OVERRIDE: /osint — the serious dossier gate and its capability page.
	osintDialog     dialog.OsintDialogCmp
	showOsintDialog bool
	osintPage       dialog.OsintPageCmp
	showOsintPage   bool
	// GORILLA (2026-10-10): /editor, /helpers and /hooks — the explanation
	// pages for editor mode, helper roles and lifecycle hooks. See
	// internal/helppages and infopage_route.go.
	infoPage     dialog.InfoPageCmp
	showInfoPage bool
	// GORILLA OVERRIDE (2026-08-19): /arsenal — the capability map. See
	// internal/arsenal.
	arsenalPage  dialog.ArsenalCmp
	installOffer dialog.InstallOffer
	showArsenal  bool
	// GORILLA OVERRIDE (2026-08-18): /sessions — the manager that can reach a
	// conversation you are no longer in: search it, revive it, export it, erase
	// it. Built for machines where the power cut ends the session, not the user.
	sessionsMgr     dialog.SessionsCmp
	showSessionsMgr bool

	// GORILLA OVERRIDE (2026-08-18): /osint --recover — the picker that turns a
	// run whose write-up died into the dossier it should have been.
	osintRecover     dialog.OsintRecoverCmp
	showOsintRecover bool

	// GORILLA OVERRIDE: "your background helpers moved too" — shown after a
	// model switch drags summarizer/task/title/research along, with a revert.
	modelFollowDialog     dialog.ModelFollowDialogCmp
	showModelFollowDialog bool
	initDialog            dialog.InitDialogCmp

	showFilepicker bool
	filepicker     dialog.FilepickerCmp

	showThemeDialog bool
	themeDialog     dialog.ThemeDialog

	showMultiArgumentsDialog bool
	multiArgumentsDialog     dialog.MultiArgumentsDialogCmp

	isCompacting      bool
	compactingMessage string
	compactAfterTurn  bool
	queuedCommands    []chat.SlashCommandMsg // waiting for the turn to end
	resentWarned      map[string]bool
	lastNotice        string // the last notice printed, to print it once
	lastNoticeAt      time.Time
	// startPrompt is the --start request: sent once, when the window has its size.
	startPrompt string
}

type compactStartErrMsg struct{ err error }

func (a appModel) Init() tea.Cmd {
	var cmds []tea.Cmd
	cmd := a.pages[a.currentPage].Init()
	a.loadedPages[a.currentPage] = true
	cmds = append(cmds, cmd)
	cmd = a.status.Init()
	cmds = append(cmds, cmd)
	cmd = a.quit.Init()
	cmds = append(cmds, cmd)
	cmd = a.help.Init()
	cmds = append(cmds, cmd)
	cmd = a.sessionDialog.Init()
	cmds = append(cmds, cmd)
	cmd = a.commandDialog.Init()
	cmds = append(cmds, cmd)
	cmd = a.modelDialog.Init()
	cmds = append(cmds, cmd)
	cmd = a.connectDialog.Init()
	cmds = append(cmds, cmd)
	cmd = a.initDialog.Init()
	cmds = append(cmds, cmd)
	cmd = a.filepicker.Init()
	cmds = append(cmds, cmd)
	cmd = a.themeDialog.Init()
	cmds = append(cmds, cmd)

	// GORILLA OVERRIDE (2026-08-19), guard 2 on AGENTS.md: SAY that project
	// instructions were loaded, and how many bytes of them.
	//
	// A file spliced into the model's instructions before the user has typed
	// anything is the one thing in this program that changes its behaviour
	// invisibly. Announcing it costs one line and turns "why is it doing
	// that?" into "because this repository told it to". The refusal case is
	// announced too, and more loudly, because a file that silently did not
	// load is indistinguishable from a file that is not there.
	// GORILLA OVERRIDE (2026-10-25): the configured model is unusable. The
	// picker opens on what this machine serves, with the reason, and nothing
	// is sent until a model is picked. See config/model_choice.go.
	if config.ModelChoicePending() {
		cmds = append(cmds, util.CmdHandler(dialog.OpenModelChoiceMsg{}))
	}
	cmds = append(cmds, func() tea.Msg {
		v := config.AutoLoadProjectInstructions(config.WorkingDirectory())
		switch {
		case v.Bytes == 0:
			return nil
		case v.Loaded:
			return util.InfoMsg{
				Type: util.InfoTypeInfo,
				Msg: words.T("tui.loaded", "Loaded {file} ({size}) into the system prompt — {why}.",
					"file", config.AgentsFile, "size", humanBytes(int64(v.Bytes)), "why", v.Reason),
			}
		default:
			return util.InfoMsg{
				Type: util.InfoTypeWarn,
				Msg: words.T("tui.not_loaded", "NOT loading {file} ({size}): {why}. Read it yourself, and if you trust it, paste what matters.",
					"file", config.AgentsFile, "size", humanBytes(int64(v.Bytes)), "why", v.Reason),
			}
		}
	})

	// G6.2: once per computer, offer one missing helper and say where the rest is.
	cmds = append(cmds, func() tea.Msg {
		o, ok := arsenal.FirstRunOffer(arsenal.DetectAll)
		if !ok {
			return nil
		}
		arsenal.Ask(o)
		return util.InfoMsg{Type: util.InfoTypeInfo, Msg: words.T("tui.tip", "Tip: /arsenal lists helper programs, /settings changes how Gorilla behaves.")}
	})

	// Check if we should show the init dialog
	cmds = append(cmds, func() tea.Msg {
		shouldShow, err := config.ShouldShowInitDialog()
		if err != nil {
			return util.InfoMsg{
				Type: util.InfoTypeError,
				Msg:  words.T("tui.init_fail", "Failed to check init status: {err}", "err", err.Error()),
			}
		}
		return dialog.ShowInitDialogMsg{Show: shouldShow}
	})

	// GORILLA OVERRIDE: on session start, if signed in to Antigravity, fetch the
	// weekly quota once and surface it in the status bar — the same one-line view
	// /usage shows, automatically. SILENT (nil msg) when not signed in, so
	// non-Antigravity users never see a thing. Runs in the Cmd goroutine, so a
	// slow fetch on a high-latency link never blocks startup.
	cmds = append(cmds, antigravityUsageCmd(true))

	return tea.Batch(cmds...)
}

// antigravityUsageCmd fetches the Antigravity weekly quota and returns it as an
// InfoMsg for the status bar. It runs in the returned Cmd's goroutine, so the
// network call never blocks the UI, and the result is a tea.Msg — never printed
// onto the screen Bubble Tea owns. quiet=true returns nil when not signed in or
// on a transient error (used at session start, so non-Antigravity users see
// formatQuotaScrollbackLine renders the history entry.
//
// Extracted from the switch so it can be tested: inline formatting inside a
// tea.Msg case is unreachable from a test, and an untested string is one
// refactor away from being silently emptied. The timestamp is mandatory - a
// quota figure without a time is not a measurement, and two dated readings are
// what give you a burn rate.
// GORILLA OVERRIDE: quota alert lines are rendered bright red (not bold, owner 2026-12-13) (#FF0000)
// so they stand out in the scrollback. Plain text is invisible against normal
// terminal output; the intent of the warn-colour change (0787f7b) was that
// these messages scream, not whisper.
var quotaAlertStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))

func formatQuotaScrollbackLine(at time.Time, line string) string {
	return quotaAlertStyle.Render("  " + at.Format("15:04:05") + "  quota | " + line)
}

// quotaLineNeedsFooter: the footer repeats a quota reading only when it was
// not printed into the scrollback.
func quotaLineNeedsFooter(scrollback bool) bool { return !scrollback }

// quotaLineIsAlarm says whether a quota reading deserves red (G17.14, owner
// 2026-12-19): an error does, and so does a share left under the configured
// threshold. A reading at 39% or 100% left is information: normal colour.
func quotaLineIsAlarm(kind util.InfoType, fractions map[string]float64, redBelow float64) bool {
	if kind == util.InfoTypeError {
		return true
	}
	for _, f := range fractions {
		if f < redBelow {
			return true
		}
	}
	return false
}

// formatQuotaReadingLine is the scrollback line for a quota reading: red only
// when quotaLineIsAlarm says so, plain text otherwise.
func formatQuotaReadingLine(at time.Time, line string, alarm bool) string {
	text := "  " + at.Format("15:04:05") + "  quota | " + line
	if alarm {
		return quotaAlertStyle.Render(text)
	}
	return text
}

// wrapScrollback breaks a printed line at word boundaries so no row is wider
// than width. The renderer counts one terminal row per printed line; a longer
// line is wrapped by the terminal into a second row it did not count, and the
// next frame (the rule above the input) is then drawn on the end of that row
// ("(resets in 7d)────", owner 2026-12-13). Width <= 0 leaves the text alone.
func wrapScrollback(s string, width int) string {
	if width <= 0 {
		return s
	}
	return ansi.Hardwrap(ansi.Wrap(s, width, ""), width, false)
}

// quotaLineMsg carries a fetched quota reading.
//
// GORILLA OVERRIDE: /usage used to render only as a footer toast, which is
// ephemeral - to see the number again you had to type /usage again, and that
// costs another request against the very quota you are trying to conserve.
// A reading you can scroll back to is strictly better: "what was left twenty
// minutes ago" is answerable for free.
//
// So the line is ALSO printed into the scrollback, timestamped, because a quota
// figure without a time is not a measurement. The toast stays for immediacy.
type quotaLineMsg struct {
	line string
	// typed marks the reading the person asked for with /usage.
	typed bool
	kind  util.InfoType
	// summary, when non-nil, renders the full Models & Quota panel into the
	// scrollback (bars, plain-language "left/used", green->red colour). Set only
	// on an explicit /usage: the automatic session-start reading stays one line
	// so it never floods the top of every conversation.
	summary *auth.QuotaSummary
	account string
	// balances are paid-provider readings (DeepSeek, OpenRouter) for providers
	// the user has a key for. Also /usage-only: each is a network call.
	balances []quota.Reading
	// fractions seeds/updates the crossing-alert baseline on every reading.
	fractions map[string]float64
	// meters are the ACTIVE provider's readings, each already carrying the
	// account it belongs to (internal/quota.Meter). Replaced the old
	// (summary, account, chatgpt) trio: those were three arguments nothing
	// forced to agree, which is how one provider's numbers came to be printed
	// under another's sign-in.
	meters []quota.Meter
}

// quotaAlertMsg carries banana-tier crossings detected by the post-response
// check, plus the fresh fractions to store as the new baseline.
type quotaAlertMsg struct {
	alerts    []string
	fractions map[string]float64
}

// quotaCheckMinInterval throttles the post-response quota check. A tool-heavy
// turn can complete several responses a minute; one small request every half
// minute is enough to catch a crossing while it is happening.
const quotaCheckMinInterval = 30 * time.Second

// coderProvider is the provider the coder agent's model belongs to — the one
// the session actually spends against. Returns "" when config/model cannot be
// resolved, which the callers treat as "assume Antigravity" so a user with no
// resolvable model sees no regression.
//
// GORILLA OVERRIDE (2026-08-23): the quota panel keys on this so it never
// presents the Antigravity weekly meter (or its account email) for a session
// signed in to a different provider — the wrong-barrel bug where a ChatGPT
// session showed a Google account at 97%. When Antigravity is not the active
// provider the fetch is skipped entirely, which also drops the wasted balance
// round-trips measured the same day.
func coderProvider() models.ModelProvider {
	c := config.Get()
	if c == nil {
		return ""
	}
	return models.SupportedModels[c.Agents[config.AgentCoder].Model].Provider
}

// antigravityIsActive reports whether the session spends Antigravity quota.
// An unresolvable provider ("") defaults to true: if we cannot tell, behave as
// before rather than hiding a meter the user may rely on.
func antigravityIsActive() bool {
	p := coderProvider()
	return p == "" || p == models.ProviderAntigravity
}

// paidKeyProviders bill a card for every message.
var paidKeyProviders = map[models.ModelProvider]bool{
	models.ProviderAnthropic: true, models.ProviderOpenAI: true, models.ProviderXAI: true,
	models.ProviderDeepSeek: true, models.ProviderOpenRouter: true,
}

// paidKeyStartLine is the session-start reminder on a paid key, with what the
// first message can cost when the model has a list price. Empty otherwise.
func paidKeyStartLine() string {
	c := config.Get()
	if c == nil {
		return ""
	}
	m, ok := models.SupportedModels[c.Agents[config.AgentCoder].Model]
	if !ok || !paidKeyProviders[m.Provider] {
		return ""
	}
	line := "API key: your card pays for every message."
	if in, out, ok := cost.ListRates(string(m.Provider), m.APIModel, time.Now()); ok && in > 0 {
		line += fmt.Sprintf(" %s: up to $%.3f for the first message, more as the conversation grows.",
			m.Name, cost.MessageCost(in, out, cost.ShortConversationTokens))
	}
	return line
}

// anthropicUsageLine is the /usage headline for an Anthropic session. The
// API gives an ordinary key no balance endpoint (spend reports need an Admin
// key), so this says where the balance is instead of fetching anything.
const anthropicUsageLine = "Anthropic (API key): your credit balance is on console.anthropic.com, Billing. An API key cannot read it. What this session has cost is below."

// activeChatGPTMeter returns the ChatGPT meter when ChatGPT is the provider the
// session actually spends against, else nil.
func activeChatGPTMeters(ctx context.Context) []quota.Meter {
	creds, err := auth.LoadChatGPTCreds()
	if err != nil || creds == nil {
		return []quota.Meter{{Provider: auth.ChatGPTProviderName, Err: "sign in to ChatGPT to read account usage"}}
	}
	account := creds.Email
	if account == "" {
		account = "Signed-in account"
	}
	q, err := creds.RetrieveUsage(ctx)
	note := "Usage source: ChatGPT account"
	if err != nil {
		q, _ = auth.LoadChatGPTQuota(creds, true)
		note = "Cached account reading"
		if q.Empty() {
			q, _ = auth.LoadChatGPTQuota(creds, false)
			note = "Last response reading (account-wide limits and credits unavailable)"
		}
		if q.Empty() {
			return []quota.Meter{{Provider: auth.ChatGPTProviderName, Account: account, Plan: creds.PlanType, Err: err.Error()}}
		}
		if q.SeenAt > 0 {
			note += " from " + time.Unix(q.SeenAt, 0).Local().Format("Jan 2, 15:04")
		}
	}
	meter := q.ToMeter(account)
	if meter.Note == "" {
		meter.Note = "Credits: balance unavailable"
	}
	meter.Note = note + "\n" + meter.Note
	out := []quota.Meter{meter}
	for i := range q.Additional {
		extra := q.Additional[i].ToMeter(account)
		extra.Provider = auth.ChatGPTProviderName + " / " + q.Additional[i].LimitName
		out = append(out, extra)
	}
	return out
}

// quotaTierCheckCmd fetches a fresh quota reading and compares it against the
// previous fractions. Silent on every failure path: an alert system that nags
// about its own plumbing is worse than none.
func quotaTierCheckCmd(prev map[string]float64) tea.Cmd {
	return func() tea.Msg {
		// Not spending Antigravity quota: do not poll it, and do not raise
		// banana alerts about a barrel the session is not drawing down.
		if !antigravityIsActive() {
			return nil
		}
		creds, _ := auth.LoadAntigravityCreds()
		if creds == nil || creds.AccessToken == "" {
			return nil
		}
		q, err := creds.RetrieveQuota(context.Background())
		if err != nil {
			return nil
		}
		alerts, next := bananaAlerts(prev, q.ToMeter(creds.Email))
		return quotaAlertMsg{alerts: alerts, fractions: next}
	}
}

// configuredBalances fetches a balance reading for every supported provider
// the user actually has a key for — config first, then the environment (the
// same two places the agent's own requests resolve a key from).
func configuredBalances(ctx context.Context) []quota.Reading {
	cfg := config.Get()
	envKeys := map[string]string{
		"deepseek":   os.Getenv("DEEPSEEK_API_KEY"),
		"openrouter": os.Getenv("OPENROUTER_API_KEY"),
	}
	var out []quota.Reading
	for _, id := range quota.Supported() {
		key := ""
		if cfg != nil {
			if p, ok := cfg.Providers[models.ModelProvider(id)]; ok && !p.Disabled {
				key = p.APIKey
			}
		}
		if key == "" {
			key = envKeys[id]
		}
		if key == "" {
			continue
		}
		out = append(out, quota.Fetch(ctx, id, key))
	}
	return out
}

// nothing); quiet=false reports the reason (used by /usage on demand).
// typedUsageCmd is /usage: the allowance reading, marked as asked for so the
// session's own ledger is printed with it.
func typedUsageCmd() tea.Cmd {
	inner := antigravityUsageCmd(false)
	return func() tea.Msg {
		m := inner()
		if q, ok := m.(quotaLineMsg); ok {
			q.typed = true
			return q
		}
		return m
	}
}

func antigravityUsageCmd(quiet bool) tea.Cmd {
	return func() tea.Msg {
		// Antigravity is not the active provider: do not fetch its weekly quota
		// (that is the wrong barrel, and the fetch costs bandwidth on a metered
		// link for a number the session is not spending). Say the login exists
		// without pulling it, and still show any paid-provider balances the user
		// holds. quiet=true is the session-start line; stay silent there.
		if !antigravityIsActive() {
			if quiet {
				// GORILLA (2026-10-28, owner): a session on a paid key opens
				// with one red line saying so, every time. The full warning
				// was answered once in the provider picker; this is the reminder.
				if line := paidKeyStartLine(); line != "" {
					return quotaLineMsg{line: line, kind: util.InfoTypeError}
				}
				return nil
			}
			line := "Antigravity is not the active provider, so its weekly quota is not shown."
			if creds, _ := auth.LoadAntigravityCreds(); creds != nil && creds.Email != "" {
				line = fmt.Sprintf("Antigravity is not the active provider: signed in as %s, weekly quota not fetched.", creds.Email)
			}
			// GORILLA OVERRIDE (2026-10-28): an Anthropic session led with the
			// Antigravity line above and said nothing about Anthropic (owner, on
			// the MacBook Air). Name the provider being spent and where its
			// balance is: an Anthropic API key cannot read its own credit
			// balance, so the honest answer is the Console, not a number.
			if coderProvider() == models.ProviderAnthropic {
				line = anthropicUsageLine
			}
			msg := quotaLineMsg{line: line, kind: util.InfoTypeInfo}
			// Show the ACTIVE provider's own meter instead of a blank. Removing
			// the wrong number without supplying the right one left a user at
			// 20% of a monthly limit with nothing to look at.
			if coderProvider() == models.ProviderChatGPT {
				msg.meters = activeChatGPTMeters(context.Background())
				msg.line = "ChatGPT subscription usage"
				return msg
			}
			msg.balances = configuredBalances(context.Background())
			return msg
		}
		creds, _ := auth.LoadAntigravityCreds()
		if creds == nil || creds.AccessToken == "" {
			if quiet {
				return nil
			}
			// No Antigravity, but a paid provider's balance is still worth a
			// panel — a DeepSeek-only user asked /usage about THEIR meter.
			msg := quotaLineMsg{line: "Not signed in to Antigravity — pick it in the provider portal to sign in.", kind: util.InfoTypeWarn}
			msg.balances = configuredBalances(context.Background())
			return msg
		}
		q, err := creds.RetrieveQuota(context.Background())
		if err != nil {
			if quiet {
				return nil
			}
			return quotaLineMsg{line: "Antigravity usage: " + err.Error(), kind: util.InfoTypeError}
		}
		msg := quotaLineMsg{line: auth.FormatQuotaLineFor(q, time.Now(), creds.PlanLabel()), kind: util.InfoTypeInfo}
		// The live model list names which models each quota group covers, and
		// lists the ones no group names under "other / bucket unknown". Best
		// effort: without it the groups keep the provider's own wording.
		var live map[string]auth.AntigravityModelInfo
		var catalogueErr error
		if !quiet {
			live, catalogueErr = creds.FetchAvailableModels(context.Background())
		}
		meters := q.ToMeterWithModels(creds.Email, live)
		_, msg.fractions = bananaAlerts(nil, meters) // seed/update the alert baseline
		if !quiet {
			if catalogueErr != nil {
				msg.line += " | Model coverage unavailable"
			}
			msg.meters = meters
			msg.balances = configuredBalances(context.Background())
		}
		return msg
	}
}

// Update wraps the real update so the terminal buffer can follow the dialogs.
//
// GORILLA OVERRIDE: dialogs are written to paint a whole screen, and outside the
// alternate screen there is no whole screen to paint — only a short footer above
// the printed conversation. So opening any dialog enters the alternate screen and
// closing it leaves again, which is why this is a wrapper: the decision is made
// once, from the overlay state before and after, rather than at each of the ~18
// places a dialog is opened. Doing it at the call sites is the version that gets
// one path right and forgets another.
func (a appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	wasOpen := a.anyOverlayOpen()

	updated, cmd := a.update(msg)

	next, ok := updated.(appModel)
	if !ok {
		return updated, cmd
	}
	if buffer := next.bufferCmd(wasOpen); buffer != nil {
		cmd = tea.Batch(cmd, buffer)
	}
	return next, cmd
}

func (a appModel) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd
	// The start-up offer must not take keys typed for the chat (init_offer.go).
	if k, ok := msg.(tea.KeyMsg); ok {
		next, gateCmd, handled := a.gateOfferKey(k)
		if handled {
			return next, gateCmd
		}
		a = next
	}
	switch msg := msg.(type) {
	case offerKeySettledMsg:
		return a.answerOffer(msg)
	case tea.MouseMsg:
		// GORILLA FIX: only wheel events drive scrolling. Motion/press/
		// release events are unused by any component (verified: nothing
		// reads them, no bubblezone click handling). Forwarding every
		// motion event — e.g. a mouse drag while trying to select text —
		// through the full status+dialog+page update chain saturated the
		// event loop. That lag let bubbletea's stdin parser fall behind and
		// leak raw SGR mouse codes (ESC[<..M) into the editor, and made the
		// view stutter/jump. Dropping non-wheel events keeps wheel scroll
		// working while eliminating the flood.
		if !tea.MouseEvent(msg).IsWheel() {
			return a, nil
		}
		a.pages[a.currentPage], cmd = a.pages[a.currentPage].Update(msg)
		return a, cmd
	case chat.ToggleHelpMsg:
		// "?" typed on an empty prompt: the help key every terminal can send.
		if !a.showQuit {
			a.showHelp = !a.showHelp
		}
		return a, nil
	case tea.WindowSizeMsg:
		statusHeight := lipgloss.Height(a.status.View())
		if statusHeight < 1 {
			statusHeight = 1
		}
		msg.Height -= statusHeight
		if a.scrollback {
			if repair := a.frames.resized(msg.Width, terminalRewraps()); repair != "" {
				cmds = append(cmds, tea.Println("\r"+repair))
			}
		}
		msg.Width = usableWidth(msg.Width)
		a.width, a.height = msg.Width, msg.Height

		// GORILLA OVERRIDE: nothing is scrolled or padded here. The frame is drawn
		// at the cursor, immediately after the last printed line, exactly as a
		// shell prompt is — see session_banner.go for why the old bottom-pinning
		// was removed rather than repaired.
		if cmd := a.bannerCmd(); cmd != nil {
			cmds = append(cmds, cmd)
		}

		if a.startPrompt != "" {
			cmds = append(cmds, util.CmdHandler(chat.SendMsg{Text: a.startPrompt}))
			a.startPrompt = ""
		}

		s, _ := a.status.Update(msg)
		a.status = s.(core.StatusCmp)
		a.pages[a.currentPage], cmd = a.pages[a.currentPage].Update(msg)
		cmds = append(cmds, cmd)
		// What is drawn under a dialog depends on the width (two information
		// lines appear on a wide window); the dialogs budget against the real
		// number. See components/dialog/footer_rows.go.
		if a.scrollback {
			dialog.SetRowsUnderOverlay(lipgloss.Height(a.footerView()) - statusHeight)
		}

		prm, permCmd := a.permissions.Update(msg)
		a.permissions = prm.(dialog.PermissionDialogCmp)
		cmds = append(cmds, permCmd)

		help, helpCmd := a.help.Update(msg)
		a.help = help.(dialog.HelpCmp)
		cmds = append(cmds, helpCmd)

		session, sessionCmd := a.sessionDialog.Update(msg)
		a.sessionDialog = session.(dialog.SessionDialog)
		cmds = append(cmds, sessionCmd)

		command, commandCmd := a.commandDialog.Update(msg)
		a.commandDialog = command.(dialog.CommandDialog)
		cmds = append(cmds, commandCmd)

		filepicker, filepickerCmd := a.filepicker.Update(msg)
		a.filepicker = filepicker.(dialog.FilepickerCmp)
		cmds = append(cmds, filepickerCmd)

		// GORILLA OVERRIDE: the loadout and model dialogs need the
		// terminal width to render full-width; feed them the size even
		// while hidden so it's set before they open.
		loadoutModel, loadoutCmd := a.loadoutDialog.Update(msg)
		a.loadoutDialog = loadoutModel.(dialog.LoadoutDialog)
		cmds = append(cmds, loadoutCmd)

		tasksModel, tasksSizeCmd := a.tasksDialog.Update(msg)
		a.tasksDialog = tasksModel.(dialog.TasksDialog)
		cmds = append(cmds, tasksSizeCmd)

		modelModel, modelSizeCmd := a.modelDialog.Update(msg)
		a.modelDialog = modelModel.(dialog.ModelDialog)
		cmds = append(cmds, modelSizeCmd)

		addDirModel, addDirSizeCmd := a.addDirDialog.Update(msg)
		a.addDirDialog = addDirModel.(dialog.AddDirDialog)
		cmds = append(cmds, addDirSizeCmd)

		exportModel, exportSizeCmd := a.exportDialog.Update(msg)
		a.exportDialog = exportModel.(dialog.ExportDialog)
		cmds = append(cmds, exportSizeCmd)

		promptsModel, promptsSizeCmd := a.promptsDialog.Update(msg)
		a.promptsDialog = promptsModel.(dialog.PromptsDialog)
		cmds = append(cmds, promptsSizeCmd)

		resetModel, resetSizeCmd := a.resetDialog.Update(msg)
		a.resetDialog = resetModel.(dialog.ResetDialog)
		cmds = append(cmds, resetSizeCmd)

		settingsModel, settingsSizeCmd := a.settingsDialog.Update(msg)
		a.settingsDialog = settingsModel.(dialog.SettingsDialog)
		cmds = append(cmds, settingsSizeCmd)

		connectModel, connectSizeCmd := a.connectDialog.Update(msg)
		a.connectDialog = connectModel.(dialog.ConnectDialog)
		cmds = append(cmds, connectSizeCmd)

		a.initDialog.SetSize(msg.Width, msg.Height)

		// GORILLA FIX (2026-10-19): these were sized once, when opened, and never
		// told about a resize. Dragging the window narrower left /help drawn for
		// the old width, cut off on the right with its title off the top
		// (measured with the tui-sizes tool (Fieldkit) --resize). The owner
		// resizes the window while working, so every panel follows the window.
		a.commandHelp.SetSize(msg.Width, msg.Height)
		a.researchDialog.SetSize(msg.Width, msg.Height)
		a.osintDialog.SetSize(msg.Width, msg.Height)
		a.osintPage.SetSize(msg.Width, msg.Height)
		a.osintRecover.SetSize(msg.Width, msg.Height)
		a.infoPage.SetSize(msg.Width, msg.Height)
		a.arsenalPage.SetSize(msg.Width, msg.Height)
		a.sessionsMgr.SetSize(msg.Width, msg.Height)
		followModel, followCmd := a.modelFollowDialog.Update(msg)
		a.modelFollowDialog = followModel.(dialog.ModelFollowDialogCmp)
		cmds = append(cmds, followCmd)
		themeModel, themeCmd := a.themeDialog.Update(msg)
		a.themeDialog = themeModel.(dialog.ThemeDialog)
		cmds = append(cmds, themeCmd)

		if a.showMultiArgumentsDialog {
			a.multiArgumentsDialog.SetSize(msg.Width, msg.Height)
			args, argsCmd := a.multiArgumentsDialog.Update(msg)
			a.multiArgumentsDialog = args.(dialog.MultiArgumentsDialogCmp)
			cmds = append(cmds, argsCmd, a.multiArgumentsDialog.Init())
		}

		return a, tea.Batch(cmds...)
	// GORILLA OVERRIDE: a quota reading goes into the scrollback as well as the
	// footer. The footer answers "what is it now"; the scrollback answers "what
	// was it before", which the footer cannot do at any price - re-asking spends
	// a request against the quota being measured.
	//
	// tea.Println is the only way to write above the inline frame. Printing to
	// stdout directly is painted over by the next render with no record in the
	// renderer, and no redraw can ever clear it (see the trap list in CLAUDE.md).
	case quotaLineMsg:
		if len(msg.fractions) > 0 {
			a.quotaFractions = msg.fractions
		}
		if a.scrollback {
			alarm := quotaLineIsAlarm(msg.kind, msg.fractions, config.QuotaRedBelow())
			out := wrapScrollback(formatQuotaReadingLine(time.Now(), msg.line, alarm), a.width)
			if len(msg.meters) > 0 || len(msg.balances) > 0 {
				out += "\n\n" + renderQuotaPanel(msg.meters, msg.balances, a.width, time.Now()) + "\n"
			}
			// GORILLA (2026-10-21): what THIS session has cost, in the same words
			// the usage tool gives the AI, so the two can never disagree. Only on
			// a typed /usage, never on the quiet start-up line.
			if msg.typed && a.selectedSession.ID != "" && a.app != nil && a.app.Sessions != nil {
				if s, err := a.app.Sessions.Get(context.Background(), a.selectedSession.ID); err == nil {
					out += "\nThis session:\n  " + strings.Join(usage.SessionLines(s), "\n  ") + "\n"
				}
			} else if msg.typed && a.selectedSession.ID == "" {
				// Before the first message there is no session row, and /usage
				// used to print nothing here, which read as "not working".
				out += "\nThis session: nothing sent yet, $0.00 spent.\n"
			}
			cmds = append(cmds, printAbove(out))
		}
		// Said ONCE (G17.14, owner 2026-12-19): with the scrollback on, the
		// printed line is the reading; a footer toast and its wrapped second
		// row repeated it three times at once. The footer speaks only when
		// there is no scrollback to print into.
		if !quotaLineNeedsFooter(a.scrollback) {
			return a, tea.Batch(cmds...)
		}
		info := util.InfoMsg{Type: msg.kind, Msg: msg.line}
		st, cmd := a.status.Update(info)
		a.status = st.(core.StatusCmp)
		cmds = append(cmds, cmd)
		return a, tea.Batch(cmds...)

	// GORILLA OVERRIDE: banana-tier crossings, announced as they happen — in
	// the scrollback with the gorilla, and on the footer status bar with the
	// emoji stripped (the frame is where emoji width mismatches strand
	// debris; see the trap list).
	case quotaAlertMsg:
		if len(msg.fractions) > 0 {
			a.quotaFractions = msg.fractions
		}
		if a.scrollback {
			for _, al := range msg.alerts {
				cmds = append(cmds, printAbove(wrapScrollback(formatQuotaScrollbackLine(time.Now(), al), a.width)))
			}
		}
		if len(msg.alerts) > 0 {
			info := util.InfoMsg{
				Type: util.InfoTypeWarn,
				Msg:  stripBananaEmoji(joinNotices(msg.alerts)),
				TTL:  15 * time.Second,
			}
			st, cmd := a.status.Update(info)
			a.status = st.(core.StatusCmp)
			cmds = append(cmds, cmd)
		}
		return a, tea.Batch(cmds...)

	// Status
	case util.InfoMsg:
		// GORILLA OVERRIDE (2026-08-18): an Echo notice is too long for the
		// status bar, which truncates to one line — so also print it in full into
		// the transcript, where it wraps freely and stays. tea.Println is the
		// only safe way to write above the inline frame, and scrollback is where
		// the permanent copy belongs; the footer keeps its short flash. Same
		// dual-channel pattern the quota reading uses.
		if a.shouldEchoNotice(msg) && !a.sameNoticeAgain(msg) {
			a.lastNotice, a.lastNoticeAt = msg.Msg, time.Now()
			block := noticeBlock(msg, time.Now(), a.width)
			// One blank line above; the next block brings the one below, so
			// tell the printer that a notice came last.
			cmds = append(cmds, printAbove("\n"+block), util.CmdHandler(chat.NoticePrintedMsg{}))
		}
		s, cmd := a.status.Update(msg)
		a.status = s.(core.StatusCmp)
		cmds = append(cmds, cmd)
		return a, tea.Batch(cmds...)
	case pubsub.Event[logging.LogMessage]:
		if msg.Payload.Persist {
			switch msg.Payload.Level {
			case "error":
				s, cmd := a.status.Update(util.InfoMsg{
					Type: util.InfoTypeError,
					Msg:  msg.Payload.Message,
					TTL:  msg.Payload.PersistTime,
				})
				a.status = s.(core.StatusCmp)
				cmds = append(cmds, cmd)
			case "info":
				s, cmd := a.status.Update(util.InfoMsg{
					Type: util.InfoTypeInfo,
					Msg:  msg.Payload.Message,
					TTL:  msg.Payload.PersistTime,
				})
				a.status = s.(core.StatusCmp)
				cmds = append(cmds, cmd)

			case "warn":
				s, cmd := a.status.Update(util.InfoMsg{
					Type: util.InfoTypeWarn,
					Msg:  msg.Payload.Message,
					TTL:  msg.Payload.PersistTime,
				})

				a.status = s.(core.StatusCmp)
				cmds = append(cmds, cmd)
			default:
				s, cmd := a.status.Update(util.InfoMsg{
					Type: util.InfoTypeInfo,
					Msg:  msg.Payload.Message,
					TTL:  msg.Payload.PersistTime,
				})
				a.status = s.(core.StatusCmp)
				cmds = append(cmds, cmd)
			}
		}
	case util.ClearStatusMsg:
		s, _ := a.status.Update(msg)
		a.status = s.(core.StatusCmp)

	// Permission
	case pubsub.Event[permission.PermissionRequest]:
		// GORILLA FIX (2026-10-23): a DeletedEvent says the question is settled
		// (answered, timed out or cancelled). Take its dialog down, or drop it
		// from the queue. A timed-out dialog used to stay on screen and take an
		// Allow that reached nobody (MacBook Air, v0.1.150).
		if msg.Type == pubsub.DeletedEvent {
			// Two statements: in `return a, a.settlePermission(...)` the copy
			// of a is taken before the call changes it.
			cmd := a.settlePermission(msg.Payload.ID)
			return a, cmd
		}
		// GORILLA FIX (2026-08-23): QUEUE, do not overwrite.
		//
		// This used to be an unconditional SetPermissions, and the dialog holds
		// exactly one request in a plain field. So a fan-out that raised ten
		// requests at once painted each over the last, and only the TENTH was
		// ever seen. The other nine goroutines stayed parked on their channels
		// with nothing left to republish them, waited out PermissionWait (ten
		// minutes) and were then DENIED.
		//
		// It fails closed, so it was never a security hole. It is worse than
		// that in one specific way: a request the user was never shown was
		// recorded as one the user refused, and the visible symptom was a run
		// that hung for ten minutes and came back blaming the network.
		if a.showPermissions {
			a.permissionQueue = append(a.permissionQueue, msg.Payload)
			return a, nil
		}
		a.showPermissions = true
		return a, a.permissions.SetPermissions(msg.Payload)
	case dialog.PermissionResponseMsg:
		var cmd tea.Cmd
		switch msg.Action {
		case dialog.PermissionAllow:
			a.app.Permissions.Grant(msg.Permission)
		case dialog.PermissionAllowForSession:
			a.app.Permissions.GrantPersistant(msg.Permission)
		case dialog.PermissionAllowFamily:
			a.app.Permissions.GrantFamily(msg.Permission, msg.Family)
		case dialog.PermissionTrustFolder:
			a.app.Permissions.Grant(msg.Permission)
			cmd = a.trustFolder(msg.Permission.Path, false)
		case dialog.PermissionDeny:
			a.app.Permissions.Deny(msg.Permission)
		case dialog.PermissionYolo:
			// GORILLA OVERRIDE (2026-11-21): Shift+Y on the dialog. This is the
			// moment a person most wants YOLO (the agent is parked on a
			// question), and the editor is not reachable from here.
			//
			// It turns YOLO on, which answers every waiting question YOLO
			// covers, this one included. If THIS one is a carve-out (it cannot
			// be undone, or it is outside your project) it is NOT approved by
			// the key: the dialog stays and asks, as YOLO always does.
			a.app.Permissions.AutoApproveSession(msg.Permission.SessionID)
			if !a.app.Permissions.IsCovered(msg.Permission) {
				return a, util.ReportWarn("☢ YOLO ON for this conversation. This one is still asked: " +
					"it cannot be undone, or it is outside your project.")
			}
			cmd = util.ReportWarn("☢ YOLO ON for this conversation. Every tool call is approved " +
				"automatically, with no further prompts. /yolo off turns it off.")
		}
		// Answering one question can settle others already in the queue: an
		// "allow for session", or a fleet grant, covers them outright. Grant
		// those silently rather than asking again for something just approved.
		next, rest := drainPermissionQueue(a.permissionQueue,
			a.app.Permissions.IsCovered, a.app.Permissions.Grant)
		a.permissionQueue = rest
		if next != nil {
			return a, tea.Batch(cmd, a.permissions.SetPermissions(*next))
		}
		a.showPermissions = false
		return a, cmd

	case page.PageChangeMsg:
		return a, a.moveToPage(msg.ID)

	case dialog.CloseQuitMsg:
		a.showQuit = false
		return a, nil

	case dialog.CloseSessionDialogMsg:
		a.showSessionDialog = false
		return a, nil

	case helperHeartbeatMsg:
		running, longest, _ := agent.HeartbeatState()
		if running == 0 {
			// Nothing running: let the chain lapse. It restarts on the next spawn.
			//
			// The footer's live figure MUST be cleared here. The research tool
			// rolls the whole run into the parent session when it returns, so
			// leaving the live total in place would add the same run twice and
			// turn an under-report into an over-report, which is not an
			// improvement.
			a.heartbeatRunning = false
			return a, util.CmdHandler(core.LiveHelperCostMsg(0))
		}
		a.heartbeatBeat++
		lines := heartbeatLines()
		line := lines[a.heartbeatBeat%len(lines)]
		notice := fmt.Sprintf(line, running, longest.Round(time.Second))

		// GORILLA FIX (2026-08-23): say what it has cost SO FAR.
		//
		// Measured on a live run: the footer read "spent $0.01" for seventeen
		// minutes while the database held $6.70 across eighteen helper sessions.
		// Not a lost figure. Helper turns credit the helper's OWN session, and
		// the parent is only credited when the research tool returns, so the
		// true number arrives after the last moment anyone could act on it.
		//
		// The heartbeat is the right home for the running total: it already
		// ticks only while helpers are alive, so this costs one query every 90
		// seconds during a run and nothing at all at rest.
		spend := a.liveHelperSpend()
		if spend > 0 {
			notice += words.T("tui.burned", " Burned ${sum} so far.", "sum", fmt.Sprintf("%.2f", spend))
		}
		return a, tea.Batch(
			util.ReportInfo(notice),
			// The footer carries the same figure, so it is visible without
			// waiting for the next beat.
			util.CmdHandler(core.LiveHelperCostMsg(spend)),
			helperHeartbeatCmd(),
		)

	case dialog.CloseCommandDialogMsg:
		a.showCommandDialog = false
		return a, nil

	case startCompactSessionMsg:
		if a.isCompacting {
			return a, util.ReportInfo("Already compacting this conversation.")
		}
		if a.selectedSession.ID == "" {
			return a, util.ReportWarn("No active session to summarize")
		}
		// Start compacting the current session
		a.isCompacting = true
		a.compactingMessage = "Starting summarization..."
		sessionID := a.selectedSession.ID

		// GORILLA FIX (2026-11-21): surface synchronous Summarize errors
		// (e.g. ErrSessionBusy or missing provider). Previously the return
		// error was dropped and isCompacting stayed true forever, freezing
		// the "Starting summarization..." overlay on screen.
		return a, func() tea.Msg {
			ctx := context.Background()
			if err := a.app.CoderAgent.Summarize(ctx, sessionID); err != nil {
				return compactStartErrMsg{err: err}
			}
			return nil
		}

	case compactStartErrMsg:
		a.isCompacting = false
		a.compactingMessage = ""
		return a, util.ReportError(msg.err)

	case pubsub.Event[agent.AgentEvent]:
		payload := msg.Payload
		if len(a.queuedCommands) > 0 && queueMayRun(payload, a.compactAfterTurn) {
			cmds = append(cmds, util.CmdHandler(runQueuedMsg{}))
		}
		if payload.Error != nil {
			a.isCompacting = false
			a.compactAfterTurn = false
			// GORILLA OVERRIDE (2026-12-06): a turn stopped for going round in
			// circles opens the /sitrep page by itself, unless the person is
			// already reading something.
			var stuck *agent.StuckError
			if errors.As(payload.Error, &stuck) && !a.showInfoPage {
				return a, tea.Batch(append(cmds, util.ReportError(payload.Error), a.sitrepCommand())...)
			}
			// Order 14d / 15f: when the error is already recorded on the
			// assistant message (FinishReasonError), the conversation shows it
			// once; avoid repeating the full error text a second and third time
			// in a notice and the status bar.
			if a.scrollback && payload.Message.FinishPart() != nil && payload.Message.FinishPart().Reason == message.FinishReasonError {
				errLower := strings.ToLower(payload.Error.Error())
				if strings.Contains(errLower, "401") || strings.Contains(errLower, "unauthorized") || strings.Contains(errLower, "sign-in") {
					return a, tea.Batch(append(cmds, util.ReportWarn("Sign-in expired — run /login or /model to switch provider."))...)
				}
				return a, tea.Batch(cmds...)
			}
			return a, tea.Batch(append(cmds, util.ReportError(payload.Error))...)
		}

		a.compactingMessage = payload.Progress

		if payload.Done && payload.Type == agent.AgentEventTypeSummarize {
			a.isCompacting = false
			return a, tea.Batch(append(cmds, util.ReportInfo("Session summarization complete"))...)
		} else if payload.Done && payload.Type == agent.AgentEventTypeResponse && a.selectedSession.ID != "" {
			if a.compactAfterTurn {
				a.compactAfterTurn = false
				cmds = append(cmds, util.CmdHandler(startCompactSessionMsg{}))
			}
			// GORILLA OVERRIDE: after each completed response, re-read the
			// quota (throttled) and announce any banana-tier crossing. Without
			// this, a tool-heavy session can fall from "loaded up" to "just a
			// few" entirely between two /usage calls — observed live: 59% to
			// 30% in five minutes, every threshold crossed invisibly. Gated on
			// quotaFractions so non-Antigravity users never pay the check.
			if len(a.quotaFractions) > 0 && time.Since(a.lastQuotaCheck) > quotaCheckMinInterval {
				a.lastQuotaCheck = time.Now()
				prev := make(map[string]float64, len(a.quotaFractions))
				for k, v := range a.quotaFractions {
					prev[k] = v
				}
				cmds = append(cmds, quotaTierCheckCmd(prev))
			}
			model := a.app.CoderAgent.Model()
			tokens := a.selectedSession.CompletionTokens + a.selectedSession.PromptTokens
			// GORILLA OVERRIDE (2026-09-01): compact against the room that is
			// actually usable, and do it sooner.
			//
			// This was `tokens >= 0.95 * contextWindow`, which is two problems.
			// It measured against the FULL window, leaving nothing for the reply;
			// and 95% of a 15K local model is 14.3K, so the trigger sat 700
			// tokens from the edge — less than a single `view` of a source file.
			//
			// `tokens` here is also the last completed response's usage, which is
			// always behind: the tool results of the current turn are not in it.
			// That lag is what the hard guard in agent/contextbudget.go exists to
			// catch. This threshold's job is to make that guard rare, so it fires
			// at 85% of the USABLE window rather than 95% of the total.
			// Resent-token warning, once per session: when almost all of the input
			// billed so far was the conversation sent again, a fresh session is cheaper.
			if sel := a.selectedSession; sel.ID != "" && sel.CumulativePromptTokens >= 200000 && sel.ResentShare() >= 0.9 && !a.resentWarned[sel.ID] {
				if a.resentWarned == nil {
					a.resentWarned = map[string]bool{}
				}
				a.resentWarned[sel.ID] = true
				cmds = append(cmds, util.ReportWarn(fmt.Sprintf("%d%% of this session's input was the old conversation re-sent. Run /compact or start a new session to cut cost.", int(100*sel.ResentShare()))))
			}
			usable := agent.UsableWindow(model)
			limit := config.AutoCompactLimit(int64(usable))
			if limit > 0 && tokens >= limit && config.Get().AutoCompact {
				cmds = append(cmds, util.CmdHandler(startCompactSessionMsg{}))
			}
		}
		// Continue listening for events
		return a, tea.Batch(cmds...)

	case dialog.CloseThemeDialogMsg:
		a.showThemeDialog = false
		return a, nil

	case dialog.ThemeChangedMsg:
		a.pages[a.currentPage], cmd = a.pages[a.currentPage].Update(msg)
		a.showThemeDialog = false
		return a, tea.Batch(cmd, util.ReportInfo("Theme changed to: "+msg.ThemeName))

	case dialog.CloseModelDialogMsg:
		a.showModelDialog = false
		return a, nil

	case dialog.CloseConnectDialogMsg:
		a.showConnectDialog = false
		return a, nil

	case dialog.ConnectionChangedMsg:
		// Connection was added/toggled; models are already live in the
		// registry. Keep the dialog open so the user can add more.
		return a, util.ReportInfo(msg.Info)

	case dialog.CloseAddDirDialogMsg:
		a.showAddDirDialog = false
		return a, nil

	// F22: trust or stop trusting a folder. Only a key press can send this.
	case dialog.TrustFolderMsg:
		return a, a.trustFolder(msg.Dir, msg.Revoke)

	case dialog.CloseExportDialogMsg:
		a.showExportDialog = false
		return a, nil

	case dialog.ExportConfirmedMsg:
		a.showExportDialog = false
		return a, a.writeExport(msg.Dir, msg.Name)

	case dialog.ClosePromptsDialogMsg:
		a.showPromptsDialog = false
		return a, nil

	case dialog.CloseResetDialogMsg:
		a.showResetDialog = false
		return a, nil

	case dialog.CloseSettingsDialogMsg:
		a.showSettingsDialog = false
		return a, nil

	// A setting change may alter the prompt (contextPaths) or the tool set, so it
	// goes through the same rebuild path as everything else and reports honestly
	// when a turn is in flight.
	case dialog.SettingsChangedMsg:
		if msg.InvalidateCtx {
			prompt.InvalidateContextCache()
		}
		info := msg.Info
		if a.app.ReloadCoderTools() {
			info += deferredNote
		}
		return a, util.ReportInfo(info)

	// A prompt edit or section toggle changes the system prompt, so the provider
	// must be rebuilt for it to reach the model. ReloadCoderTools reports whether
	// it had to defer because a turn is in flight (P4).
	case dialog.PromptsChangedMsg:
		info := msg.Info
		if a.app.ReloadCoderTools() {
			info += deferredNote
		}
		return a, util.ReportInfo(info)

	// A reset can touch roots (context files) and prompts, so invalidate the
	// context cache as well as rebuilding the provider.
	case dialog.ResetAppliedMsg:
		prompt.InvalidateContextCache()
		info := msg.Info
		if a.app.ReloadCoderTools() {
			info += deferredNote
		}
		return a, util.ReportInfo(info)

	// GORILLA OVERRIDE: a root change must reach the MODEL, not just the config
	// file. Three things have to happen or the control is a silent no-op:
	//   1. the project-context cache is invalidated, so the new root's CLAUDE.md
	//      is actually read (P1 exists precisely for this)
	//   2. the provider is rebuilt so the env block re-renders with the new root
	//      list (ReloadCoderTools, deferred if a turn is in flight — P4)
	//   3. on a PRIMARY change, the persistent bash shell is torn down; it holds
	//      its own cwd from spawn time and would otherwise keep running commands
	//      in the previous directory while everything else believed it had moved
	case dialog.RootsChangedMsg:
		prompt.InvalidateContextCache()
		if msg.PrimaryChanged {
			shell.ResetPersistentShell(config.WorkingDirectory())
		}
		info := msg.Info
		if a.app.ReloadCoderTools() {
			info += deferredNote
		}
		// F21: a folder added while the agent works is announced to the model at
		// its next tool call. The tools already see it; only the system prompt
		// is rebuilt after the turn.
		if msg.Added != "" && a.selectedSession.ID != "" {
			if agent.NoteFolderAdded(a.app.CoderAgent, a.selectedSession.ID, msg.Added) {
				info += ". The agent is told at its next step"
			}
		}
		return a, util.ReportInfo(info)

	case dialog.RunGoogleLoginMsg:
		return a, a.runLogin()

	// GORILLA OVERRIDE: /connect `u` — close the connect dialog, open the
	// model picker pre-scrolled to the requested provider's tab. Replaces
	// the "close, open /model, arrow across three tabs" ritual with one keypress.
	case dialog.UseProviderMsg:
		a.showConnectDialog = false
		a.modelDialog.Init()
		a.modelDialog.SwitchToProvider(msg.Provider)
		a.showModelDialog = true
		return a, util.ReportInfo(fmt.Sprintf("Switched to %s — pick a model", msg.Provider))

	case dialog.OpenModelChoiceMsg:
		if !config.ModelChoicePending() {
			return a, nil
		}
		a.modelDialog.Init()
		a.modelDialog.SwitchToProvider(dialog.ProviderAvailableNow)
		a.showModelDialog = true
		// Said once, in one plain line; later opens just show the picker, whose
		// header carries the reason (owner, 2026-12-12).
		if config.SaidBefore("model-choice-pending") {
			return a, nil
		}
		return a, util.ReportWarn(config.PendingChoiceSummary() + " - pick the model to use; nothing is sent until you do")

	case dialog.ModelSelectedMsg:
		a.showModelDialog = false

		// Capture the outgoing coder model BEFORE the update, so the helper
		// agents that were shadowing it can be identified afterwards.
		prevCoder := config.Get().Agents[config.AgentCoder].Model
		// GORILLA OVERRIDE (2026-10-25): while a choice is pending the agents
		// hold a placeholder. The pick is what ends the hold, once every helper
		// has followed it (config/model_choice.go).
		choosing := config.ModelChoicePending()

		model, err := a.app.CoderAgent.Update(config.AgentCoder, msg.Model.ID, msg.Effort)
		if err != nil {
			return a, util.ReportError(err)
		}
		// The prompt profile and local trim are per model: rebuild for the new one.
		a.app.ReloadCoderTools()
		if choosing {
			if _, ferr := config.FollowCoderModel(prevCoder, msg.Model.ID); ferr != nil {
				return a, util.ReportError(fmt.Errorf("%s chosen, but the background agents could not be moved, so nothing will be sent yet: %w", model.Name, ferr))
			}
			config.ClearPendingModelChoices()
			return a, util.ReportInfo(fmt.Sprintf("Model chosen: %s, for every agent", models.DisplayNameWithEffort(model, msg.Effort)))
		}

		// GORILLA FIX: bring the helper agents along. Changing the coder used to
		// leave summarizer/task/title on the old model — invisible until a title
		// failed, or worse, until summarisation was needed mid-session.
		note := fmt.Sprintf("Model changed to %s", models.DisplayNameWithEffort(model, msg.Effort))
		if msg.Effort != "" {
			note = fmt.Sprintf("Model set to %s", models.DisplayNameWithEffort(model, msg.Effort))
		}
		if prevCoder == msg.Model.ID {
			return a, util.ReportInfoEcho(note)
		}
		moves, ferr := config.FollowCoderModel(prevCoder, msg.Model.ID)
		if ferr != nil {
			// Not fatal: the coder switch already succeeded and is what was asked
			// for. Say so rather than failing the whole action silently.
			return a, util.ReportInfoEcho(note + fmt.Sprintf(" — but the background agents could not be moved: %v", ferr))
		}
		if len(moves) == 0 {
			return a, util.ReportInfoEcho(note)
		}
		// GORILLA FIX: a status note cannot carry this. Four agents just changed
		// model, which changes what they cost, which quota they draw and how
		// good the research will be. Show it, itemised, with a way back.
		d, _ := dialog.NewModelFollowDialogCmp(moves).
			Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
		a.modelFollowDialog = d.(dialog.ModelFollowDialogCmp)
		a.showModelFollowDialog = true
		return a, util.ReportInfoEcho(note)

	case dialog.CloseModelFollowDialogMsg:
		a.showModelFollowDialog = false
		if msg.Reverted {
			return a, util.ReportInfo("Background agents put back exactly as they were.")
		}
		return a, nil

	// G6.2: the one question about a missing helper.
	case pubsub.Event[arsenal.Offer]:
		if !a.installOffer.Open() {
			a.installOffer = dialog.OpenInstallOffer(msg.Payload, time.Now())
		}
		return a, tea.Batch(cmds...)

	case installDoneMsg:
		if msg.err != nil {
			return a, util.ReportWarn("Install of " + msg.title + " failed: " + msg.err.Error())
		}
		return a, util.ReportInfo(msg.title + " installed.")

	case fieldkitPageMsg:
		a.showFieldkitPage(msg.page)
		return a, tea.Batch(cmds...)

	case dialog.ShowInitDialogMsg:
		return a.openStartupOffer(msg.Show), nil

	case dialog.CloseResearchDialogMsg:
		a.showResearchDialog = false
		if !msg.Chosen {
			return a, nil
		}
		// Instruct rather than call directly: the tool belongs to the agent, and
		// routing through it keeps the findings in the conversation where the
		// model can act on them.
		// The wording lives in researchroute.go, with its tests.
		return a, util.CmdHandler(chat.SendMsg{Text: researchPrompt(msg.Mode, msg.Agents, msg.Question)})

	case dialog.CloseOsintDialogMsg:
		a.showOsintDialog = false
		if !msg.Chosen {
			return a, nil
		}
		// GORILLA OVERRIDE: the dossier product is WRITTEN OUTSIDE the working
		// folder, always. A working folder is often a git repo; a personal
		// question swept into a commit and pushed is the worst failure this
		// feature could have. The dossier folder is nobody's repo. The wording
		// lives in researchroute.go (osintPrompt), with its tests.
		return a, util.CmdHandler(chat.SendMsg{Text: osintPrompt(msg.Mode, msg.Agents, msg.Question)})

	case dialog.SessionsCloseMsg:
		a.showSessionsMgr = false
		return a, nil

	case dialog.SessionsSearchMsg:
		// Titles are filtered inside the dialog; message CONTENT needs the
		// database. Titles are frequently useless for finding a session weeks
		// later — this program writes "New Session" as a real title.
		hits, err := a.app.Sessions.Search(context.Background(), msg.Needle)
		if err != nil {
			return a, util.ReportError(err)
		}
		a.sessionsMgr.SetMatches(hits)
		return a, nil

	case dialog.SessionsReviveMsg:
		a.showSessionsMgr = false
		a.selectedSession = msg.Session
		return a, util.CmdHandler(chat.SessionSelectedMsg(msg.Session))

	case dialog.SessionsExportMsg:
		// Export whichever session was chosen, not whichever one is open. That
		// distinction is the point: after a power cut the session you want is
		// never the one you are in.
		ctx := context.Background()
		msgs, err := a.app.Messages.List(ctx, msg.Session.ID)
		if err != nil {
			return a, util.ReportError(err)
		}
		// Helper sessions travel with the conversation. Without them a research
		// run exported as 14 messages while the list said 275 — the other 261,
		// and every lane's reasoning and tool call, were silently absent.
		var branches []export.Branch
		if kids, err := a.app.Sessions.Children(ctx, msg.Session.ID); err == nil {
			for _, kid := range kids {
				km, err := a.app.Messages.List(ctx, kid.ID)
				if err != nil {
					continue
				}
				branches = append(branches, export.Branch{Session: kid, Messages: km})
			}
		}
		path, total, err := export.WriteSessionTreeWith(config.SessionExportDir(), msg.Session, msgs, branches, time.Now(), export.LiveExtras(msg.Session.ID))
		if err != nil {
			return a, util.ReportError(err)
		}
		a.sessionsMgr.SetNotice(fmt.Sprintf("Exported %d messages (%d helper sessions) -> %s",
			total, len(branches), path))
		return a, nil

	case dialog.SessionsResumeMsg:
		a.showSessionsMgr = false
		return a, a.resumeSession(msg.Session)

	case dialog.SessionsDeleteMsg:
		return a, a.eraseSession(msg.Session)

	case dialog.CloseOsintRecoverMsg:
		a.showOsintRecover = false
		if !msg.Chosen {
			return a, nil
		}
		path, findings, err := agent.RecoverFindings(context.Background(), msg.Run, a.app.Sessions, a.app.Messages)
		if err != nil {
			return a, util.ReportError(err)
		}
		// The write-up happens in a FRESH conversation. That is the entire
		// mechanism: the original run did not fail for lack of findings, it
		// failed because the orchestrator was carrying raw tool results, its own
		// reasoning and the whole conversation at 145% of its window. The
		// findings themselves measured ~15,045 tokens.
		prompt := agent.AssemblyPrompt(msg.Run.Question, findings, path)
		if est, window := agent.EstimateTokens(prompt), a.assemblyWindow(); window > 0 && est > window {
			return a, util.ReportWarn(agent.ChunkedAssemblyNote(est, window))
		}
		a.selectedSession = session.Session{}
		return a, tea.Sequence(
			util.CmdHandler(chat.NewSessionMsg{}),
			util.CmdHandler(chat.SendMsg{Text: prompt}),
		)

	case dialog.CloseOsintPageMsg:
		a.showOsintPage = false
		return a, nil

	case dialog.CloseInfoPageMsg:
		a.showInfoPage = false
		return a, nil

	case dialog.CloseArsenalMsg:
		a.showArsenal = false
		return a, nil

	// GORILLA OVERRIDE (2026-08-19): /arsenal NEVER installs anything. It
	// prints the exact command into the conversation, where it can be read,
	// selected and copied — and where the user decides. An installer is the
	// highest-stakes prompt in this program, and the August audit's finding
	// was that a prompt describing less than what happens is worse than none.
	case dialog.ArsenalInstallMsg:
		a.showArsenal = false
		return a, util.CmdHandler(chat.SendMsg{Text: "I chose these from /arsenal:\n\n" +
			msg.Summary + "\nThe command to install them is:\n\n    " + msg.Command +
			"\n\nDo NOT run it. Show it to me, tell me in one line what each one will let you do " +
			"that you cannot do now, and say plainly if any of it is a bad idea on this machine."})

	case dialog.CloseInitDialogMsg:
		a.showInitDialog = false
		if msg.Initialize {
			// Run the initialization command
			for _, cmd := range a.commands {
				if cmd.ID == "init" {
					// Mark the project as initialized
					if err := config.MarkProjectInitialized(); err != nil {
						return a, util.ReportError(err)
					}
					return a, cmd.Handler(cmd)
				}
			}
		} else {
			// Mark the project as initialized without running the command
			if err := config.MarkProjectInitialized(); err != nil {
				return a, util.ReportError(err)
			}
		}
		return a, nil

	case runQueuedMsg:
		return a.runQueuedCommand()

	case chat.SlashCommandMsg:
		if queued, cmd, ok := a.queueWhileBusy(msg); ok {
			return queued, cmd
		}
		// GORILLA OVERRIDE: dispatch editor slash commands.
		// The command table turns any alias into the command's name, so a case
		// lists names only.
		switch commands.Canonical(msg.Name) {
		// GORILLA OVERRIDE: /research asks HOW to run before spending anything.
		// The mode multiplies the bill (supervised is double), and the model
		// picking it from a schema the user never sees is the wrong place for
		// that decision.
		//
		// GORILLA FIX (2026-10-05): audit findings S1 and S2. `/research help` was
		// investigated as a question, and with the research tool switched off the
		// user still got the cost dialog and the model was then told to use a
		// tool it had not been given. Both are decided by routeResearch before
		// the dialog opens; see researchroute.go.
		case "research":
			q := strings.TrimSpace(msg.Args)
			route := routeResearch(msg.Args, config.LoadoutEnabled(researchToolID))
			if route == routeHelp {
				return a, a.explainCommand("research")
			}
			if route == routeEmpty {
				return a, util.ReportWarn("Give it something to investigate: /research does X actually work on this machine?")
			}
			if route == routeToolOff {
				return a, a.requireTool(researchToolID, "/research")
			}
			if config.MaxSubAgents() == config.SubAgentsNuclear {
				return a, util.ReportWarn(helpersOffReason("/research"))
			}
			a.researchDialog = dialog.NewResearchDialogCmp(q)
			a.researchDialog.SetSize(a.width, a.height)
			a.showResearchDialog = true
			return a, nil
		// GORILLA OVERRIDE: /osint is the SERIOUS research command — the full
		// dossier. Deliberately not an alias of /research: it is armed manually
		// in /context (ships off), warns with the computed burn rate before every
		// run, and writes its product OUTSIDE the working folder so a personal
		// question can never be swept into someone's git repo and pushed to the
		// internet. Bare /osint opens the capability page instead of a warning
		// toast — this command is the one that earns a full explanation.
		// GORILLA OVERRIDE (2026-08-19): /arsenal is the capability map — what
		// this agent can do on THIS machine, what it could do, and what that
		// would cost. It exists because a model reported it could not read a
		// screenshot while tesseract sat installed three inches away: the
		// barrier was never bandwidth, it was knowing the thing exists.
		// GORILLA (2026-10-10): v0.1.144's editor mode, helper roles and hooks
		// could not be found from inside the program. Each now opens its own
		// page; /hooks is built at the moment it opens, from the hooks loaded
		// now. See infopage_route.go.
		case "editor", "helpers", "hooks":
			return a, a.openInfoPage(msg.Name)
		case "sitrep":
			return a, a.sitrepCommand()
		// GORILLA (2026-10-10): session-to-session messaging. /peers opens a
		// live page of the other sessions; /peers name NEW renames this one;
		// /message NAME TEXT sends from the person. See peers.go.
		case "peers":
			return a, a.peersCommand(msg.Args)
		case "find":
			return a, findCommand(msg.Args)
		case "fieldkit", "fk":
			return a, fieldkitCommand(msg.Args)
		case "message":
			return a, a.messageCommand(msg.Args)
		case "arsenal":
			a.arsenalPage = dialog.NewArsenalCmp().OpenOnBuiltIn()
			a.arsenalPage.SetSize(a.width, a.height)
			a.showArsenal = true
			return a, nil
		case "osint":
			q := strings.TrimSpace(msg.Args)
			// GORILLA OVERRIDE (2026-08-18): --recover is a FLAG, not a question.
			//
			// It was documented before it was built: the salvage path told users
			// to run it, and typing it sent the literal string "--recover" into a
			// ten-helper supervised dossier as the subject under investigation.
			// The model refused to fabricate a dossier about a flag, which was the
			// right call and cost the user a run's worth of setup to discover.
			// Recognised here, before anything can be spent.
			//
			// GORILLA FIX (2026-10-05): audit findings S1 and S2, the same two
			// holes as /research above. `/osint help` and `/osint -h` went to the
			// red gate as the question, one keypress from a dossier on the word
			// "help"; they now open the capability page, which is this command's
			// help. And the gate checked the dossier row only, never the research
			// tool the dossier runs on. routeOsint decides, in researchroute.go.
			route := routeOsint(msg.Args, config.LoadoutEnabled(researchToolID), config.LoadoutEnabled(config.DossierComponentID))
			if route == routeRecover {
				runs := agent.ListRecoverableRuns(context.Background(), a.app.Sessions, a.app.Messages)
				a.osintRecover = dialog.NewOsintRecoverCmp(runs)
				a.osintRecover.SetSize(a.width, a.height)
				a.showOsintRecover = true
				return a, nil
			}
			if route == routeHelp || route == routeEmpty {
				a.osintPage = dialog.NewOsintPageCmp()
				a.osintPage.SetSize(a.width, a.height)
				a.showOsintPage = true
				return a, nil
			}
			if route == routeDossierOff {
				return a, util.ReportWarn("The serious OSINT dossier is switched OFF (it burns real money, so it ships that way). Arm it: /context -> \"" + config.DossierRowName + "\" -> space. Or type /osint alone to read what it does first.")
			}
			if route == routeToolOff {
				return a, a.requireTool(researchToolID, "/osint")
			}
			if config.MaxSubAgents() == config.SubAgentsNuclear {
				return a, util.ReportWarn(helpersOffReason("/osint"))
			}
			a.osintDialog = dialog.NewOsintDialogCmp(q)
			a.osintDialog.SetSize(a.width, a.height)
			a.showOsintDialog = true
			return a, nil
		// GORILLA OVERRIDE (2026-08-18): /sessions reaches a conversation you
		// are no longer in. The old switcher (ctrl+s) showed titles and nothing
		// else — no date, no size, no search — and could not export or erase.
		// GORILLA OVERRIDE (2026-08-18): /review runs the embedded code-review
		// toolkit. Routed through the AGENT rather than called directly: the
		// analysers are half a review, and the model has to read the changed
		// code and say so. A command that printed findings and stopped would be
		// the "looks complete, is half" failure the tool's own description
		// warns about.
		case "review":
			// GORILLA FIX (2026-08-18): parse the arguments. The first version
			// used the whole string as a path, so `/review --deep` asked for a
			// review of a folder called "--deep" — the same flag-read-as-content
			// defect as `/osint --recover` earlier the same day. Parsing and
			// prompt building live in reviewargs.go with their own tests; they
			// are also OUT of this switch on purpose, because a nested switch
			// here reads to TestEveryDispatchedCommandIsDocumented as three new
			// slash commands called /quick, /security and /full.
			// `/review help` explains instead of running. Someone reaching for
			// help wants to know what the command DOES before spending twenty
			// minutes of analysers finding out.
			if wantsCommandHelp(msg.Args) {
				return a, a.explainCommand("review")
			}
			if cmd := a.requireTool("tool.review", "/review"); cmd != nil {
				return a, cmd
			}
			req := parseReviewArgs(msg.Args)
			if len(req.Unknown) > 0 {
				return a, util.ReportWarn(unknownReviewOptionMessage(req.Unknown))
			}
			return a, util.CmdHandler(chat.SendMsg{Text: reviewPrompt(req)})

		// GORILLA (2026-09-02): /port reaches the patch-porting half of the
		// embedded toolkit. It shipped inside the binary with nothing able to
		// call it, which is the same as not shipping it.
		//
		// Routed through the AGENT like /review: applying a patch is mechanical,
		// deciding whether the result is right is not. A command that printed
		// "applied" and stopped would be the looks-complete-is-half failure the
		// tool's own description warns about.
		case "port":
			if wantsCommandHelp(msg.Args) {
				return a, a.explainCommand("port")
			}
			if cmd := a.requireTool("tool.patch_port", "/port"); cmd != nil {
				return a, cmd
			}
			req := parsePortArgs(msg.Args)
			if len(req.Unknown) > 0 {
				return a, util.ReportWarn(unknownPortOptionMessage(req.Unknown))
			}
			return a, util.CmdHandler(chat.SendMsg{Text: portPrompt(req)})

		case "sessions":
			if cmd := a.openSessionsManager(); cmd != nil {
				return a, cmd
			}
			return a, nil
		// GORILLA OVERRIDE (2026-08-18): /resume opens the same list, because
		// picking up stalled work always starts with "which one" — and once you
		// are there, reopening, exporting and erasing are the same three things
		// you might want. The hint line tells you which key hands it over.
		case "resume":
			if cmd := a.openSessionsManager(); cmd != nil {
				return a, cmd
			}
			a.sessionsMgr.SetNotice("ctrl+r hands the highlighted work to this model in a fresh conversation.")
			return a, nil
		case "model":
			// The doctor first (offline, instant): the list about to be shown
			// must not offer the agent's own model as retired, or rows that read
			// the same, without saying so.
			notes := config.NotesNotYetSaid(config.DoctorSummary(config.RunModelDoctor(config.CacheBase(), a.doctorSetAgent)))
			a.modelDialog.Init()
			a.showModelDialog = true
			if len(notes) > 0 {
				return a, util.CmdHandler(util.InfoMsg{Type: util.InfoTypeWarn, Msg: joinNotices(notes), Echo: true})
			}
			return a, nil
		// GORILLA OVERRIDE: /provider and /switch are natural aliases —
		// UPDATED 2026-08-05: /providers, /provider and /switch now open the
		// launch-time PICKER instead of this dialog (see the "providers" case
		// below). This dialog remains the detailed manager — add a local server,
		// toggle a connection off, remove one for good — which is a different job
		// from "the provider I picked does not work, show me the others".
		case "connect":
			a.connectDialog.Init()
			a.showConnectDialog = true
			return a, nil
		// GORILLA OVERRIDE: /add-dir manages workspace roots; /cd opens the same
		// dialog positioned to promote one. Adding a root does not grant access
		// (there is no sandbox) — it loads that root's context files, scopes
		// permissions to it, tells the model it exists, and watches it for
		// diagnostics.
		case "add-dir":
			// F22: "/add-dir trust <path>", "/add-dir untrust <path>" and
			// "/add-dir trusted" (the visible list).
			if sub, rest, _ := strings.Cut(msg.Args, " "); strings.EqualFold(sub, "trust") ||
				strings.EqualFold(sub, "untrust") || strings.EqualFold(sub, "trusted") {
				if strings.EqualFold(sub, "trusted") {
					list := permission.TrustedFolders(a.selectedSession.ID)
					if len(list) == 0 {
						return a, util.ReportInfo("No folder is trusted in this conversation. /add-dir trust <path> trusts one.")
					}
					return a, util.ReportInfo("Trusted in this conversation: " + strings.Join(list, "; ") + ". /add-dir untrust <path> revokes one.")
				}
				return a, a.trustFolder(strings.TrimSpace(rest), strings.EqualFold(sub, "untrust"))
			}
			// F21: "/add-dir <path>" adds the folder at once, even mid-turn.
			if msg.Args != "" {
				added, err := config.AddDir(msg.Args)
				if err != nil {
					return a, util.ReportError(err)
				}
				return a, util.CmdHandler(dialog.RootsChangedMsg{
					Info:  fmt.Sprintf("added root %s", added),
					Added: added,
				})
			}
			sid := a.selectedSession.ID
			dialog.TrustedFolders = func() []string { return permission.TrustedFolders(sid) }
			a.addDirDialog.Init()
			a.showAddDirDialog = true
			return a, nil

		// GORILLA OVERRIDE: /cd narrows the workspace to one directory, in one
		// step, with the path on the command line. This is the operation the
		// whole roots feature exists for: an agent started in a home directory
		// that holds a kernel tree and a browser tree will walk millions of
		// files, and the fix is to point it at ONE project.
		//
		// keepOld is false and SetWorkingDir additionally drops any root that
		// CONTAINS the new one, so this genuinely narrows instead of leaving the
		// wide tree in scope while reporting success. Bare /cd opens the dialog.
		case "cd":
			if msg.Args == "" {
				a.addDirDialog.Init()
				a.showAddDirDialog = true
				return a, nil
			}
			target, err := config.SetWorkingDir(msg.Args, false)
			if err != nil {
				return a, util.ReportError(err)
			}
			prompt.InvalidateContextCache()
			shell.ResetPersistentShell(config.WorkingDirectory())
			info := fmt.Sprintf("workspace is now %s", target)
			if a.app.ReloadCoderTools() {
				info += deferredNote
			}
			return a, util.ReportInfo(info)
		// GORILLA OVERRIDE: /prompts — see exactly what the AI is told, edit it
		// in $EDITOR, or switch individual sections of the coder prompt off.
		case "prompts":
			a.promptsDialog.Init()
			a.showPromptsDialog = true
			return a, nil
		// GORILLA OVERRIDE: /reset — undo config changes by scope. Never touches
		// credentials (that is /connect) or sessions (that is /clear).
		case "reset":
			a.resetDialog.Init()
			a.showResetDialog = true
			return a, nil
		// GORILLA OVERRIDE: /settings — every option, its plain-language
		// description, what it accepts, and its default, all on screen.
		case "tps":
			on, err := config.ToggleMeterDetail()
			if err != nil {
				return a, util.ReportError(err)
			}
			if on {
				return a, util.ReportInfo("Speed line: detailed (first-word wait, tool time). /tps again for short.")
			}
			return a, util.ReportInfo("Speed line: short.")
		case "settings":
			a.settingsDialog.Init()
			a.showSettingsDialog = true
			return a, nil
		case "export":
			return a, a.openExportDialog()
		// P149: /rewind lists the steps; /rewind N puts the files back.
		case "rewind":
			return a, util.ReportInfo(checkpoint.Rewind(context.Background(), a.selectedSession.ID, msg.Args))
		// GORILLA OVERRIDE (2026-09-01): /copy is the clipboard counterpart
		// of /export. On Windows the terminal cannot select-all for us, so
		// the program has to. See copyTranscript in export.go.
		case "copy":
			return a, a.copyTranscript()
		// GORILLA OVERRIDE: /plain switches to the copyable interface. It cannot
		// take effect now — the renderer is already running and owns the screen —
		// so it records the preference and says plainly that it applies next
		// launch, rather than appearing to do nothing. The preference is what makes
		// the mode reachable from the desktop icon, which passes no flags.
		case "plain":
			if err := config.SetInterfaceMode(config.InterfacePlain); err != nil {
				return a, util.ReportError(err)
			}
			return a, util.ReportInfo("Plain mode is set — quit and start again to use it. Everything will be ordinary terminal text you can select and copy. Use /settings to switch back.")
		case "clear":
			// GORILLA OVERRIDE: /clear starts a fresh session, dropping
			// the accumulated context. Routed through the chat page's
			// full new-session flow so the editor/sidebar reset cleanly.
			//
			// GORILLA OVERRIDE (2026-11-21): it is allowed mid-turn now, so it
			// must also STOP the turn it abandons. Before, the old run simply
			// carried on in the background, spending tokens on a conversation
			// nobody was looking at. Cancel releases any permission question it
			// was parked on; anything queued for it is dropped so it cannot be
			// sent into the new chat. The old conversation stays in history.
			clearCmds := []tea.Cmd{util.CmdHandler(chat.NewSessionMsg{})}
			if old := a.selectedSession.ID; old != "" {
				a.app.CoderAgent.Cancel(old)
				agent.DropQueued(old)
				a.app.Permissions.RevokeAutoApprove(old)
				permission.ForgetTrust(old)
			}
			a.selectedSession = session.Session{}
			a.isCompacting = false
			a.compactAfterTurn = false
			a.queuedCommands = nil
			// In the alternate screen the message list empties by itself. In
			// scrollback mode the old text lives in the terminal's own buffer.
			if a.scrollback {
				clearCmds = append(clearCmds, util.WipeScreen(config.KeepHistoryOnClearEnabled()))
			}
			return a, tea.Batch(clearCmds...)
		case "context":
			if a.app != nil && a.app.CoderAgent != nil {
				u := a.app.CoderAgent.LastUsage()
				reported := u.CacheReported || u.CacheReadTokens > 0 || u.CacheCreationTokens > 0
				a.loadoutDialog.SetLastUsage(u.InputTokens, u.CacheReadTokens,
					u.CacheCreationTokens, reported)
			}
			// Build live /context Usage breakdown without contacting any model (Order 16 Part 3).
			var msgs []message.Message
			if a.app != nil && a.app.Messages != nil && a.selectedSession.ID != "" {
				msgs, _ = a.app.Messages.List(context.Background(), a.selectedSession.ID)
			}
			var allTools []tools.BaseTool
			if a.app != nil {
				allTools = agent.CoderAgentTools(a.app.Permissions, a.app.Sessions, a.app.Messages, a.app.History, a.app.LSPClients)
			}
			var coderSvc agent.Service
			if a.app != nil {
				coderSvc = a.app.CoderAgent
			}
			a.loadoutDialog.SetUsageReport(agent.BuildSessionContextUsage(coderSvc, a.selectedSession, msgs, allTools))
			sub := strings.ToLower(strings.TrimSpace(msg.Args))
			if msg.Name == "context" && sub != "loadout" {
				a.loadoutDialog.SetTab(dialog.ContextTabUsage)
			} else {
				a.loadoutDialog.SetTab(dialog.ContextTabLoadout)
			}
			a.showLoadoutDialog = true
			return a, nil
		// GORILLA OVERRIDE: /yolo — grant once, then let the helpers run.
		//
		// The permission prompt exists for a good reason and this switches it
		// off, so the message says exactly what is being handed over and the
		// footer keeps saying it for as long as it lasts. Scoped to THIS
		// conversation and gone when it ends: nothing is written to disk, so a
		// moment of impatience cannot become a permanent standing grant.
		//
		// Because grants resolve through the session tree, one toggle covers
		// every research helper and sub-agent too — which is the entire point,
		// and was the reported problem: a 10-helper run asking the same
		// question ten times.
		// /goal is the same switch with a job attached: arm it and go, which is
		// the shape people know from other agents. Bare /yolo stays a toggle.
		// GORILLA OVERRIDE (2026-10-11): /mode — the standing permission mode,
		// persisted, for every conversation. /yolo stays as the one-conversation
		// switch it always was. See config/permissionmode.go.
		case "mode":
			want := strings.TrimSpace(msg.Args)
			if want == "" {
				cur := config.PermissionMode()
				return a, util.ReportInfo(fmt.Sprintf("Permission mode: %s — %s. Options: %s. Shift+Tab cycles; /mode <name> sets one.",
					cur, config.PermissionModeLayman(cur), strings.Join(config.PermissionModes, ", ")))
			}
			if config.NormalisePermissionMode(want) == "" {
				return a, util.ReportError(fmt.Errorf("unknown permission mode %q — use one of %s", want, strings.Join(config.PermissionModes, ", ")))
			}
			return a, a.setPermissionMode(config.NormalisePermissionMode(want))
		case "work":
			// GORILLA (2026-11-23): economy / time-sensitive / fast = the helper
			// leash by name (config/workmode.go).
			want := strings.TrimSpace(msg.Args)
			if done, text, err := config.SetWorkLimitFromArgs(want); done {
				if err != nil {
					return a, util.ReportError(err)
				}
				return a, util.ReportInfoEcho(text)
			}
			if want == "" {
				// GORILLA FIX (2026-11-23): Echo keeps the text in the transcript; the
				// status-bar toast alone vanished after ~10 s ("flashes and disappears").
				return a, util.ReportInfoEcho(fmt.Sprintf("Work mode: %s. To pick one, type /work economy (solo, no helpers), /work time-sensitive (up to 6 helpers) or /work fast (up to 1000 helpers).\n%s", config.CurrentWorkMode(), config.WorkLimitsLine()))
			}
			wm := config.ParseWorkMode(want)
			if wm == nil {
				return a, util.ReportError(fmt.Errorf("unknown work mode %q — use economy, time-sensitive or fast", want))
			}
			config.SetWorkMode(*wm)
			return a, util.ReportInfoEcho(fmt.Sprintf("Work mode: %s — %s.\n%s", wm.Name, wm.Layman, config.WorkLimitsLine()))
		case "yolo":
			// GORILLA OVERRIDE (2026-11-21): /yolo works mid-turn.
			//
			// It used to be refused while the agent ran (the editor never
			// dispatched it), and a bare /yolo TOGGLED, so typing it twice
			// turned it off again. Now: bare /yolo turns it ON and stays on
			// however often it is repeated; /yolo off turns it OFF and stays off.
			// "off" used to fall through as a TASK, i.e. it armed YOLO and sent
			// the word "off" to the model.
			//
			// Neither form touches the running turn: no cancel, no new request.
			// Turning it on also answers the questions already waiting that YOLO
			// covers (the service does that), under the same carve-outs as ever.
			arg := strings.TrimSpace(msg.Args)
			off := strings.EqualFold(arg, "off")
			if a.selectedSession.ID == "" && (arg == "" || off) {
				return a, util.ReportWarn("Start a conversation first — YOLO applies to the session you are in.")
			}
			busyNote := ""
			if a.selectedSession.ID != "" && a.app.CoderAgent.IsSessionBusy(a.selectedSession.ID) {
				busyNote = " The running turn carries on."
			}
			if off {
				if config.PermissionMode() == config.PermissionAuto {
					return a, util.ReportInfo("The standing mode is auto, for every conversation, so /yolo off cannot end it. /mode ask turns it off; Shift+Tab cycles.")
				}
				a.app.Permissions.RevokeAutoApprove(a.selectedSession.ID)
				return a, util.ReportInfo("YOLO OFF — the next tool call asks before it touches anything." + busyNote)
			}
			if config.PermissionMode() == config.PermissionAuto && arg == "" {
				return a, util.ReportInfo("The standing mode is already auto, for every conversation. /mode ask turns it off; Shift+Tab cycles.")
			}
			task := arg
			if a.selectedSession.ID != "" {
				a.app.Permissions.AutoApproveSession(a.selectedSession.ID)
			}
			warning := "☢ YOLO ON for this conversation. Every tool call is approved automatically — " +
				"file edits, shell commands, web access, and every research helper — with no further prompts. " +
				"It ends when this conversation does, or type /yolo off. /tasks still kills helpers." + busyNote
			if task == "" {
				return a, util.ReportWarn(warning)
			}
			// Armed AND tasked in one command. The warning still fires, because
			// the point of the warning is that it is never skipped.
			return a, tea.Batch(
				util.ReportWarn(warning),
				util.CmdHandler(chat.SendMsg{Text: task}),
			)

		// GORILLA OVERRIDE: /compact and /init existed ONLY in the ctrl+k
		// palette, so typing them — which is how this program teaches every
		// other command — answered "Unknown command". This is the same trap
		// CLAUDE.md records for /usage: a palette RegisterCommand is not a
		// typed command. /compact matters most on small-context models, where
		// the window fills fast and the alternative is losing the thread.
		case "compact":
			if a.selectedSession.ID == "" {
				return a, util.ReportWarn("Nothing to compact yet — this starts once a conversation exists.")
			}
			if a.isCompacting {
				return a, util.ReportInfo("Already compacting this conversation.")
			}
			if a.app.CoderAgent.IsSessionBusy(a.selectedSession.ID) {
				a.compactAfterTurn = true
				return a, util.ReportInfo("Compaction queued — will compact as soon as this turn finishes.")
			}
			return a, util.CmdHandler(startCompactSessionMsg{})
		case "plan":
			return a.handlePlanCommand(msg.Args)
		case "init":
			a.showInitDialog = true
			a.offerGate.armed = false // asked for: its keys are answers
			return a, nil
		case "tasks":
			// GORILLA OVERRIDE: /tasks — live monitor + session spawn audit of
			// helper agents; kill one, or the Nuclear Option (kill 'em all).
			a.tasksDialog.SetSessionID(a.selectedSession.ID)
			arg := strings.ToLower(strings.TrimSpace(msg.Args))
			if arg == "audit" || arg == "stats" || arg == "count" || arg == "status" {
				st := agent.SessionAgentTelemetry(a.selectedSession.ID)
				limit := "unlimited"
				switch n := config.MaxSubAgents(); {
				case n == config.SubAgentsNuclear:
					limit = "NUCLEAR (0 — solo)"
				case n > 0:
					limit = fmt.Sprintf("max %d/turn", n)
				}
				return a, util.ReportInfo(fmt.Sprintf(
					"Session agents: %d spawned (%d running, %d queued, %d done, %d failed, %d killed) | Limit: %s",
					st.TotalSpawned, st.Running, st.Queued, st.Done, st.Failed, st.Killed, limit))
			}
			a.showTasksDialog = true
			return a, nil
		// GORILLA OVERRIDE: /help and /commands open the plain-language command
		// reference. The program grew past the point where anyone could hold its
		// command list in their head, including the person who asked for them.
		case "help":
			a.commandHelp.Init()
			a.commandHelp.SetSize(a.width, a.height)
			a.showCommandHelp = true
			return a, nil
		case "expand":
			n := 1
			if arg := strings.TrimSpace(msg.Args); arg != "" {
				var parsed int
				if _, err := fmt.Sscanf(arg, "%d", &parsed); err == nil && parsed > 0 {
					n = parsed
				}
			}
			if a.selectedSession.ID == "" {
				return a, util.ReportInfo("No active session to expand.")
			}
			msgs, err := a.app.Messages.List(context.Background(), a.selectedSession.ID)
			if err != nil {
				return a, util.ReportError(err)
			}
			out, ok := chat.RenderExpandedStep(msgs, n, a.width)
			if !ok {
				return a, util.ReportInfo("No finished tool calls or thinking steps to expand yet.")
			}
			return a, tea.Println("\n" + out)
		case "fullview":
			want := !config.FullViewEnabled()
			arg := strings.ToLower(strings.TrimSpace(msg.Args))
			if arg == "on" || arg == "true" || arg == "1" || arg == "full" {
				want = true
			} else if arg == "off" || arg == "false" || arg == "0" || arg == "summary" {
				want = false
			} else if arg == "" && msg.Name == "verbose" {
				want = true
			}
			if err := config.SetFullView(want); err != nil {
				return a, util.ReportError(err)
			}
			if want {
				return a, util.ReportInfo("Full view ON: future tool calls and thinking will print in full.")
			}
			return a, util.ReportInfo("Full view OFF: clean one-line step summaries active (/expand shows any step in full).")
		case "providers":
			// GORILLA OVERRIDE: the escape hatch, as a COMMAND rather than a key.
			//
			// A key binding was tried first and abandoned: ctrl+p is Print in most
			// GUI contexts and "previous line" in readline; ctrl+c is SIGINT (and
			// copy, for anyone who has rebound it); esc already cancels a running
			// turn here, so taking it would mean esc sometimes stops your request
			// and sometimes opens a menu. Nearly every remaining control key is
			// either bound in this app or reserved by the terminal (ctrl+z
			// suspend, ctrl+d EOF, ctrl+q/s flow control, ctrl+b tmux prefix).
			//
			// A slash command collides with nothing, appears in /help, and is the
			// idiom this app already teaches.
			if ReopenProviderPortal == nil {
				return a, util.ReportWarn("switching providers is not available in this build")
			}
			if a.app.CoderAgent != nil && a.app.CoderAgent.IsBusy() {
				return a, util.ReportWarn("finish or cancel the current turn before switching provider")
			}
			return a, tea.Exec(portalExec{run: ReopenProviderPortal}, func(err error) tea.Msg {
				if err != nil {
					return util.InfoMsg{Type: util.InfoTypeError, Msg: err.Error()}
				}
				return a.adoptPortalModel()
			})
		case "purge":
			// GORILLA OVERRIDE (2026-08-20): clears the FETCHED catalogues only.
			// Compiled-in providers, bookmarks and the hidden list all survive -
			// see internal/llm/models/purge.go for why each is spared.
			if a.app.CoderAgent != nil && a.app.CoderAgent.IsBusy() {
				return a, util.ReportWarn("finish or cancel the current turn before purging the model lists")
			}
			// The models the agents are on survive the purge — see the keep
			// parameter in models/purge.go.
			var inUse []models.ModelID
			for _, ag := range config.Get().Agents {
				inUse = append(inUse, ag.Model)
			}
			res := models.PurgeFetchedCatalogues(config.CacheBase(), inUse...)
			if res.RemovedModels == 0 && len(res.FilesDeleted) == 0 {
				return a, util.ReportInfo("nothing to purge - no downloaded model lists were present")
			}
			// GORILLA FIX (2026-08-21): say what came from a local endpoint,
			// separately. Those return by themselves on the next launch because
			// the connection is still configured, and a user who purged them to
			// clear the picker needs to know that BEFORE they restart and
			// conclude the purge did nothing.
			msgText := fmt.Sprintf(
				"cleared %d models, %d left. Your bookmarks, hidden list and the models your agents are on are untouched. Run /update to fetch fresh lists.",
				res.RemovedModels, res.Kept)
			// GORILLA FIX (2026-08-21): say which ones come BACK. Some of what a
			// purge clears ships inside the binary and is re-registered by an
			// init() on the next launch, so "purged" was the wrong word for it —
			// the picker shrinks now and is full again after a restart, with
			// nothing having said so. Reported here rather than quietly, because
			// someone who purged to shorten the list needs to know that BEFORE
			// they restart and conclude the command did nothing.
			if res.RemovedCompiled > 0 {
				msgText += fmt.Sprintf(
					" %d of them ship with the app and come back when you restart — /connection disables a provider for good, and H hides models permanently.",
					res.RemovedCompiled)
			}
			if res.RemovedLocal > 0 {
				msgText += fmt.Sprintf(
					" %d of them came from your configured endpoint(s) — those re-register on the next launch or /update; use /connection to disable an endpoint for good.",
					res.RemovedLocal)
			}
			return a, util.ReportInfo(msgText)

		case "update":
			// Refresh is a network round trip per provider, so it must not run
			// while a turn is in flight competing for the same link.
			if a.app.CoderAgent != nil && a.app.CoderAgent.IsBusy() {
				return a, util.ReportWarn("finish or cancel the current turn before refreshing the model lists")
			}
			return a, a.refreshModelCatalogues()

		case "connection":
			// GORILLA OVERRIDE (2026-08-20): /connection — the profile picker.
			// Dispatch happens through this switch, not the palette: a palette
			// registration alone leaves a typed `/connection` reported as an
			// unknown command (learned from /usage).
			if ReopenConnectionPicker == nil {
				return a, util.ReportWarn("the connection picker is not available in this build")
			}
			if a.app.CoderAgent != nil && a.app.CoderAgent.IsBusy() {
				return a, util.ReportWarn("finish or cancel the current turn before changing the connection profile")
			}
			return a, tea.Exec(portalExec{run: ReopenConnectionPicker}, func(err error) tea.Msg {
				if err != nil {
					return util.InfoMsg{Type: util.InfoTypeError, Msg: err.Error()}
				}
				msgText := ConnectionSwitchSummary()
				if msgText == "" {
					msgText = "Connection profile unchanged."
				}
				return util.InfoMsg{Type: util.InfoTypeInfo, Msg: msgText}
			})
		case "usage":
			// GORILLA OVERRIDE: /usage — Antigravity weekly quota. Typed commands
			// dispatch through this switch, NOT the command palette, so a palette
			// RegisterCommand alone left `/usage` reported as "Unknown command".
			return a, typedUsageCmd()
		case "login":
			// GORILLA OVERRIDE: /login — run the browser OAuth flow
			// to sign in with Google (Code Assist free tier).
			return a, a.runLoginFor(msg.Args)
		case "logout":
			// GORILLA OVERRIDE: /logout — drop stored OAuth creds
			// and clear the gemini-oauth provider from config.
			return a, a.runLogout()
		default:
			// GORILLA OVERRIDE: suggest, then point at the reference. The old
			// message recited a dozen command names regardless of what was typed,
			// which is the least useful moment to hand someone a full list.
			if s := commands.Suggest(msg.Name, 3); len(s) > 0 {
				return a, util.ReportWarn(fmt.Sprintf("Unknown command /%s — did you mean /%s?  (/help lists them all)",
					msg.Name, strings.Join(s, ", /")))
			}
			return a, util.ReportWarn(fmt.Sprintf("Unknown command /%s — type /help to see every command and what it does", msg.Name))
		}

	case dialog.CloseCommandHelpMsg:
		a.showCommandHelp = false
		return a, nil

	case dialog.CloseLoadoutDialogMsg:
		a.showLoadoutDialog = false
		return a, nil

	case dialog.CloseTasksDialogMsg:
		a.showTasksDialog = false
		return a, nil

	case pubsub.Event[agent.SubAgentInfo]:
		// GORILLA OVERRIDE: transparency — surface helper spawn/exit. The
		// event itself also triggers a re-render, keeping the /tasks list and
		// status-bar count live while they're on screen.
		if msg.Type == pubsub.CreatedEvent {
			// GORILLA FIX (2026-08-23): the label budget is the SCREEN, not 40.
			//
			// This was truncatePrompt(..., 40), a constant with no relationship
			// to the terminal. Reported from a 1519px window where the labels
			// still read "ADVERSARY - what breaks, l...": the number was never
			// about the screen, so a wide terminal bought nothing. Worse, the
			// status component truncates AGAIN to fit real columns, so the inner
			// 40 destroyed text that would have fitted and then handed the
			// result to something that would have cut it correctly anyway.
			//
			// The hint is reserved rather than the label, because "(/tasks to
			// view or kill)" is the actionable half. A label that runs out of
			// room loses words; a hint that runs out of room loses the only
			// instruction telling the user they can kill a runaway helper.
			//
			// The em-dashes went too. Directive 1, and this line renders once
			// per helper, so a ten-helper run put twenty of them on screen.
			cmds := []tea.Cmd{util.ReportInfo(fmt.Sprintf("🦍 helper %s spawned: %s  (/tasks to view or kill)",
				msg.Payload.ID, truncatePrompt(msg.Payload.Prompt, spawnLabelBudget(a.width, msg.Payload.ID))))}
			// Start the "still alive" heartbeat if it is not already ticking.
			if !a.heartbeatRunning {
				a.heartbeatRunning = true
				cmds = append(cmds, helperHeartbeatCmd())
			}
			return a, tea.Batch(cmds...)
		}
		return a, nil

	case loginURLMsg:
		// Render it, do not print it. A dialog is part of the frame, so it can be
		// dismissed and redrawn; a stdout write cannot be taken back.
		a.loginURL = msg.URL
		return a, nil

	case loginResultMsg:
		// The sign-in finished (either way), so retire the URL overlay.
		a.loginURL = ""
		if msg.err != nil {
			return a, util.ReportError(fmt.Errorf("login failed: %w", msg.err))
		}
		if msg.Provider != models.ProviderChatGPT {
			// Re-run config validation so the new OAuth creds are picked up
			cfg := config.Get()
			if cfg != nil {
				if _, ok := cfg.Providers[models.ProviderGeminiCA]; !ok {
					cfg.Providers[models.ProviderGeminiCA] = config.Provider{APIKey: "oauth-login"}
				}
			}
		}
		// GORILLA OVERRIDE: the line names the provider that was signed in to. It
		// used to say "Select a Gemini Code Assist model" after a ChatGPT sign-in.
		a.showModelDialog = true
		return a, tea.Batch(
			util.ReportInfo(loginDoneMessage(msg)),
			a.modelDialog.Init(),
		)

	case logoutDoneMsg:
		if msg.err != nil {
			return a, util.ReportError(fmt.Errorf("logout failed: %w", msg.err))
		}
		// Remove the gemini-oauth provider so it won't be used
		cfg := config.Get()
		if cfg != nil {
			delete(cfg.Providers, models.ProviderGeminiCA)
		}
		return a, util.ReportInfo(words.T("tui.signed_out", "Signed out. Use /login to sign in again, or type /model to pick a different provider."))

	case dialog.LoadoutChangedMsg:
		// Rebuild the coder agent's tools so toggles take effect now.
		// GORILLA OVERRIDE: this used to report the new token count
		// unconditionally. While a turn is in flight the system prompt cannot be
		// re-rendered, so the reported figure was not what the model would
		// actually receive on the current turn. Say so instead.
		deferred := a.app.ReloadCoderTools()
		return a, util.ReportInfo(withDeferredNote(
			fmt.Sprintf("Loadout: ~%d tokens/turn", config.LoadoutActiveTokens()), deferred))

	case dialog.ConfigChangedMsg:
		// GORILLA OVERRIDE: the single hot-apply path for every settings, roots
		// and prompt change. InvalidateCtx is set by anything that changes WHICH
		// files are in scope (workspace roots, contextPaths) — without it the
		// context cache holds and the change is invisible to the model.
		if msg.InvalidateCtx {
			prompt.InvalidateContextCache()
		}
		deferred := a.app.ReloadCoderTools()
		return a, util.ReportInfo(withDeferredNote(msg.Info, deferred))

	case chat.SessionSelectedMsg:
		a.selectedSession = msg
		a.sessionDialog.SetSelectedSession(msg.ID)

	case pubsub.Event[session.Session]:
		if msg.Type == pubsub.UpdatedEvent && msg.Payload.ID == a.selectedSession.ID {
			a.selectedSession = msg.Payload
		}
	case dialog.SessionSelectedMsg:
		a.showSessionDialog = false
		if a.currentPage == page.ChatPage {
			return a, util.CmdHandler(chat.SessionSelectedMsg(msg.Session))
		}
		return a, nil

	case dialog.CommandSelectedMsg:
		a.showCommandDialog = false
		// Execute the command handler if available
		if msg.Command.Handler != nil {
			return a, msg.Command.Handler(msg.Command)
		}
		return a, util.ReportInfo("Command selected: " + msg.Command.Title)

	case dialog.ShowMultiArgumentsDialogMsg:
		// Show multi-arguments dialog
		a.multiArgumentsDialog = dialog.NewMultiArgumentsDialogCmp(msg.CommandID, msg.Content, msg.ArgNames)
		a.showMultiArgumentsDialog = true
		return a, a.multiArgumentsDialog.Init()

	case dialog.CloseMultiArgumentsDialogMsg:
		// Close multi-arguments dialog
		a.showMultiArgumentsDialog = false

		// If submitted, replace all named arguments and run the command
		if msg.Submit {
			content := msg.Content

			// Replace each named argument with its value
			for name, value := range msg.Args {
				placeholder := "$" + name
				content = strings.ReplaceAll(content, placeholder, value)
			}

			// Execute the command with arguments
			return a, util.CmdHandler(dialog.CommandRunCustomMsg{
				Content: content,
				Args:    msg.Args,
			})
		}
		return a, nil

	case tea.KeyMsg:
		// esc closes an error still on the status bar, and keeps doing what it
		// did before (plan G4.5).
		if msg.Type == tea.KeyEsc && a.status != nil {
			a.status = a.status.DismissError()
		}
		// If multi-arguments dialog is open, let it handle the key press first
		if a.showMultiArgumentsDialog {
			args, cmd := a.multiArgumentsDialog.Update(msg)
			a.multiArgumentsDialog = args.(dialog.MultiArgumentsDialogCmp)
			return a, cmd
		}
		if a.showStepDetails {
			switch msg.String() {
			case "esc", "q", "ctrl+g":
				a.showStepDetails = false
			case "up", "k":
				if a.stepDetailsScroll > 0 {
					a.stepDetailsScroll--
				}
			case "down", "j":
				a.stepDetailsScroll++
			case "pgup", "b":
				a.stepDetailsScroll = max(0, a.stepDetailsScroll-10)
			case "pgdown", "f":
				a.stepDetailsScroll += 10
			}
			return a, nil
		}

		switch {

		case key.Matches(msg, keys.Quit):
			a.showQuit = !a.showQuit
			if a.showHelp {
				a.showHelp = false
			}
			if a.showSessionDialog {
				a.showSessionDialog = false
			}
			if a.showCommandDialog {
				a.showCommandDialog = false
			}
			if a.showFilepicker {
				a.showFilepicker = false
				a.filepicker.ToggleFilepicker(a.showFilepicker)
			}
			if a.showModelDialog {
				a.showModelDialog = false
			}
			if a.showLoadoutDialog {
				a.showLoadoutDialog = false
			}
			if a.showTasksDialog {
				a.showTasksDialog = false
			}
			if a.showConnectDialog {
				a.showConnectDialog = false
			}
			if a.showAddDirDialog {
				a.showAddDirDialog = false
			}
			if a.showExportDialog {
				a.showExportDialog = false
			}
			// NOT the sign-in overlay. Every other overlay here can simply be
			// reopened; the sign-in URL cannot — it would mean restarting /login.
			// So the quit key does not discard it. esc does, handled after the
			// dialog routing below.
			if a.showPromptsDialog {
				a.showPromptsDialog = false
			}
			if a.showResetDialog {
				a.showResetDialog = false
			}
			if a.showSettingsDialog {
				a.showSettingsDialog = false
			}
			if a.showMultiArgumentsDialog {
				a.showMultiArgumentsDialog = false
			}
			return a, nil
		case key.Matches(msg, keys.SwitchSession):
			// Not while the manager is open: it owns the keyboard, and this
			// binding would otherwise open the old switcher behind it. Found by
			// driving the real binary — tab in the manager appeared to do
			// nothing because this branch consumed the key first.
			if a.currentPage == page.ChatPage && !a.showQuit && !a.showPermissions && !a.showCommandDialog && !a.showSessionsMgr {
				// Load sessions and show the dialog
				// Load both views: the sessions started in this folder, and
				// every session. The dialog opens scoped to the current folder
				// and toggles locally, so one keypress switches without a
				// second query.
				ctx := context.Background()
				cwd := config.WorkingDirectory()
				all, err := a.app.Sessions.List(ctx)
				if err != nil {
					return a, util.ReportError(err)
				}
				scoped, err := a.app.Sessions.ListByDir(ctx, cwd)
				if err != nil {
					return a, util.ReportError(err)
				}
				if len(all) == 0 {
					return a, util.ReportWarn(words.T("tui.no_sessions", "No sessions available"))
				}
				a.sessionDialog.SetSessions(scoped, all, cwd)
				a.showSessionDialog = true
				return a, nil
			}
			return a, nil
		case key.Matches(msg, keys.Commands):
			if a.currentPage == page.ChatPage && !a.showQuit && !a.showPermissions && !a.showSessionDialog && !a.showThemeDialog && !a.showFilepicker {
				// Show commands dialog
				if len(a.commands) == 0 {
					return a, util.ReportWarn("No commands available")
				}
				a.commandDialog.SetCommands(a.commands)
				a.showCommandDialog = true
				return a, nil
			}
			return a, nil
		case key.Matches(msg, keys.Models):
			if a.showModelDialog {
				a.showModelDialog = false
				return a, nil
			}
			if a.currentPage == page.ChatPage && !a.showQuit && !a.showPermissions && !a.showSessionDialog && !a.showCommandDialog {
				a.modelDialog.Init()
				a.showModelDialog = true
				return a, nil
			}
			return a, nil
		case key.Matches(msg, keys.SwitchTheme):
			if !a.showQuit && !a.showPermissions && !a.showSessionDialog && !a.showCommandDialog {
				// Show theme switcher dialog
				a.showThemeDialog = true
				// Theme list is dynamically loaded by the dialog component
				return a, a.themeDialog.Init()
			}
			return a, nil
		case key.Matches(msg, keys.CycleMode):
			if !a.showQuit && !a.showPermissions && !a.showSessionDialog && !a.showCommandDialog && !a.showThemeDialog {
				return a, a.setPermissionMode(config.NextPermissionMode(config.PermissionMode()))
			}
			return a, nil
		case key.Matches(msg, keys.CopyTranscript):
			return a, a.copyTranscript()
		case key.Matches(msg, keys.StepDetails):
			if a.showStepDetails {
				a.showStepDetails = false
				return a, nil
			}
			if a.currentPage == page.ChatPage && !a.showQuit && !a.showPermissions && !a.showSessionDialog && !a.showCommandDialog && !a.showModelDialog && !a.showThemeDialog {
				a.openStepDetails()
				return a, nil
			}
			return a, nil
		// GORILLA FIX (2026-09-01): Ctrl+Y must not turn mouse tracking ON.
		//
		// This pairing was written for the alternate screen. Outside it we
		// never ask for mouse events in the first place (mouseOption in
		// cmd/root.go skips WithMouseCellMotion precisely so that dragging to
		// select keeps working). So the first Ctrl+Y disabled tracking that
		// was never on, and the SECOND one enabled it — breaking the drag
		// selection that had worked by default, while reporting the opposite.
		// Someone hunting for a way to copy text is exactly the person who
		// presses this key.
		case key.Matches(msg, keys.ToggleSelection):
			if a.scrollback {
				return a, util.ReportInfo("Selection is already native here — drag with the mouse to select, then press Enter to copy. Ctrl+A copies the whole conversation.")
			}
			a.selectionMode = !a.selectionMode
			if a.selectionMode {
				fmt.Print("\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1006l")
				return a, util.ReportInfo("Selection mode ENABLED: Native mouse drag selection active")
			}
			fmt.Print("\x1b[?1000h\x1b[?1002h\x1b[?1006h")
			return a, util.ReportInfo("Selection mode DISABLED: TUI mouse scrolling active")
		case isReturnKey(msg, a.currentPage == page.LogsPage):
			if msg.String() == quitKey {
				if a.currentPage == page.LogsPage {
					return a, a.moveToPage(page.ChatPage)
				}
			} else if !a.filepicker.IsCWDFocused() {
				if a.showQuit {
					a.showQuit = !a.showQuit
					return a, nil
				}
				if a.showHelp {
					a.showHelp = !a.showHelp
					return a, nil
				}
				if a.showResearchDialog {
					a.showResearchDialog = false
					return a, nil
				}
				if a.showOsintDialog {
					a.showOsintDialog = false
					return a, nil
				}
				if a.showOsintPage {
					a.showOsintPage = false
					return a, nil
				}
				if a.showInfoPage {
					a.showInfoPage = false
					return a, nil
				}
				if a.showArsenal {
					a.showArsenal = false
					return a, nil
				}
				if a.showInitDialog {
					a.showInitDialog = false
					// Mark the project as initialized without running the command
					if err := config.MarkProjectInitialized(); err != nil {
						return a, util.ReportError(err)
					}
					return a, nil
				}
				if a.showFilepicker {
					a.showFilepicker = false
					a.filepicker.ToggleFilepicker(a.showFilepicker)
					return a, nil
				}
				if a.currentPage == page.LogsPage {
					return a, a.moveToPage(page.ChatPage)
				}
			}
		case key.Matches(msg, keys.Logs):
			return a, a.moveToPage(page.LogsPage)

		case key.Matches(msg, keys.Help):
			if a.showQuit {
				return a, nil
			}
			a.showHelp = !a.showHelp
			return a, nil
		case key.Matches(msg, keys.Filepicker):
			a.showFilepicker = !a.showFilepicker
			a.filepicker.ToggleFilepicker(a.showFilepicker)
			return a, nil
		}
	default:
		f, filepickerCmd := a.filepicker.Update(msg)
		a.filepicker = f.(dialog.FilepickerCmp)
		cmds = append(cmds, filepickerCmd)

	}

	if a.showFilepicker {
		f, filepickerCmd := a.filepicker.Update(msg)
		a.filepicker = f.(dialog.FilepickerCmp)
		cmds = append(cmds, filepickerCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showQuit {
		q, quitCmd := a.quit.Update(msg)
		a.quit = q.(dialog.QuitDialog)
		cmds = append(cmds, quitCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}
	if a.showPermissions {
		d, permissionsCmd := a.permissions.Update(msg)
		a.permissions = d.(dialog.PermissionDialogCmp)
		cmds = append(cmds, permissionsCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showSessionDialog {
		d, sessionCmd := a.sessionDialog.Update(msg)
		a.sessionDialog = d.(dialog.SessionDialog)
		cmds = append(cmds, sessionCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showCommandDialog {
		d, commandCmd := a.commandDialog.Update(msg)
		a.commandDialog = d.(dialog.CommandDialog)
		cmds = append(cmds, commandCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showModelDialog {
		d, modelCmd := a.modelDialog.Update(msg)
		a.modelDialog = d.(dialog.ModelDialog)
		cmds = append(cmds, modelCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showLoadoutDialog {
		d, loadoutCmd := a.loadoutDialog.Update(msg)
		a.loadoutDialog = d.(dialog.LoadoutDialog)
		cmds = append(cmds, loadoutCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showTasksDialog {
		d, tasksCmd := a.tasksDialog.Update(msg)
		a.tasksDialog = d.(dialog.TasksDialog)
		cmds = append(cmds, tasksCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showCommandHelp {
		d, helpCmd := a.commandHelp.Update(msg)
		a.commandHelp = d.(dialog.CommandHelpDialog)
		return a, helpCmd
	}

	if a.showExportDialog {
		d, exportCmd := a.exportDialog.Update(msg)
		a.exportDialog = d.(dialog.ExportDialog)
		cmds = append(cmds, exportCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showAddDirDialog {
		d, addDirCmd := a.addDirDialog.Update(msg)
		a.addDirDialog = d.(dialog.AddDirDialog)
		cmds = append(cmds, addDirCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showPromptsDialog {
		d, promptsCmd := a.promptsDialog.Update(msg)
		a.promptsDialog = d.(dialog.PromptsDialog)
		cmds = append(cmds, promptsCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showResetDialog {
		d, resetCmd := a.resetDialog.Update(msg)
		a.resetDialog = d.(dialog.ResetDialog)
		cmds = append(cmds, resetCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showSettingsDialog {
		d, settingsCmd := a.settingsDialog.Update(msg)
		a.settingsDialog = d.(dialog.SettingsDialog)
		cmds = append(cmds, settingsCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showConnectDialog {
		d, connectCmd := a.connectDialog.Update(msg)
		a.connectDialog = d.(dialog.ConnectDialog)
		cmds = append(cmds, connectCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showResearchDialog {
		d, rCmd := a.researchDialog.Update(msg)
		a.researchDialog = d.(dialog.ResearchDialogCmp)
		cmds = append(cmds, rCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showOsintDialog {
		d, oCmd := a.osintDialog.Update(msg)
		a.osintDialog = d.(dialog.OsintDialogCmp)
		cmds = append(cmds, oCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showSessionsMgr {
		d, sCmd := a.sessionsMgr.Update(msg)
		a.sessionsMgr = d.(dialog.SessionsCmp)
		cmds = append(cmds, sCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showOsintRecover {
		d, rCmd := a.osintRecover.Update(msg)
		a.osintRecover = d.(dialog.OsintRecoverCmp)
		cmds = append(cmds, rCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showOsintPage {
		d, pCmd := a.osintPage.Update(msg)
		a.osintPage = d.(dialog.OsintPageCmp)
		cmds = append(cmds, pCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showInfoPage {
		d, iCmd := a.infoPage.Update(msg)
		a.infoPage = d.(dialog.InfoPageCmp)
		cmds = append(cmds, iCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showArsenal {
		d, aCmd := a.arsenalPage.Update(msg)
		a.arsenalPage = d.(dialog.ArsenalCmp)
		cmds = append(cmds, aCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showModelFollowDialog {
		d, fCmd := a.modelFollowDialog.Update(msg)
		a.modelFollowDialog = d.(dialog.ModelFollowDialogCmp)
		cmds = append(cmds, fCmd)
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.installOffer.Open() {
		if key, ok := msg.(tea.KeyMsg); ok {
			offer := a.installOffer.Offer
			next, install, _ := a.installOffer.Key(key, time.Now())
			a.installOffer = next
			if install {
				cmds = append(cmds, runInstall(offer))
			}
			return a, tea.Batch(cmds...)
		}
	}

	if a.showInitDialog {
		d, initCmd := a.initDialog.Update(msg)
		a.initDialog = d.(dialog.InitDialogCmp)
		cmds = append(cmds, initCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	if a.showThemeDialog {
		d, themeCmd := a.themeDialog.Update(msg)
		a.themeDialog = d.(dialog.ThemeDialog)
		cmds = append(cmds, themeCmd)
		// Only block key messages send all other messages down
		if _, ok := msg.(tea.KeyMsg); ok {
			return a, tea.Batch(cmds...)
		}
	}

	// GORILLA OVERRIDE: dismiss the sign-in overlay.
	//
	// Placed HERE, after every dialog's routing block, deliberately. Each of those
	// blocks returns early for a key message when its dialog is open, so reaching
	// this line proves no dialog wanted the key — which gives a deliberately
	// opened dialog first claim on esc, and makes any dialog added later take
	// precedence automatically without touching this code.
	//
	// The first attempt at this put the clear inside the `keys.Quit` branch, so
	// esc never reached it and the overlay could not be dismissed at all.
	if a.tryDismissLoginOverlay(msg) {
		return a, tea.Batch(cmds...)
	}

	s, _ := a.status.Update(msg)
	a.status = s.(core.StatusCmp)
	a.pages[a.currentPage], cmd = a.pages[a.currentPage].Update(msg)
	cmds = append(cmds, cmd)
	return a, tea.Batch(cmds...)
}

// truncatePrompt shortens a helper's prompt for one-line toasts/labels.
func truncatePrompt(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max < 1 {
		return "..."
	}
	return string(r[:max-3]) + styles.Ellipsis
}

// RegisterCommand adds a command to the command dialog
// setPermissionMode persists the standing mode and says, every time, what
// has just been handed over — the one message that must never be skipped.
func (a appModel) setPermissionMode(mode string) tea.Cmd {
	if err := config.SetPermissionMode(mode); err != nil {
		return util.ReportError(err)
	}
	return reportPermissionMode(mode)
}

func reportPermissionMode(mode string) tea.Cmd {
	text := fmt.Sprintf("Permission mode: %s — %s", mode, config.PermissionModeLayman(mode))
	if mode == config.PermissionAuto {
		// Info, not Warn: a warning is drawn untruncated and pushed the AUTO
		// chip off the end of the status line (measured on Windows console).
		// The red chip beside it is the standing warning.
		return util.ReportInfo(text + ". Persisted: every conversation runs this way until you change it.")
	}
	return util.ReportInfo(text)
}

// handlePlanCommand implements /plan, /plan <task>, /plan go, and /plan off.
// Kept out of the slash-command switch in Update so its subcommand cases are
// not misread as top-level slash commands by internal/commands/registry_test.go.
func (a appModel) handlePlanCommand(rawArgs string) (tea.Model, tea.Cmd) {
	arg := strings.TrimSpace(rawArgs)
	lower := strings.ToLower(arg)
	busy := a.selectedSession.ID != "" && a.app.CoderAgent.IsSessionBusy(a.selectedSession.ID)
	switch lower {
	case "off", "stop", "exit", "cancel":
		return a, reportPermissionMode(config.LeavePlanMode())
	case "go", "approve", "execute":
		if busy {
			return a, util.ReportWarn("Wait for the current turn to finish before executing the plan.")
		}
		modeCmd := reportPermissionMode(config.LeavePlanMode())
		execPrompt := "Plan approved. Execute the numbered plan above strictly step by step, in order, without deviating or adding unrequested changes."
		return a, tea.Batch(modeCmd, util.CmdHandler(chat.SendMsg{Text: execPrompt}))
	}
	modeCmd := a.setPermissionMode(config.PermissionPlan)
	if arg == "" {
		note := "PLAN MODE ON — the AI may read, search and inspect freely (shell reads, files, screenshots/OCR) and may write the plan file, but changes nothing else. Type /plan <task> to plan a job, /plan go to approve and execute, or /plan off to leave plan mode."
		if busy {
			note += " The running turn carries on."
		}
		return a, tea.Batch(modeCmd, util.ReportInfoEcho(note))
	}
	return a, tea.Batch(modeCmd, util.CmdHandler(chat.SendMsg{Text: arg}))
}

func (a *appModel) RegisterCommand(cmd dialog.Command) {
	a.commands = append(a.commands, cmd)
}

func (a *appModel) findCommand(id string) (dialog.Command, bool) {
	for _, cmd := range a.commands {
		if cmd.ID == id {
			return cmd, true
		}
	}
	return dialog.Command{}, false
}

func (a *appModel) moveToPage(pageID page.PageID) tea.Cmd {
	if a.app.CoderAgent.IsBusy() {
		// For now we don't move to any page if the agent is busy
		return util.ReportWarn("Agent is busy, please wait...")
	}

	var cmds []tea.Cmd
	if _, ok := a.loadedPages[pageID]; !ok {
		cmd := a.pages[pageID].Init()
		cmds = append(cmds, cmd)
		a.loadedPages[pageID] = true
	}
	a.previousPage = a.currentPage
	a.currentPage = pageID
	if sizable, ok := a.pages[a.currentPage].(layout.Sizeable); ok {
		cmd := sizable.SetSize(a.width, a.height)
		cmds = append(cmds, cmd)
	}

	return tea.Batch(cmds...)
}

// footerView is the whole frame when the conversation lives in the terminal's
// scrollback: the prompt, a capped preview of any reply in flight, and the status
// line. Everything settled has already been printed and is the terminal's to
// scroll, select and copy.
//
// It must stay shorter than the window. Outside the alternate screen bubbletea
// erases its previous frame by walking the cursor up by the number of LOGICAL
// lines it last drew; if the frame is taller than the window, the lines that
// scrolled off are not where that count believes they are and every later erase
// lands wrong — one stale copy per redraw, which is the failure the startup
// picker demonstrated before it was moved.
func (a appModel) footerView() string {
	type footerer interface{ FooterView(maxRows int) string }

	status := a.status.View()
	page, ok := a.pages[a.currentPage].(footerer)
	if !ok {
		// A page with nothing to contribute (the log viewer) still needs its status
		// line, and drawing its full body inline would be the very overflow this
		// mode exists to avoid.
		return status
	}

	// Give the prompt every row available above the status bar. The old policy
	// used half the window as a fixed budget, which made a long message scroll
	// out of sight even when the terminal had plenty of unused rows. The editor
	// already clamps itself to this budget and the final frame is still bounded
	// by the terminal height, so an arbitrary half-window ceiling is unnecessary.
	statusRows := lipgloss.Height(status)
	if statusRows < 1 {
		statusRows = 1
	}
	// G5.1: the live token meter is a line of its own under the status bar. The
	// row is reserved whenever the meter is on, empty or not, so the frame keeps
	// its height between turns.
	meter, meterOn := "", false
	if mp, ok := a.pages[a.currentPage].(chat.MeterFooter); ok {
		meter, meterOn = mp.MeterView(a.width)
	}
	if meterOn {
		statusRows++
	}
	budget := a.height - statusRows
	if budget < chat.FooterReservedRows+1 {
		budget = chat.FooterReservedRows + 1
	}
	parts := []string{page.FooterView(budget)}
	if meterOn {
		if meter == "" {
			meter = " "
		}
		// The dedicated speed bar sits directly above the status bar.
		parts = append(parts, meter)
	}
	parts = append(parts, status)
	return clampToWidth(lipgloss.JoinVertical(lipgloss.Top, parts...), a.width)
}

// clampToWidth truncates every line of the frame to the terminal width.
//
// GORILLA FIX — this is the root cause of the footer "marching down the screen
// and jumping back up", found 2026-07-30 by driving a real bubbletea program
// headlessly and replaying its output through a terminal emulator
// (internal/tui/inline/scroll_boundary_test.go).
//
// Bubbletea's inline renderer erases its previous frame by moving the cursor UP
// by the number of LOGICAL lines it last drew. A line wider than the terminal
// occupies TWO physical rows but counts as one logical line, so the erase
// under-reaches by one row per wrapped line, every render. The un-erased rows
// are left stranded in the output as footer debris and the frame drifts.
//
// Measured: a single over-wide footer line strands an orphaned fragment in the
// middle of the printed transcript.
//
// It has to be fixed HERE rather than in each component. The footer is built
// from the working indicator, the editor, the session info line and the status
// bar, and every one of them uses lipgloss Width(), which WRAPS rather than
// truncates (already a documented trap in CLAUDE.md — the symptom of an
// over-long string is extra HEIGHT, not extra width). Fixing them one at a time
// leaves the invariant one careless Render() away from breaking again. One choke
// point, one rule: nothing in the frame is ever wider than the terminal.
func clampToWidth(view string, width int) string {
	if width <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	for i, l := range lines {
		if ansi.StringWidth(l) > width {
			lines[i] = ansi.Truncate(l, width, "")
		}
	}
	return strings.Join(lines, "\n")
}

// usableWidth is the width every component lays out to: the terminal's
// columns minus one. The last column is never drawn in.
//
// GORILLA FIX (2026-10-23, MacBook Air, macOS 10.13 Terminal.app at 167x39
// and 169x33): clampToWidth already kept every line within the terminal, but
// "within" meant up to AND INCLUDING the last column, and the status bar, the
// divider and every editor row were padded to exactly that width. A character
// written in the last column leaves the cursor in the terminal's wrap state
// (Terminal.app wraps it to the next row). bubbletea's inline renderer then
// moves up by the number of LOGICAL lines it drew and paints without a
// carriage return, so every redraw started a row too low or a column off: the
// old input rows stayed on screen (" > h", " > he", " > hel", two cursor
// blocks), the status bar was pushed off the bottom, and the banner printed
// above the frame started mid-row ("orilla OpenCode" with a lone "G" in the
// last column). Reproduced headlessly in internal/tui/inline/macos_air_test.go.
//
// Taking the column off at the SOURCE, before the size reaches any component,
// is the same reasoning as clampToWidth being one choke point: twenty
// components each subtracting one is twenty chances to forget.
func usableWidth(cols int) int {
	if cols > 1 {
		return cols - 1
	}
	return cols
}

// printAbove is tea.Println with a leading carriage return, the same fix as
// printLine in components/chat/printer.go: the renderer writes queued lines
// straight after moving the cursor up, without returning to column 0, so the
// first printed line starts wherever the previous frame left the cursor. The
// banner was printed without it and started at column 41 of a 167-column
// window in the headless reproduction.
func printAbove(text string) tea.Cmd {
	return tea.Println("\r" + text)
}

// placeOverlay composites one dialog onto the frame, centred, growing the canvas
// when the dialog does not fit.
//
// GORILLA FIX (2026-09-01): this replaced twenty-eight hand-copied blocks that
// each recomputed the same centring arithmetic. They were identical, so a fix
// applied to one of them was a fix applied to one twenty-eighth of the program.
//
// The growth is the point. PlaceOverlay CLAMPS an overlay to its background, so
// a canvas shorter than the dialog silently truncates it — and in scrollback
// mode the canvas is deliberately short, because it is only the footer. Growing
// upward keeps the footer at the bottom, where the cursor belongs, and puts the
// dialog directly above it: the frame is then exactly as tall as the dialog
// needs, and the printed conversation above it stays on screen.
//
// Growing an INLINE frame is safe. The extra rows scroll the conversation up
// into the terminal's own scrollback, intact, and shrinking back erases only
// rows the frame itself drew. That is the whole reason dialogs no longer switch
// to the alternate screen — see bufferCmd in overlay_state.go.
func (a appModel) placeOverlay(overlay, bg string) string {
	return a.placeOverlayShadow(overlay, bg, true)
}

// placeOverlayShadow is placeOverlay with the drop shadow chosen by the caller.
//
// GORILLA FIX (2026-10-23): the permission dialog is drawn WITHOUT a shadow.
// The shadow is one row taller and one column wider than the dialog, and in
// the inline (scrollback) layout that extra row lands on the first real row
// under the dialog: on the MacBook Air the rows behind it read "Waiting for
// to", with a grey block beside and below the box (screenshots air-2026-10-23
// 015446, 015712, 021438). Reproduced headlessly in
// TestThePermissionDialogLeavesTheRowsAroundItAlone.
// settlePermission removes a settled question: from the queue, or from the
// screen, showing the next queued one if there is one.
func (a *appModel) settlePermission(id string) tea.Cmd {
	for i, p := range a.permissionQueue {
		if p.ID == id {
			a.permissionQueue = append(a.permissionQueue[:i], a.permissionQueue[i+1:]...)
			return nil
		}
	}
	if !a.showPermissions || a.permissions.Current().ID != id {
		return nil
	}
	if len(a.permissionQueue) > 0 {
		next := a.permissionQueue[0]
		a.permissionQueue = a.permissionQueue[1:]
		return a.permissions.SetPermissions(next)
	}
	a.showPermissions = false
	return nil
}

// placePermissionDialog draws the permission dialog: no shadow (see below).
func (a appModel) placePermissionDialog(overlay, bg string) string {
	return a.placeOverlayShadow(overlay, bg, false)
}

func (a appModel) placeOverlayShadow(overlay, bg string, shadow bool) string {
	oh := lipgloss.Height(overlay)

	width := a.width
	if width <= 0 {
		width = lipgloss.Width(bg)
	}

	if a.scrollback {
		// Grow by the dialog's FULL height and sit it at the top, so the footer
		// keeps the rows below it. Growing by only the shortfall would centre the
		// dialog in a canvas the footer already occupies and draw over it, taking
		// the prompt and the session numbers off screen for as long as the dialog
		// was up.
		//
		// P54: row 0 of the canvas is the notification row (layout.Plan.Notice).
		// The dialog starts under it, so "Model set to ..." never lands on the
		// dialog's top border.
		plan := layout.NewPlan(width, oh+1+lipgloss.Height(bg)+1)
		r := plan.PlaceDialog(lipgloss.Width(overlay), oh)
		r.Y = plan.Notice.Bottom()
		return layout.PlaceOverlay(r.X, r.Y, overlay, strings.Repeat("\n", oh+plan.Notice.Bottom())+bg, shadow)
	}

	// On the alternate screen the canvas is already a whole screen, so the
	// dialog is centred in the area the plan leaves it (under the notice row).
	plan := layout.NewPlan(width, lipgloss.Height(bg))
	r := plan.PlaceDialog(lipgloss.Width(overlay), oh)
	return layout.PlaceOverlay(r.X, r.Y, overlay, bg, shadow)
}

func (a appModel) View() string {
	if !a.scrollback {
		return a.view()
	}
	return a.frames.frame(a.view(), a.width)
}

func (a appModel) view() string {
	// GORILLA OVERRIDE: with the alternate screen off and no dialog open, the frame
	// is only the footer. Rendering the full-screen layout here would paint a whole
	// window's worth of panels on top of text already printed to the terminal, and
	// none of it could be erased cleanly.
	if a.scrollback && !a.anyOverlayOpen() {
		return a.footerView()
	}

	// GORILLA FIX (2026-09-01): in scrollback mode the canvas under a dialog is
	// the FOOTER, not the page.
	//
	// The conversation here is PRINTED into the terminal, not drawn, so the
	// page's message area is empty by construction. Rendering the page under a
	// dialog therefore paints a screen of blank over text the user can still
	// see, which is exactly what the owner reported on 2026-09-01.
	//
	// The old answer was to switch to the alternate screen for the duration.
	// That is what destroyed the transcript: bubbletea tracks linesRendered
	// across BOTH buffers and never resets it on exit, so the tall alt-screen
	// frame made the next inline erase walk sixty-odd rows up into the printed
	// conversation. See TO.DO.TO.FIX/BUG-ALTSCREEN-ERASE.md.
	//
	// placeOverlay grows this canvas to whatever the dialog needs and no
	// further, so a short dialog leaves the conversation visible above it and a
	// full-screen one (/arsenal, /osint) still gets its whole screen.
	var appView string
	if a.scrollback {
		appView = a.footerView()
	} else {
		appView = lipgloss.JoinVertical(lipgloss.Top,
			a.pages[a.currentPage].View(),
			a.status.View(),
		)
	}

	// GORILLA FIX (2026-08-19), from a screenshot of a real run: pad the
	// background to the terminal height BEFORE compositing any overlay.
	//
	// PlaceOverlay clamps an overlay to the background's height — deliberately,
	// so a dialog can never be taller than what it sits on. In scrollback mode
	// the background is just the chat page plus the status bar, which is short,
	// so a FULL-SCREEN page (/arsenal, /osint) had its bottom rows and its
	// bottom border silently cut off. The page was correct; the canvas it was
	// painted on was smaller than the screen.
	//
	// This is the mirror image of the bug the clamp exists to prevent, and it
	// only appears in scrollback mode — which is the mode this project steers
	// older machines toward, so it is the mode most users are in.
	if !a.scrollback && a.height > 0 {
		if h := lipgloss.Height(appView); h < a.height {
			appView += strings.Repeat("\n", a.height-h)
		}
	}

	// Show compacting status overlay
	if a.isCompacting {
		t := theme.CurrentTheme()
		style := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.BorderFocused()).
			BorderBackground(styles.PanelBackground()).
			Padding(1, 2).
			Background(styles.PanelBackground()).
			Foreground(t.Text())

		overlay := style.Render("Summarizing\n" + a.compactingMessage)
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showHelp {
		bindings := layout.KeyMapToSlice(keys)
		if p, ok := a.pages[a.currentPage].(layout.Bindings); ok {
			bindings = append(bindings, p.BindingKeys()...)
		}
		if a.showPermissions {
			bindings = append(bindings, a.permissions.BindingKeys()...)
		}
		if a.currentPage == page.LogsPage {
			bindings = append(bindings, logsKeyReturnKey)
		}
		if !a.app.CoderAgent.IsBusy() {
			bindings = append(bindings, helpEsc)
		}
		a.help.SetBindings(bindings)

		overlay := a.help.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showSessionDialog {
		overlay := a.sessionDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showModelDialog {
		overlay := a.modelDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showLoadoutDialog {
		overlay := a.loadoutDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showTasksDialog {
		overlay := a.tasksDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showCommandHelp {
		overlay := a.commandHelp.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showStepDetails {
		overlay := a.stepDetailsOverlay()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.loginURL != "" {
		overlay := a.loginURLOverlay()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showExportDialog {
		overlay := a.exportDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showAddDirDialog {
		overlay := a.addDirDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showPromptsDialog {
		overlay := a.promptsDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showResetDialog {
		overlay := a.resetDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showSettingsDialog {
		overlay := a.settingsDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showConnectDialog {
		overlay := a.connectDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showCommandDialog {
		overlay := a.commandDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showModelFollowDialog {
		overlay := a.modelFollowDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showResearchDialog {
		overlay := a.researchDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showOsintDialog {
		overlay := a.osintDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showSessionsMgr {
		overlay := a.sessionsMgr.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showOsintRecover {
		overlay := a.osintRecover.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showOsintPage {
		overlay := a.osintPage.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showInfoPage {
		overlay := a.infoPage.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showArsenal {
		overlay := a.arsenalPage.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.installOffer.Open() {
		appView = a.placeOverlay(a.installOffer.View(a.width), appView)
	}

	if a.showInitDialog {
		overlay := a.initDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showThemeDialog {
		overlay := a.themeDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showMultiArgumentsDialog {
		overlay := a.multiArgumentsDialog.View()
		appView = a.placeOverlay(overlay, appView)
	}

	// GORILLA OVERRIDE (2026-08-23): THE LAST THREE OVERLAYS ARE DRAWN IN REVERSE
	// KEY-PRIORITY ORDER, and that is the whole point of them being here.
	//
	// The bug, reported twice by the owner: with `/tasks` open, tab and esc did
	// nothing. His words: "the tab button will not allow you to switch anything as
	// long as your /tasks list is wide enough to cover the buttons of the prompt
	// underneath. You have to wait for some of the tasks to finish so the tasks
	// window gets narrower and narrower and it exposes the buttons underneath, and
	// it is only then when TAB begins to work."
	//
	// The cause was an inversion between two orders in this file. In Update, a
	// visible permission dialog swallows every KeyMsg and returns, so it owns the
	// keyboard ahead of `/tasks`. In View, it used to be drawn FIRST of sixteen
	// overlays, so every one of them painted over it. The dialog eating the
	// keystrokes was underneath the dialog the user could see.
	//
	// Permissions is the only overlay that ARRIVES UNBIDDEN. Every other one is
	// opened by a keystroke, and cannot be opened while permissions is blocking
	// the keyboard. So a permission prompt lands on top of whatever was already
	// open, and it must be drawn there too.
	//
	// The order below is the exact reverse of the key-handling order at the top of
	// Update (filepicker, quit, permissions): last drawn is topmost, so the
	// highest key priority ends up on top. Keeping quit and filepicker ABOVE
	// permissions is deliberate rather than incidental: they outrank it for keys,
	// and ctrl+c must keep working while a permission is pending.
	//
	// Pinned by TestBlockingOverlaysAreDrawnInReverseKeyOrder.
	if a.showPermissions {
		overlay := a.permissions.View()
		appView = a.placePermissionDialog(overlay, appView)
	}

	if a.showQuit {
		overlay := a.quit.View()
		appView = a.placeOverlay(overlay, appView)
	}

	if a.showFilepicker {
		overlay := a.filepicker.View()
		appView = a.placeOverlay(overlay, appView)

	}

	return appView
}

// runningProgram is the live tea.Program, recorded by SetProgram so a
// background goroutine can push a message into the event loop.
//
// GORILLA OVERRIDE: needed because the OAuth flow has to report its URL WHILE it
// blocks waiting for the browser callback — there is no return value to carry it.
// It used to fmt.Println the URL onto the screen Bubble Tea owns, which no redraw
// could clear, so the sign-in URL stayed burned across the interface for the rest
// of the session.
var runningProgram atomic.Pointer[tea.Program]

// SetProgram records the running program. Call it once, immediately after
// tea.NewProgram and before Run.
func SetProgram(p *tea.Program) { runningProgram.Store(p) }

func New(app *app.App) tea.Model {
	startPage := page.ChatPage
	model := &appModel{
		frames:         &frameTracker{},
		currentPage:    startPage,
		loadedPages:    make(map[page.PageID]bool),
		status:         core.NewStatusCmp(app.LSPClients),
		help:           dialog.NewHelpCmp(),
		quit:           dialog.NewQuitCmp(),
		sessionDialog:  dialog.NewSessionDialogCmp(),
		commandDialog:  dialog.NewCommandDialogCmp(),
		commandHelp:    dialog.NewCommandHelpCmp(),
		modelDialog:    dialog.NewModelDialogCmp(),
		connectDialog:  dialog.NewConnectDialogCmp(),
		addDirDialog:   dialog.NewAddDirDialogCmp(),
		exportDialog:   dialog.NewExportDialogCmp(),
		promptsDialog:  dialog.NewPromptsDialogCmp(),
		resetDialog:    dialog.NewResetDialogCmp(),
		settingsDialog: dialog.NewSettingsDialogCmp(),
		loadoutDialog:  dialog.NewLoadoutDialogCmp(),
		tasksDialog:    dialog.NewTasksDialogCmp(),
		permissions:    dialog.NewPermissionDialogCmp(),
		initDialog:     dialog.NewInitDialogCmp(),
		themeDialog:    dialog.NewThemeDialogCmp(),
		app:            app,
		// GORILLA OVERRIDE: read once. The buffer is chosen when the program starts,
		// so this cannot change mid-session, and a View() that re-read it every frame
		// could start drawing a full screen over text it had already printed.
		scrollback: !config.AlternateScreenEnabled(),
		commands:   []dialog.Command{},
		pages: map[page.PageID]tea.Model{
			page.ChatPage: page.NewChatPage(app),
			page.LogsPage: page.NewLogsPage(),
		},
		filepicker: dialog.NewFilepickerCmp(app),
	}

	model.RegisterCommand(dialog.Command{
		ID:          "init",
		Title:       "Initialize Project",
		Description: "Create/Update the OpenCode.md memory file",
		Handler: func(cmd dialog.Command) tea.Cmd {
			prompt := `Please analyze this codebase and create a OpenCode.md file containing:
1. Build/lint/test commands - especially for running a single test
2. Code style guidelines including imports, formatting, types, naming conventions, error handling, etc.

The file you create will be given to agentic coding agents (such as yourself) that operate in this repository. Make it about 20 lines long.
If there's already a opencode.md, improve it.
If there are Cursor rules (in .cursor/rules/ or .cursorrules) or Copilot rules (in .github/copilot-instructions.md), make sure to include them.`
			return tea.Batch(
				util.CmdHandler(chat.SendMsg{
					Text: prompt,
				}),
			)
		},
	})

	model.RegisterCommand(dialog.Command{
		ID:          "compact",
		Title:       "Compact Session",
		Description: "Summarize the current session and create a new one with the summary",
		Handler: func(cmd dialog.Command) tea.Cmd {
			return func() tea.Msg {
				return startCompactSessionMsg{}
			}
		},
	})
	// GORILLA OVERRIDE: /usage shows the Antigravity free-tier weekly quota
	// (agy's /usage screen, condensed to one status line). The fetch runs inside
	// the returned tea.Cmd's goroutine, so the network call never blocks the UI,
	// and the result comes back as an InfoMsg — never printed onto the screen
	// Bubble Tea owns.
	model.RegisterCommand(dialog.Command{
		ID:          "usage",
		Title:       "Antigravity Usage",
		Description: "Show your quota and provider balances (Antigravity, DeepSeek, OpenRouter)",
		Handler: func(cmd dialog.Command) tea.Cmd {
			return antigravityUsageCmd(false)
		},
	})

	// Load custom commands
	customCommands, err := dialog.LoadCustomCommands()
	if err != nil {
		logging.Warn("Failed to load custom commands", "error", err)
	} else {
		for _, cmd := range customCommands {
			model.RegisterCommand(cmd)
		}
	}

	return model
}

// ---- login / logout --------------------------------------------------------

type loginResultMsg struct {
	Email string
	// Provider is who was signed in to. Empty means Gemini Code Assist, the
	// original /login flow.
	Provider models.ModelProvider
	// Plan and Models are filled for a ChatGPT sign-in only.
	Plan   string
	Models int
	err    error
}

// loginDoneMessage is the line shown after /login. It names the provider that
// was signed in to, and for ChatGPT it says which plan the account is on, since
// the plan decides how many models the backend offers.
func loginDoneMessage(msg loginResultMsg) string {
	who := msg.Email
	if msg.Provider == models.ProviderChatGPT {
		if who == "" {
			who = "your ChatGPT account"
		}
		plan := msg.Plan
		if plan == "" {
			plan = "unknown"
		}
		line := fmt.Sprintf("Signed in to ChatGPT as %s (plan: %s).", who, plan)
		if msg.Models > 0 {
			line += fmt.Sprintf(" %d models available.", msg.Models)
		}
		if n := models.ChatGPTPlanNotice(plan); n != "" {
			line += " " + n
		}
		return line + " Select a ChatGPT model to begin."
	}
	return fmt.Sprintf("Signed in to Gemini Code Assist as %s. Select a Gemini Code Assist model to begin.", who)
}

// loginURLMsg carries the sign-in URL out of the OAuth flow so the TUI can
// render it. GORILLA OVERRIDE: the flow used to fmt.Println it straight onto the
// screen Bubble Tea owns, which no redraw could ever clear.
type loginURLMsg struct {
	URL string
}

type logoutDoneMsg struct {
	err error
}

// runLoginFor honours "/login chatgpt" and "/login gemini"; with no word it
// follows the active provider. GORILLA OVERRIDE (G7.5a): a ChatGPT sign-in
// typed while a Gemini model was active ran the Google flow and ended with
// "timed out waiting for Google sign-in".
func (a *appModel) runLoginFor(arg string) tea.Cmd {
	switch loginProviderArg(arg) {
	case models.ProviderChatGPT:
		return a.runChatGPTLogin()
	case models.ProviderGeminiCA:
		return a.runGeminiLogin()
	}
	return a.runLogin()
}

// loginProviderArg maps the word after /login to a provider, or "".
func loginProviderArg(arg string) models.ModelProvider {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "chatgpt", "openai", "gpt":
		return models.ProviderChatGPT
	case "gemini", "google":
		return models.ProviderGeminiCA
	}
	return ""
}

func (a *appModel) runLogin() tea.Cmd {
	// GORILLA OVERRIDE: sign in to the provider the session is using. /login
	// always ran the Google flow, so a ChatGPT user who typed /login was signed
	// in to Gemini and told to pick a Gemini model.
	if coderProvider() == models.ProviderChatGPT {
		return a.runChatGPTLogin()
	}
	return a.runGeminiLogin()
}

func (a *appModel) runChatGPTLogin() tea.Cmd {
	prog := runningProgram.Load()
	return func() tea.Msg {
		ctx := auth.WithAuthPrompt(context.Background(), func(url string) {
			if prog != nil {
				prog.Send(loginURLMsg{URL: url})
			}
		})
		creds, err := auth.ChatGPTLogin(ctx)
		if err != nil {
			return loginResultMsg{err: err}
		}
		if err := creds.Save(); err != nil {
			return loginResultMsg{err: fmt.Errorf("saving credentials: %w", err)}
		}
		res := loginResultMsg{Email: creds.Email, Provider: models.ProviderChatGPT, Plan: creds.PlanType}
		// Best effort, like the portal: a failed listing must not undo a sign-in.
		if status, body, ferr := creds.ProbeBackend(ctx); ferr == nil && status == 200 {
			if r, rerr := models.RefreshChatGPT(config.CacheBase(), []byte(body)); rerr == nil && r != nil {
				res.Models = r.Usable
			}
		} else {
			// The listing belongs to the previous account; never show it as this one's.
			models.ForgetChatGPTCatalogue(config.CacheBase())
		}
		return res
	}
}

func (a *appModel) runGeminiLogin() tea.Cmd {
	// The URL is reported through the context and pushed into the TUI as a
	// message. Send() is safe from this goroutine and is how a background task
	// hands work back to the event loop; writing to stdout instead is what
	// burned the URL permanently into the interface.
	prog := runningProgram.Load()
	return func() tea.Msg {
		ctx := auth.WithAuthPrompt(context.Background(), func(url string) {
			if prog != nil {
				prog.Send(loginURLMsg{URL: url})
			}
		})
		creds, err := auth.Login(ctx)
		if err != nil {
			return loginResultMsg{err: err}
		}
		if err := creds.Save(); err != nil {
			return loginResultMsg{err: fmt.Errorf("saving credentials: %w", err)}
		}
		if err := creds.SetupCodeAssist(ctx, ""); err != nil {
			// Login still succeeded; surface the warning on next launch.
			logging.Warn("Code Assist onboarding failed", "error", err)
		}
		return loginResultMsg{Email: creds.Email}
	}
}

func (a *appModel) runLogout() tea.Cmd {
	return func() tea.Msg {
		if err := auth.Logout(); err != nil {
			return logoutDoneMsg{err: err}
		}
		// GORILLA OVERRIDE (G7.5a): sign-out clears the ChatGPT sign-in and its
		// account-scoped model list too, so the next sign-in starts clean.
		if err := auth.LogoutChatGPT(); err != nil {
			return logoutDoneMsg{err: err}
		}
		models.ForgetChatGPTCatalogue(config.CacheBase())
		return logoutDoneMsg{}
	}
}

// trustFolder trusts (or stops trusting) a folder for the open conversation and
// says so. It works mid-turn: the next permission question sees the change.
// Only the person's key press or typed command reaches it.
func (a appModel) trustFolder(dir string, revoke bool) tea.Cmd {
	sid := a.selectedSession.ID
	if revoke {
		clean := dir
		if abs, err := filepath.Abs(dir); err == nil {
			clean = abs
		}
		if permission.UntrustFolder(sid, clean) {
			return util.ReportInfo("Stopped trusting " + clean + ". It asks again from the next tool call.")
		}
		return util.ReportWarn(clean + " was not trusted in this conversation.")
	}
	clean, err := permission.TrustFolder(sid, dir)
	if err != nil {
		return util.ReportWarn(err.Error())
	}
	return util.ReportInfo("Trusted " + clean + " for this session: read, write, edit and run in it without asking. " +
		"Irreversible actions, credential files and plan mode still ask. /add-dir untrust " + clean + " revokes it.")
}

// deferredNote says what is and is not live during a turn: the tool list is read
// for every model call, the system prompt only when the provider is rebuilt.
const deferredNote = ". Tools: from the next model call. System prompt: QUEUED until this turn ends (esc ends it now)"

// withDeferredNote appends an explanation when a change could not be applied
// immediately because a turn is in flight.
//
// GORILLA OVERRIDE: the provider (and so the system prompt) cannot be swapped
// mid-request, so such a change is queued and applied when the turn ends. Saying
// nothing would leave the user believing a setting took effect when it did not —
// and the previous code did exactly that.
func withDeferredNote(info string, deferred bool) string {
	if !deferred {
		return info
	}
	return info + deferredNote
}

// tryDismissLoginOverlay clears the sign-in overlay if msg is esc and the
// overlay is up. Returns true if it handled the key.
//
// Split out as its own method so the behaviour is unit-testable: reaching it
// through appModel.Update needs a fully constructed app, and the bug it fixes
// (esc doing nothing) is exactly the kind that a test should have caught.
func (a *appModel) tryDismissLoginOverlay(msg tea.Msg) bool {
	if a.loginURL == "" {
		return false
	}
	km, ok := msg.(tea.KeyMsg)
	if !ok || !key.Matches(km, returnKey) {
		return false
	}
	// Only hides it. The flow keeps waiting for the browser callback, so
	// dismissing by accident does not force the user to start over.
	a.loginURL = ""
	return true
}

// loginURLOverlay renders the pending sign-in URL.
//
// GORILLA OVERRIDE: this exists because the OAuth flow used to fmt.Println the
// URL. Under the TUI that writes into a screen Bubble Tea owns: the text lands on
// top of the interface, Bubble Tea has no record of drawing it, and so no redraw
// can remove it.
//
// The URL is WRAPPED across lines, and every line is padded to the same width.
//
// The first version left the URL on one unwrapped line, on the argument that a
// URL folded across lines cannot be pasted. That argument was wrong in practice
// and the screenshot showed why: the line was far wider than the terminal, so the
// box grew with it and the URL was simply cut off at the screen edge — unreadable
// AND unpastable. It also meant every other line was shorter than the box, and
// lipgloss does not pad the short lines of a multi-line render, so the unpainted
// remainder showed as black bars beside the text.
func (a *appModel) loginURLOverlay() string {
	t := theme.CurrentTheme()

	// Chrome is subtracted from the terminal width, never added to the content.
	const (
		chrome    = 6 // border 2 + padding 4
		preferred = 92
		minimum   = 24
	)
	w := preferred
	if a.width > 0 {
		w = max(minimum, min(preferred, a.width-chrome))
	}

	body := lipgloss.NewStyle().Background(styles.PanelBackground()).Foreground(t.Text())
	line := func(s string, st lipgloss.Style) string {
		// Width pads, MaxWidth clips: together they guarantee every line is
		// exactly w columns, which is what keeps the box rectangular.
		return st.Background(styles.PanelBackground()).Width(w).MaxWidth(w).Render(s)
	}

	urlLines := hardWrap(a.loginURL, w)

	head := []string{
		line("Sign in with Google", body.Bold(true).Foreground(t.Primary())),
		line("", body),
		line("Your browser should have opened. If it did not, visit:", body),
		line("", body),
	}
	foot := []string{
		line("", body),
		line("esc hides this — signing in keeps running", body.Foreground(t.TextMuted())),
	}

	// Fit the height by shedding explanation, never the URL: a partial URL is
	// worthless, whereas the prose is only helpful.
	if a.height > 0 {
		const vChrome = 4 // border 2 + padding 2
		budget := a.height - vChrome
		for len(head)+len(urlLines)+len(foot) > budget {
			switch {
			case len(head) > 1:
				head = head[:len(head)-1] // drop from the bottom, keep the title
			case len(foot) > 1:
				foot = foot[:1]
			case len(foot) > 0:
				foot = nil
			default:
				// Nothing left to shed; the URL stays whole and the overlay is
				// taller than the terminal. Better a scrolled URL than half a URL.
				budget = 0
			}
			if budget == 0 {
				break
			}
		}
	}

	parts := append(append(head, renderEach(urlLines, body.Foreground(t.Primary()), w)...), foot...)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Primary()).
		Background(styles.PanelBackground()).
		Padding(1, 2).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

// renderEach pads each line individually. A single Render of a multi-line string
// leaves the short lines unpadded, which is what produced black bars beside the
// text — the trap this codebase has hit more than once.
func renderEach(lines []string, st lipgloss.Style, w int) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, st.Width(w).MaxWidth(w).Render(l))
	}
	return out
}

// hardWrap splits s into chunks of at most w columns, breaking mid-token.
// Word-wrapping is wrong here: a URL is one token, so a word-wrapper would leave
// it on a single over-wide line — the original bug.
func hardWrap(s string, w int) []string {
	if w < 1 {
		return []string{s}
	}
	r := []rune(s)
	if len(r) == 0 {
		return nil
	}
	var out []string
	for len(r) > w {
		out = append(out, string(r[:w]))
		r = r[w:]
	}
	return append(out, string(r))
}

// adoptPortalModel moves the RUNNING agent onto whatever the provider portal
// just saved, and says which model is now answering.
//
// GORILLA FIX (2026-08-21): without this the portal changed the config and
// nothing else. The footer reads the config, so it immediately said "Claude
// Sonnet 4.6 (Antigravity free)" — while app.CoderAgent still held the provider
// it was built with at startup and kept sending to NVIDIA NIM's Llama 3.3 70B.
//
// Reported by the owner, who spotted it from the model's BEHAVIOUR before any
// label gave it away: he typed "hm" and got an unrequested web_fetch of
// debian.org, and said "I have a feeling this is not Claude". The transcript's
// per-message label agreed with him — it read "Llama 3.3 70B" under a footer
// that read Claude. He was spending NIM quota while believing he was on the free
// Antigravity tier.
//
// /model has done this correctly since 1fecb4c: agent.Update builds the new
// provider FIRST, and only swaps it in if that succeeds, so a failure leaves the
// interface telling the truth. The portal simply never called it. This routes
// the portal through the same atomic path rather than adding a second one.
func (a appModel) adoptPortalModel() tea.Msg {
	cfg := config.Get()
	if cfg == nil || a.app == nil || a.app.CoderAgent == nil {
		return util.InfoMsg{Type: util.InfoTypeInfo, Msg: words.T("tui.prov_updated", "Provider updated.")}
	}
	want := cfg.Agents[config.AgentCoder].Model
	if want == "" {
		return util.InfoMsg{Type: util.InfoTypeInfo, Msg: words.T("tui.prov_updated", "Provider updated.")}
	}
	if a.app.CoderAgent.Model().ID == want {
		return util.InfoMsg{Type: util.InfoTypeInfo, Msg: words.T("tui.prov_still", "Provider updated — still on {model}.", "model", modelLabel(want))}
	}
	if _, err := a.app.CoderAgent.Update(config.AgentCoder, want); err != nil {
		// Say exactly what is true: the credential is saved, and the session is
		// NOT on the new model. Silence here is what produced the original bug.
		return util.InfoMsg{
			Type: util.InfoTypeError,
			Msg: words.T("tui.prov_saved", "Provider saved, but this session is STILL answering as {old} — could not switch to {new}: {err}",
				"old", modelLabel(a.app.CoderAgent.Model().ID), "new", modelLabel(want), "err", err.Error()),
		}
	}
	return util.InfoMsg{
		Type: util.InfoTypeInfo,
		Msg:  words.T("tui.now_as", "Now answering as {model}. Use /model for a different one from this provider.", "model", modelLabel(want)),
	}
}

// shouldEchoNotice decides whether a status notice ALSO belongs in the
// transcript.
//
// GORILLA OVERRIDE (2026-08-21): Echo used to be opt-in, and almost nothing
// opted in — so /update, /purge, the AGENTS.md verdict and every provider error
// existed only as whatever fraction of themselves fitted the footer. The rule is
// now the actual reason those notices were lost: if it does not FIT, it is
// echoed. The footer keeps its flash either way.
//
// InfoBudget is the status bar's own truncation budget, not an estimate of it,
// so the two can never disagree about whether the text was cut. A budget of
// zero means no WindowSizeMsg has arrived yet — the footer does not truncate in
// that state either, so neither do we echo. An explicit ReportInfoEcho still
// echoes at any length, because "important enough to keep" is a separate
// judgement from "too long to show".
func (a appModel) shouldEchoNotice(msg util.InfoMsg) bool {
	if !a.scrollback || strings.TrimSpace(msg.Msg) == "" {
		return false
	}
	if msg.Echo {
		return true
	}
	budget := a.status.InfoBudget()
	return budget > 0 && ansi.StringWidth(msg.Msg) > budget
}

// modelLabel is the human name of a model id, falling back to the id itself for
// anything the catalogue does not know. Used in status notes, where a raw id
// like "antigravity.gemini-3.6-flash-medium" is not what the user was shown in
// the picker and reads as a different thing entirely.
func modelLabel(id models.ModelID) string {
	if m, ok := models.SupportedModels[id]; ok && m.Name != "" {
		return m.Name
	}
	return string(id)
}

// isRecoverFlag recognises the recovery flag in the forms someone will actually
// type. Written permissively on purpose: the alternative to matching "-recover"
// is silently treating it as a research question and spending money on it.
func isRecoverFlag(arg string) bool {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "--recover", "-recover", "recover", "--resume", "-resume", "resume":
		return true
	}
	return false
}

// assemblyWindow is the context window of the model that will do the write-up —
// the one currently selected, because /osint --recover is normally run after
// /model precisely to pick a bigger one. Zero means unknown, and unknown must
// not block the attempt: the findings are already on disk, so trying and failing
// costs a turn rather than the run.
func (a appModel) assemblyWindow() int {
	if a.app == nil || a.app.CoderAgent == nil {
		return 0
	}
	// Leave a third of the window for the dossier the model has to WRITE. A
	// prompt that exactly fills the window leaves no room for the answer, which
	// is the same mistake the original run made from the other direction.
	return int(float64(a.app.CoderAgent.Model().ContextWindow) * 0.66)
}

// refreshModelCatalogues re-fetches every provider catalogue that can be
// fetched, and reports what changed in the units a user cares about.
//
// GORILLA OVERRIDE (2026-08-20): the pair to /purge. Refresh already existed as
// two separate CLI subcommands (`models refresh`, `models refresh-antigravity`)
// which meant quitting the session to run them — so in practice nobody did, and
// the picker showed whatever was cached the day it was first populated,
// including models the provider had since retired.
//
// Hidden models stay hidden across a refresh: the picker filters on
// config.IsModelHidden at list time, so re-adding an entry to the registry does
// not put it back in front of someone who rejected it. That is the whole reason
// hiding is a persisted list rather than a deletion.
func (a *appModel) refreshModelCatalogues() tea.Cmd {
	return func() tea.Msg {
		dir := config.CacheBase()
		var notes []string

		// 1. OpenRouter - a plain HTTP fetch, no credential needed.
		if res, err := models.RefreshOpenRouter(dir); err != nil {
			notes = append(notes, fmt.Sprintf("OpenRouter failed: %v", err))
		} else {
			notes = append(notes, fmt.Sprintf("OpenRouter %d usable (+%d, -%d)",
				res.Usable, len(res.Added), len(res.Removed)))
		}

		// 2. Antigravity - needs the stored Gmail login. Absent credentials is
		// not a failure, it is "you are not signed in", and saying so is more
		// use than an error nobody can act on.
		if creds, err := auth.LoadAntigravityCreds(); err != nil || creds == nil {
			notes = append(notes, "Antigravity skipped (not signed in)")
		} else if fetched, ferr := creds.FetchAvailableModels(context.Background()); ferr != nil {
			notes = append(notes, fmt.Sprintf("Antigravity failed: %v", ferr))
		} else {
			rows := make([]models.AntigravityRow, 0, len(fetched))
			for id, m := range fetched {
				rows = append(rows, models.AntigravityRow{
					ID: id, DisplayName: m.DisplayName, APIProvider: m.APIProvider,
					MaxTokens: m.MaxTokens, MaxOutputTokens: m.MaxOutputTokens,
					SupportsImages: m.SupportsImages, SupportsThinking: m.SupportsThinking,
					IsInternal: m.IsInternal, Notice: m.Notice(),
				})
			}
			if res, rerr := models.RefreshAntigravity(dir, rows); rerr != nil {
				notes = append(notes, fmt.Sprintf("Antigravity failed: %v", rerr))
			} else {
				note := fmt.Sprintf("Antigravity %d usable", res.Usable)
				if len(res.Added) > 0 || len(res.Removed) > 0 {
					note += fmt.Sprintf(" (+%d, -%d)", len(res.Added), len(res.Removed))
				}
				if len(res.Removed) > 0 {
					note += ", no longer offered: " + strings.Join(res.Removed, ", ")
				}
				notes = append(notes, note)
			}
		}

		// 2b. ChatGPT sign-in. GORILLA OVERRIDE (2026-08-23): this provider used
		// to be in the "ships with the app" list below, and that is exactly how
		// it rotted. The owner had Codex running gpt-5.6-luna on the same free
		// account while this program offered him a model OpenAI retires on 31
		// Aug 2026. The list is now fetched like everyone else's.
		if creds, err := auth.LoadChatGPTCreds(); err != nil || creds == nil {
			notes = append(notes, "ChatGPT skipped (not signed in)")
		} else if status, body, ferr := creds.ProbeBackend(context.Background()); ferr != nil {
			notes = append(notes, fmt.Sprintf("ChatGPT failed: %v", ferr))
		} else if status != 200 {
			notes = append(notes, fmt.Sprintf("ChatGPT failed (HTTP %d)", status))
		} else if res, rerr := models.RefreshChatGPT(dir, []byte(body)); rerr != nil {
			notes = append(notes, fmt.Sprintf("ChatGPT failed: %v", rerr))
		} else {
			note := fmt.Sprintf("ChatGPT %d usable", res.Usable)
			if creds.PlanType != "" {
				note += " (plan: " + creds.PlanType + ")"
			}
			if n := models.ChatGPTPlanNotice(creds.PlanType); n != "" {
				note += ". " + n
			}
			if len(res.Added) > 0 || len(res.Removed) > 0 {
				note += fmt.Sprintf(" (+%d, -%d)", len(res.Added), len(res.Removed))
			}
			if len(res.Removed) > 0 {
				note += ", retired: " + strings.Join(res.Removed, ", ")
			}
			notes = append(notes, note)
		}

		// 3. Every provider whose list is FETCHED rather than compiled in —
		// Groq, Cerebras, Anthropic, OpenAI, xAI, DeepSeek. Skipped silently
		// when no key is on file: "you are not signed in" is not a failure, and
		// listing eight providers as failed because the user has six of them
		// unconfigured buries the two that matter.
		for p, cat := range models.LiveCatalogues {
			key := config.ProviderAPIKey(p)
			if strings.TrimSpace(key) == "" {
				continue
			}
			res, err := models.FetchProviderCatalogue(p, key, dir)
			if err != nil {
				notes = append(notes, fmt.Sprintf("%s failed: %v", cat.Label, err))
				continue
			}
			note := catalogueNote(res)
			notes = append(notes, note)
		}

		// 4. Every OpenAI-compatible endpoint the user configured - NVIDIA NIM,
		// a local llama.cpp, LM Studio, anything added with /connect. Each is
		// re-asked what it serves right now, which is the only way a model
		// retired since the endpoint was added stops being offered.
		if n := config.ReregisterLocalEndpoints(); n > 0 {
			notes = append(notes, fmt.Sprintf("%d configured endpoint(s) re-asked", n))
		}

		// 5. Say what CANNOT be refreshed, so silence is not read as success.
		//
		// GORILLA OVERRIDE (2026-08-21): this list used to name eleven providers.
		// It is now two — Gemini (API key) and the sign-in providers — because
		// everything else fetches its own list. Azure, Copilot, Bedrock and
		// VertexAI are not here at all: they were removed, since none of them is
		// reachable without an enterprise account or a card.
		// GORILLA OVERRIDE (2026-10-05): Gemini is fetched like everything else.
		// This step used to be one line, "Gemini ships with the app and updates
		// with it" — on a day Google listed 44 models and this program 14.
		if key := config.ProviderAPIKey(models.ProviderGemini); key == "" {
			notes = append(notes, "Gemini skipped (no API key saved)")
		} else if raw, ferr := models.FetchGeminiList(key); ferr != nil {
			notes = append(notes, fmt.Sprintf("Gemini failed: %v", ferr))
		} else if res, rerr := models.RefreshGemini(dir, raw); rerr != nil {
			notes = append(notes, fmt.Sprintf("Gemini failed: %v", rerr))
		} else {
			note := fmt.Sprintf("Gemini %d usable", res.Usable)
			if len(res.Added) > 0 || len(res.Removed) > 0 {
				note += fmt.Sprintf(" (+%d, -%d)", len(res.Added), len(res.Removed))
			}
			notes = append(notes, note)
		}

		// 6. ASK the remote endpoints' likeliest models whether they answer.
		// A list is not evidence: on 2026-10-05 NVIDIA still listed a model that
		// returned HTTP 500, and this program ranked 26 that returned 410. Bounded
		// to a handful of small requests per endpoint; never sent to a model
		// server on this machine. See models/probe.go.
		for _, ep := range models.ProbedEndpoints() {
			notes = append(notes, models.ProbeEndpoint(ep, dir).Note())
		}

		// 7. The doctor: every agent on a model that exists and answers, no two
		// rows alike, ranks the right way up, no broken keys, no stale lists.
		// Fixes what has one right repair and says what it did. See
		// config/doctor.go.
		notes = append(notes, config.DoctorSummary(config.RunModelDoctor(dir, a.doctorSetAgent))...)

		if n := config.HiddenCount(); n > 0 {
			notes = append(notes, fmt.Sprintf("%d hidden stayed hidden (H to review)", n))
		}
		return refreshSummaryMsg(notes)
	}
}

// doctorSetAgent is how the model doctor moves an agent off a model that is
// gone (config/doctor.go).
//
// GORILLA OVERRIDE (2026-10-05): a refresh now REMOVES what a provider stopped
// listing. Without a move, the session would go on naming a model the registry
// no longer has and the first message would fail with an error about a model
// the user never chose to leave. The coder goes through the live agent, which
// must rebuild its provider; the background agents are read from the config
// each time they run.
func (a *appModel) doctorSetAgent(name config.AgentName, to models.ModelID) error {
	if name == config.AgentCoder && a.app != nil && a.app.CoderAgent != nil {
		_, err := a.app.CoderAgent.Update(name, to)
		return err
	}
	return config.UpdateAgentModel(name, to)
}

// catalogueNote is one provider's line in the /update report.
//
// GORILLA OVERRIDE (2026-08-21): the SKIPPED count is reported, not just the
// usable one.
//
// A fetched catalogue is filtered before it is registered — speech, image,
// embedding and safety-classifier models are not chat models, and selecting one
// produces a bare HTTP 400 that reads as a broken key. That filter is a list of
// substrings, so it can be too greedy, and a too-greedy filter is invisible from
// the usable count alone: "OpenAI 5 usable" looks like a small catalogue rather
// than like 73 models thrown away by mistake. Printing both makes the ratio
// visible at a glance to the first person who runs this with a key.
//
// This exists because the release it shipped in could not be tested against a
// paid provider — nobody here has an Anthropic, OpenAI or DeepSeek key. The
// honest response to "I cannot verify this" is to make the failure legible to
// whoever can, rather than to assert it works.
func catalogueNote(res models.CatalogueResult) string {
	note := fmt.Sprintf("%s %d usable", res.Label, res.Usable)
	if len(res.Added) > 0 || len(res.Removed) > 0 {
		note += fmt.Sprintf(" (+%d, -%d)", len(res.Added), len(res.Removed))
	}
	if res.Skipped > 0 {
		note += fmt.Sprintf(", %d skipped", res.Skipped)
	}
	// Name the retired ones. A model that vanished from a provider is the single
	// most useful thing this command can tell you — it is the difference between
	// "your bookmark is gone" and a 400 the next time you pick it.
	if len(res.Removed) > 0 {
		note += " — retired: " + strings.Join(res.Removed, ", ")
	}
	return note
}

// refreshSummaryMsg packs the per-provider notes into one notice.
//
// GORILLA OVERRIDE (2026-08-21): Echo is set. The joined summary is far wider
// than any terminal — the screenshot that prompted this showed it cut at
// "2 configured endpoint(s) re-asked | bu...", losing the line whose whole job
// is to say the built-in providers were NOT refreshed. That is exactly the
// failure ReportInfoEcho was built for: the footer flashes the head of it, the
// transcript keeps all of it, scrollable and copyable. A refresh the user has
// to re-run to find out what it did is not a report.
func refreshSummaryMsg(notes []string) util.InfoMsg {
	return util.InfoMsg{
		Type: util.InfoTypeInfo,
		Msg:  joinNotices(notes),
		Echo: true,
	}
}

// joinNotices puts each notice on its own line (G7.5a): the old " | " join ran
// "PROBLEM ... | PROBLEM ..." together into one unreadable row.
func joinNotices(notes []string) string {
	return strings.Join(notes, "\n")
}

// drainPermissionQueue picks the next question actually worth asking.
//
// GORILLA FIX (2026-08-23): extracted from Update so it can be tested. The bug
// it exists to prevent does not show up in a unit test of the service or of the
// dialog, because it lived in the seam between them: the dialog holds one
// request, the service publishes many, and nothing counted.
//
// Entries already settled by the answer just given are granted through `grant`
// and skipped. Returns the first unsettled request, or nil if the queue is
// exhausted, along with what remains after it.
func drainPermissionQueue(
	queue []permission.PermissionRequest,
	covered func(permission.PermissionRequest) bool,
	grant func(permission.PermissionRequest),
) (*permission.PermissionRequest, []permission.PermissionRequest) {
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		if covered(next) {
			grant(next)
			continue
		}
		return &next, queue
	}
	return nil, queue
}

// spawnLabelBudget is how many columns the helper label may use in the spawn
// notice, given the terminal width.
//
// The fixed chrome is measured from the format string rather than counted by
// hand, so editing the wording cannot silently invalidate the arithmetic. That
// is the same trap as the constant it replaces: a number that was true once.
func spawnLabelBudget(width int, id string) int {
	// Everything in the notice except the label itself. The gorilla is two
	// columns wide, which is why this is measured and not len()'d.
	chrome := lipgloss.Width("🦍 helper "+id+" spawned:   (/tasks to view or kill)") +
		spawnNoticeDecoration

	budget := width - chrome
	// A floor, because a very narrow terminal should still show SOMETHING of
	// the role rather than collapsing to an ellipsis. The status line does the
	// final fit to real columns, so overshooting here is safe and undershooting
	// is not.
	if budget < spawnLabelFloor {
		return spawnLabelFloor
	}
	return budget
}

const (
	// spawnNoticeDecoration is the width the status component wraps around a
	// message (the warning gorillas either side). Reserved so the label does
	// not get cut a second time by something this function cannot see.
	spawnNoticeDecoration = 24
	// spawnLabelFloor keeps a recognisable amount of the role visible on a
	// narrow pane. Roles are distinguished by their FIRST word (ADVERSARY,
	// REQUIREMENT, PRIOR ART), so this needs to survive that plus a little.
	spawnLabelFloor = 24
)

// liveHelperSpend is what the helpers of the RUN IN FLIGHT have spent so far.
//
// Summed from the registry's session ids rather than from "every child of this
// conversation", and the difference is not cosmetic. When a research tool
// returns it adds the whole run onto the parent session, so a query that summed
// every child would count a FINISHED run twice: once inside the parent's own
// total and again in the children that fed it. The registry holds only the
// helpers of the run currently in flight and is purged per tool call, so this
// is correct at every moment rather than only at the end.
//
// Best effort. A figure that cannot be read is reported as zero and the notice
// simply omits it, because a wrong number here is worse than no number: this is
// the line somebody would use to decide whether to kill a run.
func (a appModel) liveHelperSpend() float64 {
	if a.selectedSession.ID == "" {
		return 0
	}
	live := agent.LiveSubAgentSessions(a.selectedSession.ID)
	if len(live) == 0 {
		return 0
	}
	inFlight := make(map[string]bool, len(live))
	for _, id := range live {
		inFlight[id] = true
	}

	children, err := a.app.Sessions.Children(context.Background(), a.selectedSession.ID)
	if err != nil {
		return 0
	}
	var total float64
	for _, c := range children {
		if inFlight[c.ID] {
			total += c.Cost
		}
	}
	return total
}

// NewWithStart is New with a first request to send once the window is up.
func NewWithStart(app *app.App, request string) tea.Model {
	m := New(app).(*appModel)
	m.startPrompt = request
	return m
}
