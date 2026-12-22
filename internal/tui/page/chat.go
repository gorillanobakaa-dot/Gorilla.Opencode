package page

import (
	"context"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/completions"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
	"github.com/opencode-ai/opencode/internal/tui/layout"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

var ChatPage PageID = "chat"

type chatPage struct {
	app      *app.App
	editor   layout.Container
	messages layout.Container
	// GORILLA OVERRIDE: a typed handle on the editor so the frame owner can cap
	// its height. layout.Container hides the component, and the editor must never
	// render more rows than the window can show — see editorCmp.heightCeiling.
	editorCap chat.HeightCapped
	editorVal interface{ Value() string }
	// GORILLA OVERRIDE: the transcript component, typed for FooterView. Used only
	// when the alternate screen is off, where the conversation is printed into the
	// terminal and the pane itself is never drawn.
	messagesFooter chat.ScrollbackFooter
	// GORILLA OVERRIDE: scrollback mode has no right-hand panel, so the sidebar is
	// held here for its compact rendering in the footer instead. sidebarModel is
	// kept alongside it because the component is not in the layout in that mode and
	// therefore receives no Update unless this page forwards one — without that its
	// token counts and modified-files list would freeze at their initial values.
	scrollback           bool
	sidebarInfo          chat.FooterInfo
	sidebarModel         tea.Model
	layout               layout.SplitPaneLayout
	session              session.Session
	completionDialog     dialog.CompletionDialog
	fileProvider         dialog.CompletionProvider
	slashProvider        dialog.CompletionProvider
	showCompletionDialog bool
}

// FooterView is everything this page draws when the conversation lives in the
// terminal's scrollback instead of a pane: the working indicator, and the prompt.
//
// It must stay short. Outside the alternate screen bubbletea erases its previous
// frame by counting logical lines, so a frame taller than the window leaves the
// erase in the wrong place — one stale copy per redraw. Since the rolling preview
// was removed the transcript contributes exactly chat.FooterReservedRows (one row),
// so what remains is bounded by the prompt.
func (p *chatPage) FooterView(maxRows int) string {
	width, _ := p.layout.GetSize()
	// In scrollback mode the layout itself is not rendered, so its child can
	// retain the one-row/zero-width dimensions from startup while the footer is
	// already being drawn at the real terminal size. Synchronize the editor's
	// width before it measures soft-wrapped rows; otherwise bubbles scrolls a
	// long line horizontally until a later resize happens, hiding the earlier
	// text instead of growing the field immediately.
	if width > 3 {
		// Always propagate the width. The container's outer width can already
		// match the terminal while its bordered child still has the old content
		// width; comparing only the container therefore misses the stale textarea
		// geometry that causes horizontal scrolling.
		_, editorHeight := p.editor.GetSize()
		if editorHeight < 1 {
			editorHeight = 1
		}
		p.editor.SetSize(width, editorHeight)
	}

	// The prompt is not optional; everything else is shed to fit, least important
	// first. Order matters and is deliberate: the session numbers are reference
	// information you can also get from /context, whereas the live preview is the
	// only sign that a reply is arriving at all.
	// GORILLA FIX: cap the field BEFORE rendering it. maxRows is this frame's
	// whole row budget, computed from the window; the editor cannot see the
	// window and previously ignored its allotment entirely, rendering up to 20
	// rows in a 1-row slot. A frame taller than the window breaks bubbletea's
	// inline erase, which is what made a long prompt look pinned to one line on
	// a short terminal.
	//
	// FooterReservedRows is the live-indicator row that reserveLiveRow always
	// adds below; everything else in the frame (the session numbers) is shed by
	// shedToFit when space is short, so the prompt may claim the rest.
	if p.editorCap != nil && maxRows > 0 {
		p.editorCap.SetHeightCeiling(maxRows - chat.FooterReservedRows)
	}
	prompt := p.editor.View()

	var live, tasks, info string
	if p.messagesFooter != nil {
		live = p.messagesFooter.FooterView()
		if tf, ok := p.messagesFooter.(chat.TaskChecklistFooter); ok {
			tasks = tf.TaskChecklistView()
		}
	}
	if p.sidebarInfo != nil {
		info = p.sidebarInfo.CompactView(width)
	}

	// GORILLA FIX: the live row must be RESERVED, not merely included.
	//
	// messagesCmp.FooterView returns the working indicator, or "" when the agent
	// is idle. joinNonEmpty drops any part that is whitespace-only, so the whole
	// frame was one row SHORTER while idle than while working — it grew the
	// moment a turn started and shrank the moment it ended.
	//
	// Bubbletea erases its previous frame by walking the cursor UP by that
	// frame's row count. A frame whose height changes between renders therefore
	// erases the wrong number of rows every time the agent starts or stops, which
	// is what made the footer march down the screen and then jump back up instead
	// of settling at the bottom like gemini-cli or codex. Same root cause as the
	// v0.1.50 "text vanishes" bug: a frame that shrinks over-reaches.
	//
	// Reserving the row here rather than making FooterView return padding keeps
	// the fix where the height is decided. It also cannot be undone by a future
	// change to joinNonEmpty, because the row no longer depends on being
	// non-empty to survive.
	//
	// GORILLA FIX: a blank row between what you are TYPING and the session
	// numbers. Without it the input line butts straight against
	// "model ... context ... spent ...", so the prompt and the statistics read as one
	// block and the cursor is hard to find. A gap already existed ABOVE the
	// prompt (the reserved live row); this is its counterpart below.
	//
	// Added only when there is an info block to separate from, which keeps the
	// frame height constant: info is empty only when the width is unknown, and
	// nothing is drawn then anyway.
	if strings.TrimSpace(info) != "" {
		info = "\n" + info
	}
	if p.showCompletionDialog {
		p.completionDialog.SetWidth(width)
		if cv := p.completionDialog.View(); strings.TrimSpace(cv) != "" {
			if tasks != "" {
				tasks = tasks + "\n" + cv
			} else {
				tasks = cv
			}
		}
	}
	return reserveLiveRow(live, shedToFit(maxRows-chat.FooterReservedRows,
		footerArrangements(tasks, prompt, info)))
}

// reserveLiveRow puts the working indicator above the rest of the footer,
// always occupying exactly chat.FooterReservedRows rows whether or not it has
// anything to say.
func reserveLiveRow(live, rest string) string {
	lines := make([]string, 0, chat.FooterReservedRows+1)
	liveLines := strings.Split(live, "\n")
	for i := 0; i < chat.FooterReservedRows; i++ {
		if i < len(liveLines) && strings.TrimSpace(liveLines[i]) != "" {
			lines = append(lines, liveLines[i])
			continue
		}
		lines = append(lines, "")
	}
	if strings.TrimSpace(rest) != "" {
		lines = append(lines, rest)
	}
	// JoinVertical, not joinNonEmpty: the blank reserved rows are the point.
	return lipgloss.JoinVertical(lipgloss.Top, lines...)
}

// footerArrangements lists the footer's possible contents from most to least
// complete. The order encodes what gets given up first when the window is short,
// and it is a named function so a test can assert that priority — an order chosen
// inline is an order nothing checks.
//
// The session's numbers are shed before the live preview: they are reference
// information also reachable from /context, whereas the preview is the only sign
// that a reply is arriving at all. The prompt appears in every arrangement, because
// a program with no visible prompt looks broken rather than cramped.
//
// Within an arrangement the numbers sit BELOW the prompt: they change on every
// token, and a block that reflows above the prompt would shift the line being
// typed on.
func footerArrangements(live, prompt, info string) [][]string {
	return [][]string{
		{live, prompt, info},
		{live, prompt},
		{prompt},
	}
}

// shedToFit returns the first arrangement that fits maxRows, or the last one if
// none do.
//
// Separated from FooterView so it can be tested without an app: the arithmetic is
// the part that matters, and a test that drove a whole chatPage would need a
// database, a history service and an agent to assert something about row counts.
// maxRows <= 0 means "unknown size", where refusing to render is worse than
// rendering the fullest arrangement.
func shedToFit(maxRows int, attempts [][]string) string {
	var view string
	for _, attempt := range attempts {
		view = joinNonEmpty(attempt)
		if maxRows <= 0 || lipgloss.Height(view) <= maxRows {
			return view
		}
	}
	// Nothing fit, not even the last and smallest arrangement. Return it anyway: a
	// window this short cannot really be used, but a program showing no prompt at
	// all looks broken rather than cramped.
	return view
}

func joinNonEmpty(parts []string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return lipgloss.JoinVertical(lipgloss.Top, kept...)
}

type ChatKeyMap struct {
	ShowCompletionDialog key.Binding
	NewSession           key.Binding
	Cancel               key.Binding
}

var keyMap = ChatKeyMap{
	ShowCompletionDialog: key.NewBinding(
		key.WithKeys("@"),
		key.WithHelp("@", "Complete"),
	),
	NewSession: key.NewBinding(
		key.WithKeys("ctrl+n"),
		key.WithHelp("ctrl+n", "new session"),
	),
	Cancel: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "cancel"),
	),
}

