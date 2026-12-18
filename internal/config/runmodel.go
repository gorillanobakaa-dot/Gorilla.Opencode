package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/models"
)

// RunModelEnv names the environment variable that picks the model for one run,
// the same as the --model flag (the flag wins).
const RunModelEnv = "OPENCODE_MODEL"

// FindRunModel resolves what a person typed for --model / OPENCODE_MODEL to a
// known model: its exact id, else its display name, case-insensitive. No guess
// beyond that: a near miss is refused, never swapped for another model (P143).
func FindRunModel(requested string) (models.ModelID, bool) {
	want := strings.TrimSpace(requested)
	if want == "" {
		return "", false
	}
	if _, ok := models.SupportedModels[models.ModelID(want)]; ok {
		return models.ModelID(want), true
	}
	if cur, ok := models.LegacyModelIDs[models.ModelID(want)]; ok {
		if _, ok := models.SupportedModels[cur]; ok {
			return cur, true
		}
	}
	for id, m := range models.SupportedModels {
		if strings.EqualFold(string(id), want) || strings.EqualFold(m.Name, want) {
			return id, true
		}
	}
	return "", false
}

// ApplyRunModel makes the coder agent use requested for THIS run only: nothing
// is written to config.json. An unknown or unusable model is refused with an
// error that says so; the config model is never used quietly instead.
// An empty request does nothing.
func ApplyRunModel(requested string) error {
	if strings.TrimSpace(requested) == "" {
		return nil
	}
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	id, ok := FindRunModel(requested)
	if !ok {
		return fmt.Errorf("model %q is not known, so nothing was run (the configured model was NOT used instead). "+
			"Run `gorilla-opencode models` to see the exact names", requested)
	}
	choice, err := PrepareAgentModel(AgentCoder, id, "")
	if err != nil {
		return err
	}
	prev := cfg.Agents[AgentCoder]
	prevHold, hadHold := pendingChoiceFor(AgentCoder)
	cfg.Agents[AgentCoder] = choice
	if err := validateAgent(cfg, AgentCoder, choice); err != nil {
		cfg.Agents[AgentCoder] = prev
		restorePendingChoice(AgentCoder, prevHold, hadHold)
		return fmt.Errorf("model %q cannot be used, so nothing was run: %w", requested, err)
	}
	if held, ok := pendingChoiceFor(AgentCoder); ok && held.Configured == id {
		cfg.Agents[AgentCoder] = prev
		restorePendingChoice(AgentCoder, prevHold, hadHold)
		return fmt.Errorf("model %q is unusable (%s), so nothing was run", requested, held.Reason)
	}
	clearPendingChoice(AgentCoder)
	forgetDerivedRoleAgent(AgentCoder)
	return nil
}

// RunModelRequest is the model asked for this run: the flag, else the variable.
func RunModelRequest(flag string) string {
	if v := strings.TrimSpace(flag); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv(RunModelEnv))
}
