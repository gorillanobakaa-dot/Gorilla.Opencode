package chat

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

type order16TaskBusyAgent struct {
	agent.Service
	busy bool
}

func (b *order16TaskBusyAgent) IsSessionBusy(_ string) bool { return b.busy }
func (b *order16TaskBusyAgent) IsBusy() bool                { return b.busy }

// TestOrder16a_LiveTaskListShowsRealStepsInMessagesView verifies that while
// the agent is working with real tool calls (one done, one running), the real
// messagesCmp renders the live task checklist in View() and TaskChecklistView()
// while keeping FooterView() strictly FooterReservedRows tall.
func TestOrder16a_LiveTaskListShowsRealStepsInMessagesView(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	a := &app.App{CoderAgent: &order16TaskBusyAgent{busy: true}}
	m := NewMessagesCmp(a).(*messagesCmp)
	m.SetSize(100, 24)
	m.session = session.Session{ID: "s-tasks"}
	m.messages = []message.Message{
		{
			ID:   "u1",
			Role: message.User,
			Parts: []message.ContentPart{
				message.TextContent{Text: "inspect layout.go and run tests"},
			},
		},
		{
			ID:   "a1",
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.ToolCall{ID: "tc1", Name: "view", Input: `{"file_path":"layout.go"}`, Finished: true},
				message.ToolCall{ID: "tc2", Name: "bash", Input: `{"command":"go test ./..."}`, Finished: true},
			},
		},
		{
			ID:   "t1",
			Role: message.Tool,
			Parts: []message.ContentPart{
				message.ToolResult{ToolCallID: "tc1", Content: "package chat"},
			},
		},
	}

	view := ansi.Strip(m.View())
	for _, want := range []string{"1/2 steps", "reading: layout.go", "running: go test ./..."} {
		if !strings.Contains(view, want) {
			t.Errorf("messagesCmp.View() missing live task step %q:\n%s", want, view)
		}
	}

	checklist := ansi.Strip(m.TaskChecklistView())
	if !strings.Contains(checklist, "1/2 steps") || !strings.Contains(checklist, "reading: layout.go") {
		t.Errorf("TaskChecklistView() missing steps:\n%s", checklist)
	}

	// FooterView invariant: always strictly FooterReservedRows tall.
	footer := m.FooterView()
	if strings.Count(footer, "\n")+1 != FooterReservedRows {
		t.Errorf("FooterView() broke FooterReservedRows=%d invariant: %q", FooterReservedRows, footer)
	}

	// When agent stops working, checklist disappears.
	a.CoderAgent.(*order16TaskBusyAgent).busy = false
	if got := m.TaskChecklistView(); got != "" {
		t.Errorf("TaskChecklistView() should be empty when idle, got:\n%s", got)
	}
}
