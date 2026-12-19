package chat

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/pubsub"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

type cacheItem struct {
	width   int
	content []uiMessage
}

// PeerCopyMsg is a display-only copy of Zero's traffic, from the peers session.
// It is drawn, never stored as a message and never sent to the AI.
type PeerCopyMsg struct {
	At   time.Time
	Text string
}

// ccBlock is one copy, and where in the conversation it arrived (the number of
// stored messages at that moment).
type ccBlock struct {
	after int
	at    time.Time
	text  string
}

// blockGap is the number of blank lines between two transcript blocks
// (owner, 2026-11-29: three, so each block stands apart).
const blockGap = 3

const nl = "\n"

func renderCopyBlock(c ccBlock, width, pos int) uiMessage {
	content := RenderPeerCopy(c.at, c.text, width)
	return uiMessage{ID: "cc-" + c.at.Format(time.RFC3339Nano), messageType: userMessageType, position: pos,
		height: lipgloss.Height(content), content: content}
}

type messagesCmp struct {
	// bgTicking: a one-second redraw is armed for the background-command line (P148).
	bgTicking bool
	copies        []ccBlock
	app           *app.App
	width, height int
	viewport      viewport.Model
	session       session.Session
	messages      []message.Message
	uiMessages    []uiMessage
	currentMsgID  string
	cachedContent map[string]cacheItem
	spinner       spinner.Model
	// spinning records whether a spinner tick chain is currently alive.
	//
	// GORILLA FIX (2026-08-17): the chain used to start at Init() and never
	// stop. Bubbles' spinner schedules the next tick from inside Update, so a
	// chain started once ticks for the life of the program — 8 times a second,
	// forever, whether or not anything is working. Every one of those ticks is
	// a tea.Msg, and every message re-runs View() for the whole UI. MEASURED on
	// v0.1.89: a brand-new instance in an empty folder, no conversation, doing
	// absolutely nothing, burned 35% of a CPU core; a session with a real
	// transcript burned 59%, because the render cost scales with what is on
	// screen. It also starves input — with helpers streaming on top, keystrokes
	// queue behind the backlog and the TUI looks frozen, which is exactly what
	// was reported (esc and the arrows "not working" while 8 helpers ran).
	//
	// The spinner is only VISIBLE while the agent is working (see working()),
	// so the chain now lives exactly as long as it is drawn.
	spinning  bool
	rendering bool
	// GORILLA OVERRIDE (2026-08-18): the working indicator now carries an
	// elapsed clock and escalates its wording once the wait crosses the
	// cold-start threshold. Measured that day: on shared endpoints (NVIDIA NIM)
	// an idle model has to warm up, taking 12–19 seconds and sometimes minutes
	// before the first token — during which a mute "Thinking..." spinner is
	// indistinguishable from a hang. That ambiguity was fixed at the wire in the
	// same session (config.FirstByteTimeout); this is the human-facing half of
	// it. taskLabel is the phase the clock is timing, taskSince when that phase
	// began — the clock resets on every phase change so it always reads "how
	// long has THIS step been quiet", not total turn time.
	taskLabel string
	taskSince time.Time
	// coldStartWarned stops the "warming up" toast from repeating within a
	// single phase — it fires once when the wait first crosses the threshold,
	// and resets when the phase changes.
	coldStartWarned bool
	// meter is the live token counter in the status bar (livemeter.go).
	meter       meterBar
	// tool times the tool call that is running (toolline.go).
	tool toolWatch
	attachments viewport.Model
	// GORILLA OVERRIDE: throttle streaming re-renders (see below).
	lastStreamRender time.Time
	// GORILLA OVERRIDE: scrollback mode. When the alternate screen is off — the
	// default — settled messages are PRINTED into the terminal's own output
	// instead of being drawn into the viewport, so the terminal owns the history
	// and can scroll, select and copy it. See printer.go.
	scrollback bool
	// printed records which message IDs have already been written out. Printing
	// is irreversible, and every pubsub update carries the WHOLE message, so
	// without this a streaming reply would be emitted again on every token.
	printed         map[string]bool
	printedAny      bool
	lastPrintedKind string
	// reasonedLines is the watermark of how many COMPLETE reasoning lines have
	// already been printed for a message still in flight, and reasoningOpened
	// whether its "thinking" marker has been emitted. Both are keyed by message
	// ID and dropped when the message settles. Reasoning is append-only, so a
	// line before a newline is final and safe to print; the watermark is what
	// stops every pubsub update reprinting the whole block.
	reasonedLines   map[string]int
	reasoningOpened map[string]bool
}
type renderFinishedMsg struct{}

