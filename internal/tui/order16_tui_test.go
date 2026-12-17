package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/page"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

type order16FakeMsgSvc struct {
	message.Service
	msgs []message.Message
}

func (f *order16FakeMsgSvc) List(_ context.Context, _ string) ([]message.Message, error) {
	return f.msgs, nil
}

type order16BusyAgent struct {
	agent.Service
	busy bool
}

func (b *order16BusyAgent) IsSessionBusy(_ string) bool { return b.busy }
func (b *order16BusyAgent) IsBusy() bool                { return b.busy }

// TestOrder16a_CtrlGPensAndClosesStepDetailsInRealAppModel sends real Ctrl+G
// and Esc keys to appModel and reads View().
func TestOrder16a_CtrlGOpensAndClosesStepDetailsInRealAppModel(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	msgs := []message.Message{
		{
			ID:   "u1",
			Role: message.User,
			Parts: []message.ContentPart{
				message.TextContent{Text: "check the build"},
			},
		},
		{
			ID:   "a1",
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ReasoningContent{Thinking: "DETAILED-THOUGHT-XYZ"},
				message.ToolCall{ID: "tc1", Name: "bash", Input: `{"command":"echo hello-order16"}`, Finished: true},
			},
		},
		{
			ID:   "t1",
			Role: message.Tool,
			Parts: []message.ContentPart{
				message.ToolResult{ToolCallID: "tc1", Content: "FULL-OUTPUT-LINE-99\nPermissionDenied: access blocked", IsError: true},
			},
		},
	}

	m := appModel{
		width:           100,
		height:          30,
		currentPage:     page.ChatPage,
		selectedSession: session.Session{ID: "s-ctrlg"},
		app: &app.App{
			Messages: &order16FakeMsgSvc{msgs: msgs},
		},
	}

	// Press Ctrl+G -> step details overlay opens with thought, command, error.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	m = updated.(appModel)
	if !m.showStepDetails {
		t.Fatal("Ctrl+G did not open step details view")
	}
	viewOpen := ansi.Strip(m.stepDetailsOverlay())
	for _, want := range []string{"Step details", "DETAILED-THOUGHT-XYZ", "FULL-OUTPUT-LINE-99", "[ERROR]"} {
		if !strings.Contains(viewOpen, want) {
			t.Errorf("step details overlay missing %q:\n%s", want, viewOpen)
		}
	}

	// Press Ctrl+G again -> closes overlay.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	m = updated.(appModel)
	if m.showStepDetails {
		t.Fatal("second Ctrl+G did not close step details view")
	}

	// Re-open with Ctrl+G, close with Esc.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	m = updated.(appModel)
	if !m.showStepDetails {
		t.Fatal("re-opening with Ctrl+G failed")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(appModel)
	if m.showStepDetails {
		t.Fatal("Esc did not close step details view")
	}
}

