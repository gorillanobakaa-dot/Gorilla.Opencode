package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/opencode-ai/opencode/internal/commands"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// GORILLA (2026-12-13, plan G4.2): no slash command answers "agent is working".
// The command table says which run mid-turn; the rest wait here and run, in
// the order typed, when the turn ends.

type runQueuedMsg struct{}

func (a appModel) turnRunning() bool {
	return a.app != nil && a.app.CoderAgent != nil && a.selectedSession.ID != "" &&
		a.app.CoderAgent.IsSessionBusy(a.selectedSession.ID)
}

func helpersOffReason(command string) string {
	return command + " needs helper agents and the helper leash is 0 (Economy mode). Type /work fast or raise helpers in /context, then run it again."
}

// queueWhileBusy takes a command that must not run mid-turn. ok is false when
// the command should be dispatched now (including unknown words, so they get
// the usual "did you mean" answer).
func (a appModel) queueWhileBusy(msg chat.SlashCommandMsg) (appModel, tea.Cmd, bool) {
	c := commands.ByName(msg.Name)
	if c == nil || !a.turnRunning() || commands.RunsWhileBusy(msg.Name, msg.Args) {
		return a, nil, false
	}
	if c.NeedsHelpers && config.MaxSubAgents() == config.SubAgentsNuclear {
		return a, util.ReportWarn(helpersOffReason("/" + c.Name)), true
	}
	a.queuedCommands = append(a.queuedCommands, msg)
	return a, util.ReportInfoEcho(fmt.Sprintf("Queued: /%s runs when this turn ends. esc ends the turn now.", msg.Name)), true
}

// queueMayRun reports whether an agent event leaves the session free. A turn
// that hands over to compaction is not free; the summary's own end event is.
func queueMayRun(e agent.AgentEvent, compactNext bool) bool {
	if e.Error != nil {
		return true
	}
	if !e.Done {
		return false
	}
	return e.Type == agent.AgentEventTypeSummarize || (e.Type == agent.AgentEventTypeResponse && !compactNext)
}

func (a appModel) runQueuedCommand() (tea.Model, tea.Cmd) {
	if len(a.queuedCommands) == 0 || a.turnRunning() || a.isCompacting {
		return a, nil
	}
	next := a.queuedCommands[0]
	a.queuedCommands = a.queuedCommands[1:]
	model, cmd := a.update(next)
	// A swap opens a dialog or changes a setting, so the next one can follow.
	// Anything else starts a turn, and that turn's end brings us back here.
	if c := commands.ByName(next.Name); c != nil && c.Class == commands.ClassSwap {
		if m, ok := model.(appModel); ok && len(m.queuedCommands) > 0 {
			return m, tea.Sequence(cmd, util.CmdHandler(runQueuedMsg{}))
		}
	}
	return model, cmd
}