type MessageKeys struct {
	PageDown     key.Binding
	PageUp       key.Binding
	HalfPageUp   key.Binding
	HalfPageDown key.Binding
}

var messageKeys = MessageKeys{
	PageDown: key.NewBinding(
		key.WithKeys("pgdown"),
		key.WithHelp("f/pgdn", "page down"),
	),
	PageUp: key.NewBinding(
		key.WithKeys("pgup"),
		key.WithHelp("b/pgup", "page up"),
	),
	HalfPageUp: key.NewBinding(
		key.WithKeys("ctrl+u"),
		key.WithHelp("ctrl+u", "1/2 page up"),
	),
	HalfPageDown: key.NewBinding(
		key.WithKeys("ctrl+d", "ctrl+d"),
		key.WithHelp("ctrl+d", "1/2 page down"),
	),
}

// Init deliberately does NOT start the spinner. Nothing is working at startup,
// so nothing needs animating; the chain is started on demand in Update.
func (m *messagesCmp) Init() tea.Cmd {
	return m.viewport.Init()
}

func (m *messagesCmp) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case PeerCopyMsg:
		if m.scrollback {
			if m.width <= 0 {
				return m, nil
			}
			return m, printLine(RenderPeerCopy(msg.At, msg.Text, m.width))
		}
		m.copies = append(m.copies, ccBlock{after: len(m.messages), at: msg.At, text: msg.Text})
		m.rerender()
		return m, nil
	case dialog.ThemeChangedMsg:
		m.rerender()
		return m, nil
	case SessionSelectedMsg:
		if msg.ID != m.session.ID {
			cmd := m.SetSession(msg)
			return m, cmd
		}
		return m, nil
	case NoticePrintedMsg:
		m.lastPrintedKind = "notice"
		return m, nil

	case SessionClearedMsg:
		m.session = session.Session{}
		m.messages = make([]message.Message, 0)
		m.copies = nil
		m.currentMsgID = ""
		m.rendering = false
		// GORILLA OVERRIDE: forget what was printed, without trying to unprint it.
		// The old session's text stays in the terminal's scrollback, which is the
		// point of putting it there.
		m.forgetPrinted()
		return m, nil

	case tea.MouseMsg:
		// GORILLA OVERRIDE: forward mouse-wheel events to the message
		// viewport so users can scroll the conversation with the wheel,
		// not only with PageUp/PageDown.
		u, cmd := m.viewport.Update(msg)
		m.viewport = u
		cmds = append(cmds, cmd)

	case tea.KeyMsg:
		if key.Matches(msg, messageKeys.PageUp) || key.Matches(msg, messageKeys.PageDown) ||
			key.Matches(msg, messageKeys.HalfPageUp) || key.Matches(msg, messageKeys.HalfPageDown) {
			u, cmd := m.viewport.Update(msg)
			m.viewport = u
			cmds = append(cmds, cmd)
		}

	case renderFinishedMsg:
		m.rendering = false
		m.viewport.GotoBottom()
	case pubsub.Event[session.Session]:
		if msg.Type == pubsub.UpdatedEvent && msg.Payload.ID == m.session.ID {
			m.session = msg.Payload
			if m.session.SummaryMessageID == m.currentMsgID {
				delete(m.cachedContent, m.currentMsgID)
				m.renderView()
			}
		}
	case pubsub.Event[message.Message]:
		needsRerender := false
		if msg.Type == pubsub.CreatedEvent {
			if msg.Payload.SessionID == m.session.ID {

				messageExists := false
				for _, v := range m.messages {
					if v.ID == msg.Payload.ID {
						messageExists = true
						break
					}
				}

				if !messageExists {
					if len(m.messages) > 0 {
						lastMsgID := m.messages[len(m.messages)-1].ID
						delete(m.cachedContent, lastMsgID)
					}

					m.messages = append(m.messages, msg.Payload)
					delete(m.cachedContent, m.currentMsgID)
					m.currentMsgID = msg.Payload.ID
					needsRerender = true
				}
			}
			// There are tool calls from the child task
			for _, v := range m.messages {
				for _, c := range v.ToolCalls() {
					if c.ID == msg.Payload.SessionID {
						delete(m.cachedContent, v.ID)
						needsRerender = true
					}
				}
			}
		} else if msg.Type == pubsub.UpdatedEvent && msg.Payload.SessionID == m.session.ID {
			for i, v := range m.messages {
				if v.ID == msg.Payload.ID {
					m.messages[i] = msg.Payload
					delete(m.cachedContent, msg.Payload.ID)
					needsRerender = true
					break
				}
			}
		}
		if needsRerender {
			// GORILLA OVERRIDE: in scrollback mode there is no viewport to
			// re-render. Settled messages are printed into the terminal's own
			// output, which also means the O(n^2) re-render below never runs —
			// each message's Markdown is rendered exactly once, when it settles,
			// rather than again on every token.
			if m.scrollback {
				// GORILLA FIX: tea.Batch runs commands CONCURRENTLY with no
				// ordering guarantees (see its doc comment), so batching several
				// prints let them land in any order — the answer beat the
				// "done thinking" marker that was emitted before it. Printed
				// output cannot be reordered afterwards, so the sequence is not
				// optional: tea.Sequence runs them one at a time, in order.
				if prints := m.printPending(); len(prints) > 0 {
					cmds = append(cmds, tea.Sequence(prints...))
				}
				return m, tea.Batch(cmds...)
			}
			// GORILLA OVERRIDE: re-rendering the whole growing message's
			// Markdown on EVERY streamed token is O(n^2) and makes long
			// answers crawl. Throttle intermediate deltas to ~every
			// 80ms; always render the final (finished) token so nothing
			// is lost. This is a display fix — the network was never the
			// bottleneck (NIM answers in ~1s).
			finished := msg.Type == pubsub.CreatedEvent || msg.Payload.IsFinished()
			if !finished && time.Since(m.lastStreamRender) < 80*time.Millisecond {
				return m, tea.Batch(cmds...)
			}
			m.lastStreamRender = time.Now()
			m.renderView()
			if len(m.messages) > 0 {
				if (msg.Type == pubsub.CreatedEvent) ||
					(msg.Type == pubsub.UpdatedEvent && msg.Payload.ID == m.messages[len(m.messages)-1].ID) {
					m.viewport.GotoBottom()
				}
			}
		}
	}

	// GORILLA FIX (2026-08-17): tick only while the spinner is on screen.
	// Forwarding a TickMsg is what schedules the NEXT tick, so declining to
	// forward it lets the chain lapse; starting one when work begins brings it
	// back. See the note on the `spinning` field for the measurement.
	if m.IsAgentWorking() {
		if !m.spinning {
			m.spinning = true
			cmds = append(cmds, m.spinner.Tick)
		}
		// GORILLA OVERRIDE: drive the elapsed clock here, in Update, so the
		// render path stays pure. Reset it whenever the phase changes, so it
		// times the CURRENT step's quiet rather than the whole turn — a fresh
		// "Thinking..." after a tool result should not inherit the previous
		// step's seconds.
		if label := m.taskLabel_(); label != m.taskLabel {
			m.taskLabel = label
			m.taskSince = time.Now()
			m.coldStartWarned = false
		}
		// GORILLA OVERRIDE: once a pre-first-token phase has been quiet past the
		// cold-start threshold, say so — once — in a toast, where a full
		// sentence is safe (the footer is one row and cannot hold it). This is
		// the human-facing twin of config.FirstByteTimeout: that bounds the
		// silent wait, this explains it while it lasts.
		// A waiting line is never printed once words have arrived: it would be
		// stamped after the reply it is no longer true for.
		if th, an := m.turnChars(); th+an == 0 && !m.coldStartWarned && shouldColdStartWarn(m.taskLabel, m.elapsedInPhase()) {
			m.coldStartWarned = true
			// Echo: the sentence is longer than the status bar can show, and the
			// half it drops is the half that tells the user what to do — so it also
			// goes into the transcript in full. See util.ReportInfoEcho.
			//
			// GORILLA OVERRIDE (2026-08-20): WHICH sentence depends on whether
			// replies are streamed, and getting this wrong was a real regression.
			// The original message treats silence as a symptom ("a quiet endpoint
			// is usually warming up"). On the slow connection profiles streaming
			// is off, so NOTHING arrives until the whole answer is finished —
			// silence is the DESIGNED behaviour, not evidence of a stall. Firing
			// the old warning there told users on a healthy fast link that their
			// endpoint was struggling, every single turn, and sent them hunting a
			// connection fault that did not exist.
			cmds = append(cmds, util.ReportInfoEcho(coldStartMessage()))
		}
		s, cmd := m.spinner.Update(msg)
		m.spinner = s
		cmds = append(cmds, cmd)
	} else if m.spinning {
		if _, isTick := msg.(spinner.TickMsg); isTick {
			// Swallow this one: not forwarding it ends the chain.
			m.spinning = false
		}
		m.taskLabel = ""
		m.taskSince = time.Time{}
		m.coldStartWarned = false
	}
	return m, tea.Batch(cmds...)
}