func (p *chatPage) Init() tea.Cmd {
	cmds := []tea.Cmd{
		p.layout.Init(),
		p.completionDialog.Init(),
	}
	return tea.Batch(cmds...)
}

func (p *chatPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		cmd := p.layout.SetSize(msg.Width, msg.Height)
		cmds = append(cmds, cmd)
	case chat.EditorHeightMsg:
		// GORILLA OVERRIDE: the editor grew/shrank with its content — give it
		// exactly the rows it asked for and let the message list take the rest.
		// msg.Height is CONTENT rows, so add the container's own border/padding
		// or the content gets squeezed to zero rows and the input box vanishes.
		cmds = append(cmds, p.layout.SetBottomHeight(msg.Height+p.editor.VerticalChrome()))
	case dialog.CompletionDialogCloseMsg:
		p.showCompletionDialog = false
	case chat.SendMsg:
		cmd := p.sendMessage(msg.Text, msg.Attachments)
		if cmd != nil {
			return p, cmd
		}
	case dialog.CommandRunCustomMsg:
		// Check if the agent is busy before executing custom commands
		if p.app.CoderAgent.IsBusy() {
			return p, util.ReportWarn("Agent is busy, please wait before executing a command...")
		}

		// Process the command content with arguments if any
		content := msg.Content
		if msg.Args != nil {
			// Replace all named arguments with their values
			for name, value := range msg.Args {
				placeholder := "$" + name
				content = strings.ReplaceAll(content, placeholder, value)
			}
		}

		// Handle custom command execution
		cmd := p.sendMessage(content, nil)
		if cmd != nil {
			return p, cmd
		}
	case chat.SessionSelectedMsg:
		if p.session.ID == "" {
			cmd := p.setSidebar()
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		p.session = msg
	case chat.NewSessionMsg:
		// GORILLA OVERRIDE: /clear routes here so it does exactly what
		// the built-in new-session keybinding does — reset the page's
		// session and clear the sidebar, not just wipe the message list.
		p.session = session.Session{}
		p.showCompletionDialog = false // the /clear popup goes with the chat
		return p, tea.Batch(
			p.clearSidebar(),
			util.CmdHandler(chat.SessionClearedMsg{}),
		)
	case tea.KeyMsg:
		if p.showCompletionDialog {
			context, contextCmd := p.completionDialog.Update(msg)
			p.completionDialog = context.(dialog.CompletionDialog)
			cmds = append(cmds, contextCmd)
			switch msg.String() {
			case "enter", "tab", "up", "down", "esc":
				return p, tea.Batch(cmds...)
			}
			// Fall through so typed characters & backspace also update the editor.
			u, cmd := p.layout.Update(msg)
			cmds = append(cmds, cmd)
			p.layout = u.(layout.SplitPaneLayout)
			return p, tea.Batch(cmds...)
		}
		// Order 16 Part 4: "/" as the first character of an empty input opens
		// slash-command completion (never on paste, never mid-sentence).
		if msg.Type == tea.KeyRunes && !msg.Paste && string(msg.Runes) == "/" &&
			p.slashProvider != nil && p.editorValue() == "" {
			p.completionDialog.SetProvider(p.slashProvider, true)
			p.showCompletionDialog = true
			context, contextCmd := p.completionDialog.Update(msg)
			p.completionDialog = context.(dialog.CompletionDialog)
			cmds = append(cmds, contextCmd)
			u, cmd := p.layout.Update(msg)
			cmds = append(cmds, cmd)
			p.layout = u.(layout.SplitPaneLayout)
			return p, tea.Batch(cmds...)
		}
		switch {
		case key.Matches(msg, keyMap.ShowCompletionDialog) && !msg.Paste:
			if p.fileProvider != nil {
				p.completionDialog.SetProvider(p.fileProvider, false)
			}
			p.showCompletionDialog = true
			// Continue sending keys to layout->chat
		case key.Matches(msg, keyMap.NewSession):
			p.session = session.Session{}
			return p, tea.Batch(
				p.clearSidebar(),
				util.CmdHandler(chat.SessionClearedMsg{}),
			)
		case key.Matches(msg, keyMap.Cancel):
			if p.session.ID != "" {
				// Cancel the current session's generation process
				// This allows users to interrupt long-running operations
				// GORILLA OVERRIDE (2026-11-14): while a tool runs, Esc stops that
				// tool only and the model asks continue / change; with no tool
				// running (the model is writing) it cancels the run as before.
				busy := p.app.CoderAgent.IsSessionBusy(p.session.ID)
				toolStopped := agent.InterruptTool(p.session.ID)
				if !toolStopped {
					p.app.CoderAgent.Cancel(p.session.ID)
				}
				// GORILLA OVERRIDE (2026-11-15): owner test v0.1.162-13: Esc
				// stopped the run but nothing asked "continue or change?".
				// Say it on screen whichever way the run was stopped, so the
				// question never depends on the model remembering to ask.
				if busy {
					return p, util.ReportInfoEcho(escStoppedNotice(toolStopped))
				}
				return p, nil
			}
		}
	}
	if p.showCompletionDialog {
		if _, isKey := msg.(tea.KeyMsg); !isKey {
			context, contextCmd := p.completionDialog.Update(msg)
			p.completionDialog = context.(dialog.CompletionDialog)
			cmds = append(cmds, contextCmd)
		}
	}

	u, cmd := p.layout.Update(msg)
	cmds = append(cmds, cmd)
	p.layout = u.(layout.SplitPaneLayout)

	// GORILLA OVERRIDE: the sidebar is not in the layout in scrollback mode, so it
	// would never see a message. Forward one, or its token counts and modified-files
	// list stay frozen at whatever they were when the session opened.
	if p.scrollback && p.sidebarModel != nil {
		sm, sideCmd := p.sidebarModel.Update(msg)
		p.sidebarModel = sm
		if info, ok := sm.(chat.FooterInfo); ok {
			p.sidebarInfo = info
		}
		cmds = append(cmds, sideCmd)
	}

	return p, tea.Batch(cmds...)
}

