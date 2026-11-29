package models

import (
	"maps"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/cost"
)

type (
	ModelID       string
	ModelProvider string
)

type Model struct {
	ID   ModelID `json:"id"`
	Name string  `json:"name"`
	// GORILLA OVERRIDE: short human description of capability
	// (params, context window, coding strength) shown in the model
	// picker. Populated for discovered models from bundled metadata.
	Description string `json:"description,omitempty"`
	// GORILLA OVERRIDE: the full, untruncated description for the picker's
	// detail page (tab on a model). Description is one row and must fit one;
	// this is everything that was cut to make it fit. Empty means "no longer
	// text exists" and the detail page falls back to the structured fields.
	Detail string `json:"detail,omitempty"`
	// Notice is text the backend itself reported for this model (a removal
	// date, a plan restriction). Shown in the picker; never invented here.
	Notice string `json:"notice,omitempty"`
	// GORILLA OVERRIDE: curated rank (1 = best). 0 = not on the
	// verified best-models list; the picker can hide these.
	Rank                   int               `json:"rank,omitempty"`
	Provider               ModelProvider     `json:"provider"`
	APIModel               string            `json:"api_model"`
	CostPer1MIn            float64           `json:"cost_per_1m_in"`
	CostPer1MOut           float64           `json:"cost_per_1m_out"`
	CostPer1MInCached      float64           `json:"cost_per_1m_in_cached"`
	CostPer1MOutCached     float64           `json:"cost_per_1m_out_cached"`
	ContextWindow          int64             `json:"context_window"`
	DefaultMaxTokens       int64             `json:"default_max_tokens"`
	CanReason              bool              `json:"can_reason"`
	ReasoningEfforts       []ReasoningEffort `json:"reasoning_efforts,omitempty"`
	DefaultReasoningEffort string            `json:"default_reasoning_effort,omitempty"`
	SupportsAttachments    bool              `json:"supports_attachments"`
	// GORILLA OVERRIDE (2026-09-01): whether a LOCAL runtime currently holds
	// this model in memory. "loaded", "not-loaded", or empty when the
	// endpoint does not say (plain /v1/models) or the model is not local.
	//
	// LM Studio's /api/v0/models reports this, and the field was already being
	// decoded and then thrown away. Throwing it away had a real cost: the
	// picker listed every model a runtime KNOWS ABOUT with no way to tell
	// which were resident, so choosing one could silently trigger a
	// just-in-time load of eighteen gigabytes while the user watched a
	// spinner say nothing for a minute.
	LocalState string `json:"local_state,omitempty"`
	// MaxContextWindow is the ceiling a runtime reports for a model it has
	// not loaded yet. ContextWindow is what it is actually configured for,
	// and the two differ a lot: a model advertising 262,144 may be loaded at
	// 20,224. Zero when unknown.
	MaxContextWindow int64 `json:"max_context_window,omitempty"`
}

type ReasoningEffort struct {
	Effort      string `json:"effort"`
	Description string `json:"description,omitempty"`
}

// defaultEfforts is the low/medium/high bar given to a reasoning model whose
// catalogue lists no stops. Only providers whose client turns the choice into a
// real request parameter are listed: a bar that changes nothing is fake parity.
func defaultEfforts() []ReasoningEffort {
	return []ReasoningEffort{
		{Effort: "low", Description: "Faster responses, lighter reasoning"},
		{Effort: "medium", Description: "Balanced speed and reasoning quality"},
		{Effort: "high", Description: "Deeper reasoning for complex problems"},
	}
}

// EffortOptions returns the effort stops to show for this model: its own list,
// or the default triple for a reasoning model on a provider that honours it
// (Gemini API key, OpenRouter, Anthropic budget-thinking models). Free and paid
// accounts of one model therefore get the same bar.
func (m Model) EffortOptions() []ReasoningEffort {
	if len(m.ReasoningEfforts) > 0 || !m.CanReason {
		return m.ReasoningEfforts
	}
	switch m.Provider {
	case ProviderGemini, ProviderOpenRouter:
		return defaultEfforts()
	case ProviderAnthropic:
		if AnthropicBudgetThinking(m.APIModel) {
			return defaultEfforts()
		}
	case ProviderAntigravity:
		// GORILLA FIX (2026-11-23): a Gemini model the backend serves under ONE
		// id with no effort word (gemini-4-hydrogen-sonar) had no meter, because
		// the picker only builds one from per-effort ids. The client now sends
		// thinkingConfig for it, so the bar is real. Ids that carry an effort
		// suffix keep their family bar.
		if _, _, e := FamilyOf(m); e == "" && strings.Contains(strings.ToLower(m.APIModel), "gemini") {
			return defaultEfforts()
		}
	}
	return nil
}