// taskLabel_ names the phase the agent is in right now. It is the single source
// of truth for both the clock reset (Update) and the rendered text (working()),
// so the two can never disagree about which phase is being timed.
func (m *messagesCmp) taskLabel_() string {
	if len(m.messages) == 0 {
		return "Thinking..."
	}
	lastMessage := m.messages[len(m.messages)-1]
	switch {
	case hasToolsWithoutResponse(m.messages):
		return "Waiting for tool response..."
	case hasUnfinishedToolCalls(m.messages):
		return "Building tool call..."
	case !lastMessage.IsFinished():
		return "Generating..."
	default:
		return "Thinking..."
	}
}

func (m *messagesCmp) IsAgentWorking() bool {
	// GORILLA OVERRIDE: tolerate a missing agent instead of dereferencing blindly.
	// This is consulted from the footer, which is rendered on every single frame,
	// so a nil here is not a rare edge — it is a crash on the next keystroke. It
	// also mattered less when the transcript lived in a screen buffer that vanished
	// on exit; now that finished messages are printed into the terminal, a panic
	// leaves a half-written transcript the user cannot un-see.
	if m.app == nil || m.app.CoderAgent == nil {
		return false
	}
	return m.app.CoderAgent.IsSessionBusy(m.session.ID)
}

func formatTimeDifference(unixTime1, unixTime2 int64) string {
	diffSeconds := float64(math.Abs(float64(unixTime2 - unixTime1)))

	if diffSeconds < 60 {
		return fmt.Sprintf("%.1fs", diffSeconds)
	}

	minutes := int(diffSeconds / 60)
	seconds := int(diffSeconds) % 60
	return fmt.Sprintf("%dm%ds", minutes, seconds)
}