func (p *chatPage) setSidebar() tea.Cmd {
	model := chat.NewSidebarCmp(p.session, p.app.History)

	// GORILLA OVERRIDE: sidebar is never added to the layout — no right panel, ever.
	// The component is still initialised (Init starts the modified-files scan)
	// and kept for its compact footer rendering in scrollback mode.
	if info, ok := model.(chat.FooterInfo); ok {
		p.sidebarInfo = info
	}
	p.sidebarModel = model
	return model.Init()
}

func (p *chatPage) clearSidebar() tea.Cmd {
	p.sidebarInfo, p.sidebarModel = nil, nil
	// GORILLA OVERRIDE: sidebar is never in the layout, nothing to clear there.
	return nil
}

func (p *chatPage) sendMessage(text string, attachments []message.Attachment) tea.Cmd {
	// GORILLA OVERRIDE (2026-10-25): an unusable configured model is not
	// replaced behind the person's back (config/model_choice.go). Until a
	// model is picked, a send opens the picker and sends nothing.
	if config.ModelChoicePending() {
		open := util.CmdHandler(dialog.OpenModelChoiceMsg{})
		if config.SaidBefore("model-choice-nothing-sent") {
			return open
		}
		return tea.Batch(
			open,
			util.ReportWarn("Nothing was sent: "+config.PendingChoiceSummary()+". Pick a model, then send again."),
		)
	}
	var cmds []tea.Cmd
	if p.session.ID == "" {
		title := agent.TitleFromRequest(text)
		if title == "" {
			title = "New Session"
		}
		session, err := p.app.Sessions.Create(context.Background(), title)
		if err != nil {
			return util.ReportError(err)
		}

		p.session = session
		cmd := p.setSidebar()
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		cmds = append(cmds, util.CmdHandler(chat.SessionSelectedMsg(session)))
	}

	_, err := p.app.CoderAgent.Run(context.Background(), p.session.ID, text, attachments...)
	if err != nil {
		return util.ReportError(err)
	}
	return tea.Batch(cmds...)
}

