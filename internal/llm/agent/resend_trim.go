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
	// resentTrimWindowShare: trimming starts at 1/4 of the model's window.
	resentTrimWindowShare = 4
)

// modelWindow is the model's context window in tokens, 0 when unknown.
func (a *agent) modelWindow() (w int64) {
	defer func() {
		if recover() != nil {
			w = 0
		}
	}()
	if a == nil || a.prov() == nil {
		return 0
	}
	return a.prov().Model().ContextWindow
}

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
	// P148 #8: the limits scale with the model's real window. A 1M-token model
	// at 8K of context lost its brief to this; nothing is left out until the
	// conversation fills a quarter of the window, and the newest outputs that
	// fit in an eighth of it (about four characters a token) stay whole.
	keep := 0
	if w := a.modelWindow(); w > 0 {
		if int64(s.PromptTokens) < w/resentTrimWindowShare {
			return msgs
		}
		keep = int(w/8) * 4
	}
	trimmed, dropped := elideOldToolResultsKeep(msgs, turnStart, keep)
	notePrune(s.ID, "mostly re-sent input and no prompt cache", msgs, trimmed)
	if dropped > 0 {
		logging.Info(fmt.Sprintf("Mostly re-sent input and no prompt cache: %d old tool output(s) left out of what is sent (they stay in the transcript).", dropped))
	}
	return trimmed
}