func (m *messagesCmp) renderView() {
	m.uiMessages = make([]uiMessage, 0)
	pos := 0
	baseStyle := styles.BaseStyle()

	if m.width == 0 {
		return
	}
	emitCopies := func(upto int, last bool) {
		for _, c := range m.copies {
			if (!last && c.after == upto) || (last && c.after >= upto) {
				b := renderCopyBlock(c, m.width, pos)
				m.uiMessages = append(m.uiMessages, b)
				pos += b.height + blockGap
			}
		}
	}
	for inx, msg := range m.messages {
		emitCopies(inx, false)
		switch msg.Role {
		case message.User:
			if cache, ok := m.cachedContent[msg.ID]; ok && cache.width == m.width {
				m.uiMessages = append(m.uiMessages, cache.content...)
				continue
			}
			userMsg := renderUserMessage(
				msg,
				msg.ID == m.currentMsgID,
				m.width,
				pos,
			)
			m.uiMessages = append(m.uiMessages, userMsg)
			m.cachedContent[msg.ID] = cacheItem{
				width:   m.width,
				content: []uiMessage{userMsg},
			}
			pos += userMsg.height + blockGap
		case message.Assistant:
			if cache, ok := m.cachedContent[msg.ID]; ok && cache.width == m.width {
				m.uiMessages = append(m.uiMessages, cache.content...)
				continue
			}
			isSummary := m.session.SummaryMessageID == msg.ID

			assistantMessages := renderAssistantMessage(
				msg,
				inx,
				m.messages,
				m.app.Messages,
				m.currentMsgID,
				isSummary,
				m.width,
				pos,
				// Alternate-screen path: the viewport owns the whole transcript
				// and nothing was printed, so the reasoning quote belongs here.
				false,
			)
			for _, msg := range assistantMessages {
				m.uiMessages = append(m.uiMessages, msg)
				pos += msg.height + blockGap
			}
			m.cachedContent[msg.ID] = cacheItem{
				width:   m.width,
				content: assistantMessages,
			}
		}
	}

	emitCopies(len(m.messages), true)

	messages := make([]string, 0)
	for _, v := range m.uiMessages {
		messages = append(messages, lipgloss.JoinVertical(lipgloss.Left, v.content),
			baseStyle.
				Width(m.width).
				Render(
					strings.Repeat(nl, blockGap-1),
				),
		)
	}

	m.viewport.SetContent(
		baseStyle.
			Width(m.width).
			Render(
				lipgloss.JoinVertical(
					lipgloss.Top,
					messages...,
				),
			),
	)
}