// EditorText is what the chat box holds.
func (p *chatPage) EditorText() string {
	if v, ok := p.editorCap.(interface{ Value() string }); ok {
		return v.Value()
	}
	return ""
}

func (p *chatPage) SetSize(width, height int) tea.Cmd {
	return p.layout.SetSize(width, height)
}

// MeterView is the live token meter line for the bottom of the screen (G5.1).
func (p *chatPage) MeterView(width int) (string, bool) {
	if mf, ok := p.messagesFooter.(chat.MeterFooter); ok {
		return mf.MeterView(width)
	}
	return "", false
}

func (p *chatPage) GetSize() (int, int) {
	return p.layout.GetSize()
}

func (p *chatPage) View() string {
	layoutView := p.layout.View()

	if p.showCompletionDialog {
		_, layoutHeight := p.layout.GetSize()
		editorWidth, editorHeight := p.editor.GetSize()

		p.completionDialog.SetWidth(editorWidth)
		overlay := p.completionDialog.View()

		layoutView = layout.PlaceOverlay(
			0,
			layoutHeight-editorHeight-lipgloss.Height(overlay),
			overlay,
			layoutView,
			false,
		)
	}

	return clampToHeight(layoutView, p.height())
}

func (p *chatPage) height() int {
	_, h := p.layout.GetSize()
	return h
}

