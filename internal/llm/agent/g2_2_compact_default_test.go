package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

// G2.2: the compact schema is the DEFAULT wire form for a model on this
// machine (and every other), with no environment switch. Lean text covers the
// always-sent tools; every other tool goes out as the compact (variant C)
// signature. GORILLA_SCHEMA_VARIANT=FULL and =B stay as the way back.
func TestG22_CompactSchemaIsTheDefaultForOnMachineModels(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
	config.ResetLoadout()
	const id models.ModelID = "local.g22-default"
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
	if !config.LocalTrimActive() {
		t.Fatal("test setup: the model must count as on this machine")
	}

	size := func(variant string) (n int, sent []tools.BaseTool) {
		t.Setenv("GORILLA_SCHEMA_VARIANT", variant)
		sent = (&agent{tools: CoderAgentTools(nil, nil, nil, nil, nil)}).visibleTools("g22-session")
		for _, tl := range sent {
			n += toolTokens(tl)
		}
		return n, sent
	}
	def, sent := size("")
	full, _ := size("FULL")
	brief, _ := size("B")
	t.Logf("tool schema tokens: default %d, B %d, FULL %d", def, brief, full)
	if def >= brief || def >= full {
		t.Fatalf("the default must be smaller than B (%d) and FULL (%d), got %d", brief, full, def)
	}
	lean := map[string]bool{tools.BashToolName: true, tools.EditToolName: true, tools.ViewToolName: true, tools.ToolSearchToolName: true}
	for _, tl := range sent {
		i := tl.Info()
		if len(i.Parameters) > 0 && !lean[i.Name] && !strings.Contains(i.Description, "Args:") {
			t.Errorf("%s goes out with neither a lean text nor the compact signature", i.Name)
		}
	}
}