func (m *messagesCmp) View() string {
	baseStyle := styles.BaseStyle()

	if m.rendering {
		return baseStyle.
			Width(m.width).
			Render(
				lipgloss.JoinVertical(
					lipgloss.Top,
					"Loading...",
					m.working(),
					m.help(),
				),
			)
	}
	if len(m.messages) == 0 {
		content := baseStyle.
			Width(m.width).
			Height(m.height - 1).
			Render(
				m.initialScreen(),
			)

		return baseStyle.
			Width(m.width).
			Render(
				lipgloss.JoinVertical(
					lipgloss.Top,
					content,
					"",
					m.help(),
				),
			)
	}

	view := m.viewport.View()
	meterRow := m.meterRow()
	if meterRow != "" {
		// The meter takes one row; the viewport gives up its oldest one so the
		// frame keeps its height.
		if i := strings.IndexByte(view, '\n'); i >= 0 {
			view = view[i+1:]
		}
	}
	parts := []string{view}
	if checklist := m.TaskChecklistView(); checklist != "" {
		parts = append(parts, checklist)
	}
	parts = append(parts, m.working())
	if meterRow != "" {
		parts = append(parts, meterRow)
	}
	parts = append(parts, m.help())
	return baseStyle.
		Width(m.width).
		Render(
			lipgloss.JoinVertical(
				lipgloss.Top,
				parts...,
			),
		)
}

func hasToolsWithoutResponse(messages []message.Message) bool {
	toolCalls := make([]message.ToolCall, 0)
	toolResults := make([]message.ToolResult, 0)
	for _, m := range messages {
		toolCalls = append(toolCalls, m.ToolCalls()...)
		toolResults = append(toolResults, m.ToolResults()...)
	}

	for _, v := range toolCalls {
		found := false
		for _, r := range toolResults {
			if v.ID == r.ToolCallID {
				found = true
				break
			}
		}
		if !found && v.Finished {
			return true
		}
	}
	return false
}

func hasUnfinishedToolCalls(messages []message.Message) bool {
	toolCalls := make([]message.ToolCall, 0)
	for _, m := range messages {
		toolCalls = append(toolCalls, m.ToolCalls()...)
	}
	for _, v := range toolCalls {
		if !v.Finished {
			return true
		}
	}
	return false
}

// coldStartHint is when a quiet wait stops reading as "just a moment" and
// starts reading as "is this broken?". Measured 2026-08-18: warm models on
// NVIDIA NIM answer in well under a second, while a cold one took 12–19s. So a
// wait past ~12s is very likely a warm-up, and that is exactly when the user
// most needs telling.
const coldStartHint = 12 * time.Second

// coldStartMessage explains a long quiet phase. There are two, because there are
// two different causes and they need different advice.
//
// Streaming on: silence means nothing has come back yet, which usually IS a cold
// endpoint. Streaming off (the austere and constrained connection profiles):
// silence is expected for the whole generation, because the reply is delivered in
// one piece. Telling someone on a healthy link that their endpoint is warming up
// is worse than saying nothing.
func coldStartMessage() string {
	if config.StreamRepliesEnabled() {
		return "🦍 Still waiting on the model — a quiet endpoint is usually warming up, not " +
			"stuck. First reply can take a minute on a shared/free model. Press esc to cancel."
	}
	return "🦍 The quiet is expected here. Your connection profile receives the whole answer " +
		"in one piece instead of word by word, so nothing appears until it is finished — that " +
		"uses about 27 times less data for the same reply. This is not a stalled connection. " +
		"To watch it type instead, pick a faster profile with /connection. Press esc to cancel."
}

// arrivesWholeSuffix is the FOOTER half of the same message. It must stay short:
// the footer is exactly FooterReservedRows (1) tall and lipgloss WRAPS rather
// than truncates, so a long string here becomes a second row and breaks the
// cursor-erase invariant printer.go depends on. The full sentence goes to the
// transcript via coldStartMessage.
func arrivesWholeSuffix() string {
	if config.StreamRepliesEnabled() {
		return ""
	}
	// Kept to a few characters on purpose. working_label_test.go caps the whole
	// label at 32 bytes because the footer is one row and lipgloss WRAPS; the
	// first version of this suffix was 23 bytes and pushed the worst case to 42,
	// which would have become a second row. The full sentence is in the toast.
	// ASCII ONLY. The first version used a middot separator and
	// TestNothingThatDrawsUsesAmbiguousWidthCharacters rejected it: U+00B7 is
	// East Asian Ambiguous, so lipgloss measures 1 column where a CJK-configured
	// terminal draws 2, and the footer silently wraps into a second row. See
	// internal/tui/styles/ascii.go.
	return " (one piece)"
}