// TestOrder16a_CtrlVImageAndTextInRealEditorModel sends real Ctrl+V, right-click,
// and Ctrl+R+r keys to editorCmp and inspects View().
func TestOrder16a_CtrlVImageAndTextInRealEditorModel(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	// Configure a non-vision model to verify the warning before sending.
	cfg := config.Get()
	for id, md := range models.SupportedModels {
		if !md.SupportsAttachments {
			ac := cfg.Agents[config.AgentCoder]
			ac.Model = id
			cfg.Agents[config.AgentCoder] = ac
			break
		}
	}

	a := &app.App{CoderAgent: &order16BusyAgent{busy: false}}
	ed := chat.NewEditorCmp(a)
	ed, _ = ed.Update(tea.WindowSizeMsg{Width: 100, Height: 10})
	if sized, ok := ed.(interface{ SetSize(int, int) tea.Cmd }); ok {
		sized.SetSize(100, 4)
	}

	// 1. Right-click must NEVER attach an image even when clipboard has one.
	restoreImg := chat.SetClipboardImageReaderForTest(func(context.Context) ([]byte, error) {
		return []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, nil
	})
	defer restoreImg()
	restoreTxt := chat.SetClipboardTextReaderForTest(func() (string, error) {
		return "pasted text from clipboard", nil
	})
	defer restoreTxt()

	ed, _ = ed.Update(tea.MouseMsg{Button: tea.MouseButtonRight, Action: tea.MouseActionPress})
	if strings.Contains(ansi.Strip(ed.View()), "picture attached") {
		t.Fatalf("right-click must never attach a picture:\n%s", ansi.Strip(ed.View()))
	}

	// 2. Ctrl+V with image attaches it, shows "1 picture attached" above input,
	//    and warns when model cannot see pictures.
	var cmd tea.Cmd
	ed, cmd = ed.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	view := ansi.Strip(ed.View())
	if !strings.Contains(view, "1 picture attached") {
		t.Fatalf("Ctrl+V with image did not show '1 picture attached' in View():\n%s", view)
	}
	if cmd == nil {
		t.Log("no cmd returned from Ctrl+V")
	} else {
		// Unwrap batch or single msg to verify non-vision warning was emitted.
		warnFound := false
		var check func(tea.Msg)
		check = func(m tea.Msg) {
			switch v := m.(type) {
			case util.InfoMsg:
				if strings.Contains(strings.ToLower(v.Msg), "cannot see pictures") {
					warnFound = true
				}
			case tea.BatchMsg:
				for _, c := range v {
					if c != nil {
						check(c())
					}
				}
			}
		}
		check(cmd())
		if !warnFound {
			t.Errorf("expected warning when attaching picture on a non-vision model")
		}
	}

	// 3. Ctrl+R then r removes the attachment.
	ed, _ = ed.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	ed, _ = ed.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	viewAfterRemove := ansi.Strip(ed.View())
	if strings.Contains(viewAfterRemove, "picture attached") {
		t.Fatalf("Ctrl+R+r did not remove picture attachment:\n%s", viewAfterRemove)
	}

	// 4. Ctrl+V with NO image in clipboard pastes text into the input.
	restoreImg2 := chat.SetClipboardImageReaderForTest(func(context.Context) ([]byte, error) {
		return nil, nil
	})
	defer restoreImg2()
	ed, _ = ed.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	viewText := ansi.Strip(ed.View())
	if !strings.Contains(viewText, "pasted text from clipboard") {
		t.Fatalf("Ctrl+V with text did not paste into input:\n%s", viewText)
	}
}

// TestOrder16a_QueuedMessageShowsWaitingThenDeliveredInRealEditorView sends a
// message while the agent is busy, checks View() for "waiting", drains the
// queue, and checks View() for "delivered".
func TestOrder16a_QueuedMessageShowsWaitingThenDeliveredInRealEditorView(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	sid := "s-queue-order16"
	agent.DropQueued(sid)
	defer agent.DropQueued(sid)

	busyAg := &order16BusyAgent{busy: true}
	a := &app.App{CoderAgent: busyAg}
	ed := chat.NewEditorCmp(a)
	if sized, ok := ed.(interface{ SetSize(int, int) tea.Cmd }); ok {
		sized.SetSize(100, 3)
	}
	ed, _ = ed.Update(chat.SessionSelectedMsg(session.Session{ID: sid}))

	// Type a message while agent is busy and press Enter (ctrl+s bypasses paste settle).
	for _, r := range "check logs too" {
		ed, _ = ed.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	ed, _ = ed.Update(tea.KeyMsg{Type: tea.KeyCtrlS})

	viewWaiting := ansi.Strip(ed.View())
	if !strings.Contains(viewWaiting, "waiting") || !strings.Contains(viewWaiting, "check logs too") {
		t.Fatalf("expected queued message shown as waiting in View():\n%s", viewWaiting)
	}

	// Agent picks up queued message at next tool boundary.
	got := agent.TakeQueued(sid)
	if len(got) != 1 || got[0] != "check logs too" {
		t.Fatalf("TakeQueued = %v, want [check logs too]", got)
	}

	viewDelivered := ansi.Strip(ed.View())
	if !strings.Contains(viewDelivered, "delivered") || !strings.Contains(viewDelivered, "check logs too") {
		t.Fatalf("expected delivered banner in View() after TakeQueued:\n%s", viewDelivered)
	}
}
