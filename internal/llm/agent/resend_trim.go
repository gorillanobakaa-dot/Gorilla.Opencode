package agent

// GORILLA OVERRIDE (2026-12-13, plan G1.7): a session on a server with no
// prompt cache paid for the whole history on every call (96% of 585K input
// tokens in one run) and the program only warned. When that happens, the
// bodies of tool outputs from earlier turns are now left out of what is sent.
// No model call, and the stored conversation keeps them.

import (
	"fmt"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

const (
	// resentTrimShare and resentTrimPrompt say when re-sending is what the
	// session mostly pays for, and enough of it to matter.
	resentTrimShare  = 0.8
	resentTrimPrompt = 50_000
)

// noteCache remembers, per session, whether the server ever served part of a
// prompt from its cache. Trimming would break such a cache, so it is never
// done there.
func (a *agent) noteCache(sessionID string, u provider.TokenUsage) {
	if u.CacheReadTokens > 0 {
		a.cacheSeen.Store(sessionID, true)
		return
	}
	a.cacheSeen.LoadOrStore(sessionID, false)
}

// trimResent returns the history to send for a new turn. Nothing is trimmed
// before a call of this process has shown that there is no cache.
func (a *agent) trimResent(s session.Session, msgs []message.Message, turnStart int) []message.Message {
	cached, asked := a.cacheSeen.Load(s.ID)
	if !asked || cached.(bool) || s.CumulativePromptTokens < resentTrimPrompt || s.ResentShare() < resentTrimShare {
		return msgs
	}
	trimmed, dropped := elideOldToolResults(msgs, turnStart)
	notePrune(s.ID, "mostly re-sent input and no prompt cache", msgs, trimmed)
	if dropped > 0 {
		logging.Info(fmt.Sprintf("Mostly re-sent input and no prompt cache: %d old tool output(s) left out of what is sent (they stay in the transcript).", dropped))
	}
	return trimmed
}
