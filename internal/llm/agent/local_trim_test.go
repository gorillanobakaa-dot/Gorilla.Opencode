package agent

import (
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

// GORILLA (P22): what the local trim saves on the first request, counted the
// way /context counts (bytes/4 for the prompt, toolTokens for each schema sent).
func TestLocalTrimShrinksTheFirstRequest(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
	config.ResetLoadout()
	const id models.ModelID = "local.p22-measure"
	models.SupportedModels[id] = models.Model{ID: id, Name: "t", Provider: models.ProviderLocal, APIModel: "t",
		ContextWindow: 32768, DefaultMaxTokens: 2048}
	models.RegisterLocalRouteForTest(id, "http://127.0.0.1:1234/v1", "")
	c := config.Get()
	prev := c.Agents[config.AgentCoder]
	a := prev
	a.Model = id
	c.Agents[config.AgentCoder] = a
	t.Cleanup(func() {
		c.Agents[config.AgentCoder] = prev
		delete(models.SupportedModels, id)
		models.ClearLocalRouteForTest(id)
		config.ResetLoadout()
	})

	measure := func() (schemas, promptTokens int) {
		all := CoderAgentTools(nil, nil, nil, nil, nil)
		ag := &agent{tools: all}
		for _, tl := range ag.visibleTools("p22-session") {
			schemas += toolTokens(tl)
		}
		return schemas, len(prompt.GetAgentPrompt(config.AgentCoder, models.ProviderLocal)) / 4
	}

	// Deferral ships on, so BEFORE switches the row off as the owner would.
	t.Setenv(config.LocalTrimDisabledEnv, "0")
	config.ToggleLoadout(config.ToolSearchComponentID)
	beforeTools, beforePrompt := measure()
	config.ToggleLoadout(config.ToolSearchComponentID)
	t.Setenv(config.LocalTrimDisabledEnv, "")
	afterTools, afterPrompt := measure()

	t.Logf("BEFORE (deferral off):         tool schemas %d + prompt %d = %d tokens on the first request",
		beforeTools, beforePrompt, beforeTools+beforePrompt)
	t.Logf("AFTER  (local trim):           tool schemas %d + prompt %d = %d tokens on the first request",
		afterTools, afterPrompt, afterTools+afterPrompt)
	for _, tl := range (&agent{tools: CoderAgentTools(nil, nil, nil, nil, nil)}).visibleTools("p22-session") {
		i := tl.Info()
		if n := len(i.Description); (i.Name == tools.BashToolName || i.Name == tools.FindToolName) && n > 2200 {
			t.Errorf("%s is sent to a local model with %d characters of description", i.Name, n)
		}
		if i.Name == tools.BashToolName && (len(i.Required) != 1 || i.Parameters["command"] == nil) {
			t.Errorf("the short description lost the parameters: %v", i.Parameters)
		}
	}
	if afterTools+afterPrompt >= beforeTools+beforePrompt {
		t.Fatalf("the trim must shrink the first request: %d -> %d", beforeTools+beforePrompt, afterTools+afterPrompt)
	}
}
