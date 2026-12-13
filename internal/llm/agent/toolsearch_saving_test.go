package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

// What deferral actually saves, measured rather than asserted.
//
// The whole feature is a trade: fewer tokens per turn, paid for with an extra
// round trip whenever the model needs something it has not loaded. If the
// saving were small the trade would be bad, so it is worth keeping a number
// here that fails loudly if it stops being true.
func TestDeferredLoadingSavesWhatItClaims(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
	config.ResetLoadout()
	for _, c := range config.LoadoutComponents {
		if !config.LoadoutEnabled(c.ID) {
			config.ToggleLoadout(c.ID)
		}
	}

	all := CoderAgentTools(nil, nil, nil, nil, nil)
	full := 0
	for _, tl := range all {
		full += toolTokens(tl)
	}

	const sid = "measure"
	tools.ForgetSession(sid)
	defer tools.ForgetSession(sid)

	visible := tools.VisibleTools(all, sid, true)
	deferredCost := 0
	for _, tl := range visible {
		deferredCost += toolTokens(tl)
	}

	index := len(tools.DeferredCatalogueBlock(all)) / 4 // ~4 chars per token
	saved := full - deferredCost - index

	t.Logf("tools: %d total, %d sent up front", len(all), len(visible))
	t.Logf("every schema:        %5d tokens", full)
	t.Logf("deferred + index:    %5d tokens (%d schemas + ~%d index)", deferredCost+index, deferredCost, index)
	t.Logf("saved per turn:      %5d tokens (%.0f%%)", saved, float64(saved)/float64(full)*100)

	if saved <= 0 {
		t.Errorf("deferral saves nothing (%d); the extra round trip buys the user no context back", saved)
	}
	// The index must not eat the saving. If it ever approaches the schemas it
	// replaces, the mechanism has stopped being worth its complexity.
	if index > deferredCost {
		t.Errorf("the catalogue index (%d) costs more than the schemas sent (%d)", index, deferredCost)
	}
}

// The name of the sub-agent tool is written as a literal in the tools package,
// because importing this package from there would be a cycle. If the constant
// ever changes, that literal silently stops deferring anything.
func TestSubAgentToolNameStaysInSyncWithTheDeferredList(t *testing.T) {
	if !tools.IsDeferrable(AgentToolName) {
		t.Errorf("AgentToolName is %q, which is not in the deferred list — "+
			"the literal in toolsearch.go has drifted from this constant", AgentToolName)
	}
}

// Plan G2.3: the regression bound. A keyword search loads at most 3 tools, one
// short line each, whatever it asks for, and /context says how many tools are
// sent and how many are deferred.
func TestToolSearchResultStaysSmall(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
	all := CoderAgentTools(nil, nil, nil, nil, nil)
	search := tools.NewToolSearchTool(func() []tools.BaseTool { return all })
	resp, err := search.Run(context.Background(), tools.ToolCall{
		Input: `{"query":"search the web fetch a page review a patch convert a document","max_results":25}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(resp.Content, "Loaded ") {
		t.Fatalf("the search loaded nothing:\n%s", resp.Content)
	}
	var loaded int
	if _, err := fmt.Sscanf(resp.Content, "Loaded %d", &loaded); err != nil || loaded > 3 {
		t.Errorf("loaded %d tools, at most 3 allowed (%v)", loaded, err)
	}
	if len(resp.Content) > 900 {
		t.Errorf("result is %d bytes, bound is 900:\n%s", len(resp.Content), resp.Content)
	}
	line := ToolsCostLine(ContextUsageReport{ToolsAvailable: 9, ToolsLoaded: 4, DeferredBuiltIn: make([]ContextUsagePart, 5)})
	if !strings.Contains(line, "4 sent, 5 deferred") {
		t.Errorf("cost line does not show sent and deferred: %q", line)
	}
}
