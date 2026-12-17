package provider

// GORILLA OVERRIDE (2026-12-06): a thinking budget the program enforces itself.
//
// # THE FAILURE
//
// LFM2.5 24B in LM Studio 0.4.30 ignores every way of being told not to think.
// Measured on the owner's ThinkPad, one question ("which command lists the files
// sorted by size?"), at most 900 tokens:
//
//	no field                        900 tokens, all thinking, no answer, 54 s
//	reasoning_effort "none"         the same, 53 s
//	enable_thinking false           the same, 56 s
//	reasoning_budget 60             the same, 59 s
//	the answer started for it with
//	a closed <think></think>        117 tokens, no thinking, right answer, 8 s
//
// In the session that started this work 86% of what it generated was thinking,
// with thinking switched off in the program the whole time.
//
// # WHAT THIS DOES
//
// The thinking is counted as it streams. Past the budget, and before any answer
// or tool call has begun, the request is stopped and sent again with the model's
// own thoughts so far, closed, as the start of its answer. The server has those
// tokens in its cache, so nothing is read twice. The thoughts are kept because
// they help: with an empty block the model chose a worse tool than with two
// sentences of its own.
//
// Only for a model on this machine, unless GORILLA_REASONING_BUDGET is set: then
// for every endpoint the person configured. One cut per request: a model that
// thinks again after it is left to finish. A server that refuses a started answer is
// remembered, and that model is never cut again.

import (
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
)

const (
	// thinkBudgetEnv is the budget in tokens for both cases; 0 is no limit.
	thinkBudgetEnv = "GORILLA_REASONING_BUDGET"
	// thinkBudgetOff: the person switched thinking off and the model thinks
	// anyway. Enough for a short plan.
	thinkBudgetOff = 256
	// thinkBudgetOn: the person wants it to think. At 10 tokens/s this is two
	// and a half minutes.
	thinkBudgetOn = 1500
	// charsPerToken is the usual estimate; the budget need not be exact.
	charsPerToken = 4
)

// startedAnswerRefused records models whose server does not continue an answer
// that was started for it.
var startedAnswerRefused sync.Map // model ID -> struct{}

type thinkBudget struct {
	limit    int // tokens; 0 is no limit
	modelID  string
	thoughts strings.Builder
	closed   bool // the thinking was closed once in this request
	hasActed bool // a tool call began: too late to cut
}

func newThinkBudget(id models.ModelID, modelID string, local bool) *thinkBudget {
	t := &thinkBudget{modelID: modelID}
	if _, refused := startedAnswerRefused.Load(modelID); refused || !local {
		return t
	}
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(thinkBudgetEnv))); err == nil && n >= 0 {
		t.limit = n
		return t
	}
	if !models.IsOnMachine(id) {
		return t
	}
	t.limit = thinkBudgetOff
	if config.ExtraEnabled("extras-reasoning-generate") {
		t.limit = thinkBudgetOn
	}
	return t
}

func (t *thinkBudget) add(thought string) { t.thoughts.WriteString(thought) }
func (t *thinkBudget) acted()             { t.hasActed = true }

// spent reports whether the thinking has to be closed now.
func (t *thinkBudget) spent() bool {
	return t.limit > 0 && !t.closed && !t.hasActed && t.thoughts.Len() > t.limit*charsPerToken
}

// close returns the start of the answer: what was thought, closed.
func (t *thinkBudget) close() string {
	t.closed = true
	return "<think>\n" + strings.TrimSpace(t.thoughts.String()) + "\n</think>\n"
}

// refused reports whether err says the server will not continue a started
// answer, and remembers it. True at most once per request.
func (t *thinkBudget) refused(err error) bool {
	if err == nil || t.limit == 0 {
		return false
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "400") && !strings.Contains(msg, "422") {
		return false
	}
	startedAnswerRefused.Store(t.modelID, struct{}{})
	t.limit = 0
	return true
}
