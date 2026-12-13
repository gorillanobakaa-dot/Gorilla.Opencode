package agent

// GORILLA OVERRIDE (2026-12-13, plan G2.4): the opt-in spending stops of
// /work. Checked between steps, so no tool call is left without its result and
// everything done so far stays in the conversation.

import (
	"fmt"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/session"
)

func sessionTokens(s session.Session) int64 {
	return s.CumulativePromptTokens + s.CumulativeCompletionTokens
}

// workLimitStop says why no further request may be sent, or "". turnStart is
// what the session had used when this turn began.
func workLimitStop(l config.WorkLimits, s session.Session, turnStart int64) string {
	if l.SessionUSD > 0 && s.Cost >= l.SessionUSD {
		return fmt.Sprintf("Stopped: this session has cost $%.2f and your limit is $%.2f. Raise it with /work budget <dollars>, or /work budget 0 to remove it.", s.Cost, l.SessionUSD)
	}
	if used := sessionTokens(s) - turnStart; l.TurnTokens > 0 && used >= l.TurnTokens {
		return fmt.Sprintf("Stopped: this turn has used %d tokens and your ceiling is %d per turn. Say \"continue\" to go on, or change it with /work tokens <number> (0 removes it).", used, l.TurnTokens)
	}
	return ""
}

// useCheapReader moves a read-only helper to the cheapest model of the same
// provider; it keeps its configured model when there is none cheaper.
func useCheapReader(helper Service) {
	a, ok := helper.(*agent)
	id := config.CheapestReader()
	if !ok || id == "" {
		return
	}
	p, err := createAgentProviderFor(config.AgentTask, id)
	if err != nil {
		logging.Warn("cheap reader not available, keeping the configured model", "model", id, "error", err)
		return
	}
	a.setProv(p)
}