// elapsedInPhase is how long the current step has been running, or 0 if the
// clock is not set (the first frame of a phase, before Update has stamped it).
func (m *messagesCmp) elapsedInPhase() time.Duration {
	if m.taskSince.IsZero() {
		return 0
	}
	return time.Since(m.taskSince)
}

// isPreTokenPhase reports whether a phase is a wait for the model's FIRST
// output, as opposed to a tool round-trip. Only these get the cold-start
// explanation, because only these are the "is it warming up or hung?" ambiguity
// — calling a tool wait a model warm-up would be a plain lie.
func isPreTokenPhase(task string) bool {
	return task == "Thinking..." || task == "Generating..."
}

// shouldColdStartWarn is the toast decision, pulled out of Update so it can be
// tested without driving the whole event loop. It fires once a pre-token phase
// has been quiet past the measured threshold.
func shouldColdStartWarn(task string, elapsed time.Duration) bool {
	return isPreTokenPhase(task) && elapsed >= coldStartHint
}

// workingLabel turns a phase and its elapsed time into the footer text.
//
// It is deliberately SHORT — the footer is exactly FooterReservedRows (1) tall,
// and lipgloss WRAPS rather than truncates, so a long string here would become a
// second row and break the cursor-erase invariant printer.go depends on. So the
// footer only ever counts: "Thinking... (20s)". The sentence that EXPLAINS a
// long wait is emitted once as an info toast from Update (see coldStartToast),
// where length is free. This split is the same one the helper heartbeat uses.
func (m *messagesCmp) workingLabel(task string, elapsed time.Duration) string {
	if task == "" {
		return ""
	}
	suffix := ""
	if isPreTokenPhase(task) {
		suffix = arrivesWholeSuffix()
	}
	if secs := int(elapsed.Seconds()); secs > 0 {
		return fmt.Sprintf("%s (%ds)%s", task, secs, suffix)
	}
	return task + suffix
}

// activeToolAction returns the current running tool's "<verb>: <detail>" label
// (e.g. "running: go test ./...", "reading: layout.go") when an assistant
// message has a tool call without a response yet.
func activeToolAction(messages []message.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		if msg.Role != message.Assistant {
			continue
		}
		calls := msg.ToolCalls()
		for j := len(calls) - 1; j >= 0; j-- {
			tc := calls[j]
			if findToolResponse(tc.ID, messages) != nil {
				continue
			}
			verb := liveToolVerb(tc)
			det := toolStepDetail(tc)
			if det != "" {
				return verb + ": " + det
			}
			return verb
		}
		break
	}
	return ""
}

func liveToolVerb(tc message.ToolCall) string {
	spec := stepSpecFor(tc)
	switch spec.verb {
	case "Ran":
		return "running"
	case "Read":
		return "reading"
	case "Edited":
		return "editing"
	case "Wrote":
		return "writing"
	case "Listed":
		return "listing"
	case "Searched":
		return "searching"
	case "Fetched":
		return "fetching"
	default:
		return strings.ToLower(spec.verb)
	}
}

// formatLiveGorillaLine builds the single in-place working line (order 10):
//
//	🦍 Gorilla is analyzing this... with science... | running: go test ./... | 21s
//	🦍 Gorilla is thinking... (hard job) | 8s
//
// When maxWidth is too narrow, the action is shortened first, then the gorilla
// message; the elapsed time is always visible and the line never wraps.
func formatLiveGorillaLine(task, action string, elapsed time.Duration, maxWidth int) string {
	secs := int(elapsed.Seconds())
	timePart := fmt.Sprintf("%ds", secs)

	var msgPart string
	if action != "" {
		msgPart = "🦍 Gorilla is analyzing this... with science..."
	} else if task == "Thinking..." {
		msgPart = "🦍 Gorilla is thinking... (hard job)"
	} else {
		msgPart = "🦍 Gorilla is analyzing this... with science..."
		if task != "" {
			action = strings.TrimSuffix(strings.ToLower(task), "...")
		}
	}

	build := func(m, a string) string {
		if a != "" {
			return m + " | " + a + " | " + timePart
		}
		return m + " | " + timePart
	}

	line := build(msgPart, action)
	if maxWidth <= 0 || lipgloss.Width(line) <= maxWidth {
		return line
	}
	// Shorten action first.
	if action != "" {
		overhead := lipgloss.Width(msgPart) + len(" | ") + len(" | ") + lipgloss.Width(timePart)
		if avail := maxWidth - overhead; avail >= 4 {
			return build(msgPart, ansi.Truncate(action, avail, "..."))
		}
		// Drop action if it cannot fit at all.
		action = ""
		line = build(msgPart, "")
		if lipgloss.Width(line) <= maxWidth {
			return line
		}
	}
	// Shorten message next, keeping timePart always visible.
	overhead := len(" | ") + lipgloss.Width(timePart)
	if avail := maxWidth - overhead; avail >= 4 {
		return ansi.Truncate(msgPart, avail, "...") + " | " + timePart
	}
	return ansi.Truncate(timePart, maxWidth, "")
}

