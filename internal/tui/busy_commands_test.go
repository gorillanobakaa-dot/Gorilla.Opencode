package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/commands"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
)

func turnModel(busy bool) appModel {
	return appModel{
		app:             &app.App{CoderAgent: &order16BusyAgent{busy: busy}},
		selectedSession: session.Session{ID: "s1"},
	}
}

// Plan G4.2: the four things every command must do, from the one table.
func TestEveryCommandWhileIdleAndBusyAndInHelpAndDocs(t *testing.T) {
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "COMMANDS.md"))
	if err != nil {
		t.Fatal(err)
	}
	page := strings.ReplaceAll(string(docs), "\r\n", "\n")
	for _, c := range commands.All {
		msg := chat.SlashCommandMsg{Name: c.Name}
		// idle: never queued.
		if _, _, held := turnModel(false).queueWhileBusy(msg); held {
			t.Errorf("/%s is queued while nothing runs", c.Name)
		}
		// busy: runs now, or is visibly queued. Never refused.
		m, cmd, held := turnModel(true).queueWhileBusy(msg)
		if held == commands.RunsWhileBusy(c.Name, "") {
			t.Errorf("/%s: held=%v disagrees with the command table", c.Name, held)
		}
		if held && (cmd == nil || (len(m.queuedCommands) != 1 && !c.NeedsHelpers)) {
			t.Errorf("/%s: held without a banner and a place in the queue", c.Name)
		}
		// /help shows it with its busy behaviour, and so does the page.
		if c.Summary == "" || c.BusyText() == "" {
			t.Errorf("/%s: /help has nothing to say about it", c.Name)
		}
		if !strings.Contains(page, "`/"+c.Name) || !strings.Contains(page, c.BusyText()) {
			t.Errorf("/%s: docs/COMMANDS.md does not document it", c.Name)
		}
	}
}

// The classes from the audit: showing and setting run at once, swapping and
// starting work wait their turn.
func TestBusyBehaviourFollowsTheClass(t *testing.T) {
	for _, c := range commands.All {
		runs := commands.RunsWhileBusy(c.Name, "")
		switch c.Class {
		case commands.ClassShow, commands.ClassSetting:
			if !runs {
				t.Errorf("/%s (class %s) must run while the agent works", c.Name, c.Class)
			}
		case commands.ClassSwap:
			if runs != (c.Name == "clear" || c.Name == "compact") {
				t.Errorf("/%s replaces the model or session; it must wait (clear cancels, compact queues itself)", c.Name)
			}
		}
	}
	// Task-sending forms wait; the toggles do not.
	for _, w := range []struct {
		word, args string
		runs       bool
	}{
		{"goal", "", true}, {"yolo", "OFF", true}, {"yolo", "fix it", false},
		{"plan", "exit", true}, {"plan", "go", false}, {"osint", "--recover", true},
		{"osint", "why", false}, {"review", "", false}, {"review", "help", true},
		{"add-dir", `C:\other`, true}, {"find", "slow pc", true},
	} {
		if commands.RunsWhileBusy(w.word, w.args) != w.runs {
			t.Errorf("/%s %s: runs while busy = %v, want %v", w.word, w.args, !w.runs, w.runs)
		}
	}
}

func TestQueuedCommandsRunOnlyAfterTheTurnEnds(t *testing.T) {
	m := turnModel(true)
	m.queuedCommands = []chat.SlashCommandMsg{{Name: "nosuchcommand"}}
	if still, _ := m.runQueuedCommand(); len(still.(appModel).queuedCommands) != 1 {
		t.Fatal("a queued command ran while the turn was still going")
	}
	m.app = turnModel(false).app
	done, cmd := m.runQueuedCommand()
	if len(done.(appModel).queuedCommands) != 0 || cmd == nil {
		t.Fatal("the queued command did not run when the turn ended")
	}
	if queueMayRun(agent.AgentEvent{Done: true, Type: agent.AgentEventTypeResponse}, true) {
		t.Error("a turn handing over to compaction is not free yet")
	}
	if !queueMayRun(agent.AgentEvent{Error: agent.ErrRequestCancelled}, false) {
		t.Error("esc ends the turn, so the queue must run")
	}
}