// clampToHeight is the last guarantee that the chat page never draws more rows
// than it was given (owner screenshots 2026-12-17: the frame was one or two rows
// taller than the window at every size, so the top of the screen was pushed off).
// Rows are dropped from the TOP: that is scrolled conversation, still reachable
// by scrolling, while the prompt and the status rows at the bottom must stay.
func clampToHeight(view string, h int) string {
	if h <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	if len(lines) <= h {
		return view
	}
	return strings.Join(lines[len(lines)-h:], "\n")
}

func (p *chatPage) BindingKeys() []key.Binding {
	bindings := layout.KeyMapToSlice(keyMap)
	bindings = append(bindings, p.messages.BindingKeys()...)
	bindings = append(bindings, p.editor.BindingKeys()...)
	return bindings
}

func (p *chatPage) editorValue() string {
	if p.editorVal != nil {
		return p.editorVal.Value()
	}
	return ""
}

func NewChatPage(app *app.App) tea.Model {
	cg := completions.NewFileAndFolderContextGroup()
	slashProv := completions.NewSlashCommandCompletionProvider()
	completionDialog := dialog.NewCompletionDialogCmp(cg)

	messagesModel := chat.NewMessagesCmp(app)
	// GORILLA OVERRIDE (2026-11-21): in scrollback mode there is no bordered
	// pane around the transcript, so horizontal padding steals viewport columns
	// for nothing. Use the full usable width in scrollback mode.
	msgPadding := layout.WithPadding(1, 1, 0, 1)
	if !config.AlternateScreenEnabled() {
		msgPadding = layout.WithPadding(0, 0, 0, 0)
	}
	messagesContainer := layout.NewContainer(
		messagesModel,
		msgPadding,
	)
	editorModel := chat.NewEditorCmp(app)
	editorCap, _ := editorModel.(chat.HeightCapped)
	editorVal, _ := editorModel.(interface{ Value() string })
	editorContainer := layout.NewContainer(
		editorModel,
		layout.WithBorder(true, false, false, false),
	)
	// GORILLA OVERRIDE: keep a typed handle on the transcript component so the
	// footer can be rendered without the messages pane. The container deliberately
	// hides its content, and the handle stays valid because the component's Update
	// returns the same pointer it was called on.
	footer, _ := messagesModel.(chat.ScrollbackFooter)
	return &chatPage{
		app:       app,
		editor:    editorContainer,
		editorCap:        editorCap,
		editorVal:        editorVal,
		messages:         messagesContainer,
		// GORILLA OVERRIDE: read once, as the appModel does. The buffer is chosen
		// when the program starts, so this cannot change mid-session.
		scrollback:       !config.AlternateScreenEnabled(),
		messagesFooter:   footer,
		completionDialog: completionDialog,
		fileProvider:     cg,
		slashProvider:    slashProv,
		layout: layout.NewSplitPane(
			layout.WithLeftPanel(messagesContainer),
			layout.WithBottomPanel(editorContainer),
		),
	}
}

// escStoppedNotice is the question the owner sees after Esc stopped a run.
func escStoppedNotice(toolOnly bool) string {
	if toolOnly {
		return "Stopped the running step. Continue or change? Type \"continue\" to carry on with the plan, or type what to do instead."
	}
	return "Stopped. Continue or change? Type \"continue\" to carry on where it left off, or type what to do instead."
}