func (m *messagesCmp) working() string {
	text := ""
	// P148: idle, with a background command running (or just ended): its one live line.
	if !(m.IsAgentWorking() && len(m.messages) > 0) {
		if line := bgStatusLine(time.Now(), m.width); line != "" {
			return line
		}
	}
	if m.IsAgentWorking() && len(m.messages) > 0 {
		t := theme.CurrentTheme()
		baseStyle := styles.BaseStyle()

		task := m.taskLabel_()
		if isCompactLayout() {
			action := activeToolAction(m.messages)
			line := formatLiveGorillaLine(task, action, m.elapsedInPhase(), m.width)
			if line != "" {
				return baseStyle.
					MaxWidth(m.width).
					Foreground(t.Primary()).
					Bold(true).
					Render(line)
			}
		}
		// GORILLA OVERRIDE: show how long this step has been quiet, and once it
		// crosses the measured cold-start threshold, say so in words. Silence on
		// a shared endpoint is usually a model warming up, not a crash — the
		// program should say which. Only the pre-first-token phases carry the
		// reassurance: "Waiting for tool response" is a different wait and has
		// its own honest label.
		label := m.workingLabel(task, m.elapsedInPhase())
		if label != "" {
			text += baseStyle.
				Width(m.width).
				Foreground(t.Primary()).
				Bold(true).
				Render(fmt.Sprintf("%s %s ", m.spinner.View(), label))
		}
	}
	return text
}

func (m *messagesCmp) help() string {
	t := theme.CurrentTheme()
	baseStyle := styles.BaseStyle()

	text := ""

	if m.app.CoderAgent.IsBusy() {
		text += lipgloss.JoinHorizontal(
			lipgloss.Left,
			baseStyle.Foreground(t.TextMuted()).Bold(true).Render("press "),
			baseStyle.Foreground(t.Text()).Bold(true).Render("esc"),
			baseStyle.Foreground(t.TextMuted()).Bold(true).Render(" to exit cancel"),
		)
	} else {
		text += lipgloss.JoinHorizontal(
			lipgloss.Left,
			baseStyle.Foreground(t.TextMuted()).Bold(true).Render("press "),
			baseStyle.Foreground(t.Text()).Bold(true).Render("enter"),
			baseStyle.Foreground(t.TextMuted()).Bold(true).Render(" to send the message,"),
			baseStyle.Foreground(t.TextMuted()).Bold(true).Render(" write"),
			baseStyle.Foreground(t.Text()).Bold(true).Render(" \\"),
			baseStyle.Foreground(t.TextMuted()).Bold(true).Render(" and enter to add a new line"),
		)
	}
	return baseStyle.
		Width(m.width).
		Render(text)
}

func (m *messagesCmp) initialScreen() string {
	baseStyle := styles.BaseStyle()

	return baseStyle.Width(m.width).Render(
		lipgloss.JoinVertical(
			lipgloss.Top,
			header(m.width, baseStyle),
			"",
			lspsConfigured(m.width, baseStyle),
		),
	)
}

func (m *messagesCmp) rerender() {
	for _, msg := range m.messages {
		delete(m.cachedContent, msg.ID)
	}
	m.renderView()
}

func (m *messagesCmp) SetSize(width, height int) tea.Cmd {
	if m.width == width && m.height == height {
		return nil
	}
	m.width = width
	m.height = height
	m.viewport.Width = width
	m.viewport.Height = height - 2
	m.attachments.Width = width + 40
	m.attachments.Height = 3
	m.rerender()
	return nil
}

func (m *messagesCmp) GetSize() (int, int) {
	return m.width, m.height
}