// AnthropicBudgetThinking reports whether a Claude model takes thinking as a
// token budget (and so can honour an effort level). Newer models take
// {"type":"adaptive"} and have no budget to scale.
func AnthropicBudgetThinking(apiModel string) bool {
	for _, p := range []string{"claude-3", "claude-haiku-4-5", "claude-sonnet-4-5", "claude-opus-4-5", "claude-opus-4-1", "claude-opus-4-0", "claude-sonnet-4-0", "claude-opus-4-2025", "claude-sonnet-4-2025"} {
		if strings.HasPrefix(apiModel, p) {
			return true
		}
	}
	return false
}

func (m Model) SupportsReasoningEffort(value string) bool {
	for _, option := range m.EffortOptions() {
		if option.Effort == value {
			return true
		}
	}
	return false
}

func (m Model) ResolveReasoningEffort(saved string) string {
	if m.SupportsReasoningEffort(saved) {
		return saved
	}
	// GORILLA FIX (2026-11-29): a session with no saved choice starts at LOW.
	// A saved choice (the effort bar, /model) always wins above.
	if m.SupportsReasoningEffort("low") {
		return "low"
	}
	if m.SupportsReasoningEffort(m.DefaultReasoningEffort) {
		return m.DefaultReasoningEffort
	}
	if m.SupportsReasoningEffort("medium") {
		return "medium"
	}
	return ""
}

// GORILLA CULL (2026-08-21): Bedrock, Azure, Copilot and VertexAI were removed
// — model lists, provider clients and picker rows. Every one of them requires an
// enterprise account, a paid subscription or a billing-enabled cloud project, so
// none of them is reachable by the audience this program is built for (CLAUDE.md:
// "which option works for someone on a 2012 laptop, a metered connection, and no
// credit card?"). Between them they contributed 30 entries to a picker whose whole
// problem is that it is too long to read.
//
// The removed provider implementations remain in repository history.

const (
	// ForTests
	ProviderMock ModelProvider = "__mock"
)

// Providers in order of popularity. Lower sorts first in the picker.
var ProviderPopularity = map[ModelProvider]int{
	ProviderAnthropic:  2,
	ProviderOpenAI:     3,
	ProviderGemini:     4,
	ProviderGROQ:       5,
	ProviderCerebras:   5,
	ProviderOpenRouter: 6,
	ProviderDeepSeek:   6,
	ProviderXAI:        7,
}

var SupportedModels = map[ModelID]Model{}

func init() {
	// What is left compiled in: Gemini (a curated list behind a free, no-card
	// AI Studio key) and the generated OpenRouter catalogue. Everything else is
	// either fetched from its provider (catalogue_fetch.go) or registered by an
	// OAuth sign-in the app itself controls (Antigravity, ChatGPT, Code Assist).
	maps.Copy(SupportedModels, GeminiModels)
	maps.Copy(SupportedModels, OpenRouterGeneratedModels)
}

// Rates are the input and output prices per million tokens used for a
// FORECAST: the sourced, dated table (internal/llm/cost) where the provider
// bills per token and the table knows the model, the catalogue's numbers
// otherwise. GORILLA (2026-10-21).
func (m Model) Rates() (in, out float64) {
	if in, out, ok := cost.ListRates(string(m.Provider), m.APIModel, time.Now()); ok {
		return in, out
	}
	return m.CostPer1MIn, m.CostPer1MOut
}

// providerMaxOutput is the hard per-request output limit a provider enforces
// for a family of models, where the catalogue's own figure can be higher (the
// Antigravity backend reports 262144 for GPT-OSS; the provider answers HTTP 400
// above 131072). Keyed by a lower-case fragment of the API model id.
var providerMaxOutput = map[string]int64{
	"gpt-oss": 131072,
}

// ClampMaxOutput limits n to what the model really accepts: the model's own
// DefaultMaxTokens when set and lower, and the provider's known cap.
func ClampMaxOutput(m Model, n int64) int64 {
	if n <= 0 {
		return n
	}
	id := strings.ToLower(m.APIModel + " " + string(m.ID))
	for frag, limit := range providerMaxOutput {
		if strings.Contains(id, frag) && n > limit {
			n = limit
		}
	}
	if m.DefaultMaxTokens > 0 && n > m.DefaultMaxTokens {
		n = m.DefaultMaxTokens
	}
	return n
}