func (m *messagesCmp) SetSession(session session.Session) tea.Cmd {
	if m.session.ID == session.ID {
		return nil
	}
	m.session = session
	messages, err := m.app.Messages.List(context.Background(), session.ID)
	if err != nil {
		return util.ReportError(err)
	}
	m.messages = messages
	if len(m.messages) > 0 {
		m.currentMsgID = m.messages[len(m.messages)-1].ID
	}
	delete(m.cachedContent, m.currentMsgID)
	// GORILLA OVERRIDE: in scrollback mode, loading a session prints its history
	// into the terminal rather than filling a viewport. printed is reset first so
	// the newly loaded messages are emitted; anything already in the terminal from
	// a previous session stays there, as history should.
	if m.scrollback {
		m.forgetPrinted()
		m.rendering = false
		// Ordered, not batched — see the note in Update. A session's history
		// printed out of order cannot be repaired.
		return tea.Sequence(m.printPending()...)
	}
	m.rendering = true
	return func() tea.Msg {
		m.renderView()
		return renderFinishedMsg{}
	}
}

func (m *messagesCmp) BindingKeys() []key.Binding {
	return []key.Binding{
		m.viewport.KeyMap.PageDown,
		m.viewport.KeyMap.PageUp,
		m.viewport.KeyMap.HalfPageUp,
		m.viewport.KeyMap.HalfPageDown,
	}
}

func NewMessagesCmp(app *app.App) tea.Model {
	s := spinner.New()
	s.Spinner = spinner.Pulse
	vp := viewport.New(0, 0)
	attachmets := viewport.New(0, 0)
	vp.KeyMap.PageUp = messageKeys.PageUp
	vp.KeyMap.PageDown = messageKeys.PageDown
	vp.KeyMap.HalfPageUp = messageKeys.HalfPageUp
	vp.KeyMap.HalfPageDown = messageKeys.HalfPageDown
	return &messagesCmp{
		app:           app,
		cachedContent: make(map[string]cacheItem),
		viewport:      vp,
		spinner:       s,
		attachments:   attachmets,
		// GORILLA OVERRIDE: read once, at construction. The buffer the program
		// draws on is chosen when the program starts, so this cannot change
		// mid-session — and a component that re-read it every frame could end up
		// printing into a screen that keeps no history of the print.
		scrollback: !config.AlternateScreenEnabled(),
		printed:    make(map[string]bool),

		reasonedLines:   make(map[string]int),
		reasoningOpened: make(map[string]bool),
	}
}

// meterRow renders the live token meter line, empty when there is nothing to say.
func (m *messagesCmp) meterRow() string {
	line := m.meterLine(m.width)
	if line == "" {
		return ""
	}
	return line // already coloured by speed
}

// meterLine is the meter text alone.
func (m *messagesCmp) meterLine(width int) string {
	line, _ := m.MeterView(width) // enabled is only for the footer, which reserves the row
	return line
}

// MeterView is the live token meter (G5.1) as one line of at most width
// columns. enabled is false when /settings turned it off, so the caller knows
// whether to reserve the row. The line is "" before the first turn.
func (m *messagesCmp) MeterView(width int) (line string, enabled bool) {
	if !config.MeterEnabled() {
		return "", false
	}
	working := m.IsAgentWorking() && len(m.messages) > 0
	tool, toolFor := "", time.Duration(0)
	m.tool.Observe(time.Now(), m.messages) // also files a finished tool's time in the history
	if working && m.tool.id != "" {
		tool, toolFor = toolName(m.tool.name), time.Since(m.tool.since)
	}
	ctx := m.session.PromptTokens + m.session.CompletionTokens
	var final *message.Speed
	if !working {
		for i := len(m.messages) - 1; i >= 0; i-- {
			if m.messages[i].Role == message.Assistant {
				if sp := m.messages[i].Speed(); sp != nil {
					c := *sp
					final = &c
				}
				break
			}
		}
	}
	m.meter.SetFinal(final)
	d := m.meter.Update(time.Now(), working, tool, toolFor, provider.CurrentProgress(), ctx, coderContextWindow())
	folder := ""
	if cfg := config.Get(); cfg != nil {
		folder = cfg.WorkingDir
	}
	return renderFooterLine(d, width, config.MeterStyle(), folder), true
}

// turnChars counts the thinking and answer characters received in this turn.
func (m *messagesCmp) turnChars() (think, answer int) {
	for i := len(m.messages) - 1; i >= 0; i-- {
		if m.messages[i].Role == message.User {
			break
		}
		if m.messages[i].Role == message.Assistant {
			think += len(m.messages[i].ReasoningContent().Thinking)
			answer += len(m.messages[i].Content().Text)
		}
	}
	return think, answer
}
