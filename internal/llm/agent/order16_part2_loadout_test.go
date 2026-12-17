package agent

import (
	"math"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

func setLoadoutBoolForTest(t *testing.T, id string, on bool) {
	t.Helper()
	prev := config.LoadoutEnabled(id)
	if prev != on {
		config.ToggleLoadout(id)
	}
	t.Cleanup(func() {
		if config.LoadoutEnabled(id) != prev {
			config.ToggleLoadout(id)
		}
	})
}

func isolateConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if _, err := config.Load(dir, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	return dir
}

func restoreLoadoutComponents(t *testing.T) {
	t.Helper()
	prev := append([]config.LoadoutComponent(nil), config.LoadoutComponents...)
	t.Cleanup(func() { config.LoadoutComponents = prev })
}

// TestOrder16_Part2_1_McpSwitchObeyedEverywhere verifies that turning an MCP
// server row ("mcp.<server>") OFF removes its tools from:
//  1. CoderAgentTools (the request)
//  2. SubCoderAgentTools (sub-coder)
//  3. tool_search deferred catalogue
//  4. prompt tool table
// And turning it back ON restores them without a restart.
func TestOrder16_Part2_1_McpSwitchObeyedEverywhere(t *testing.T) {
	isolateConfigDir(t)
	restoreLoadoutComponents(t)
	prevLoaded := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() { mcpLoaded = prevLoaded })

	withFakeMcpTools(t, []*mcpTool{
		fakeMcpTool("fieldkit", "size_find", strings.Repeat("Find files fast. ", 25)),
		fakeMcpTool("fieldkit", "privacy_scan", strings.Repeat("Scan privacy. ", 25)),
		fakeMcpTool("other", "ping", strings.Repeat("Ping server. ", 15)),
	})
	config.RegisterLoadoutComponents(McpLoadoutComponents())
	setLoadoutBoolForTest(t, config.ToolSearchComponentID, true)
	setLoadoutBoolForTest(t, "mcp.fieldkit", false)
	setLoadoutBoolForTest(t, "mcp.other", true)

	coder := CoderAgentTools(nil, nil, nil, nil, nil)
	for _, tl := range coder {
		if strings.HasPrefix(tl.Info().Name, "fieldkit_") {
			t.Errorf("2.1: CoderAgentTools still contains disabled MCP tool %q", tl.Info().Name)
		}
	}
	sub := SubCoderAgentTools(nil, nil, nil, nil, nil)
	for _, tl := range sub {
		if strings.HasPrefix(tl.Info().Name, "fieldkit_") {
			t.Errorf("2.1: SubCoderAgentTools still contains disabled MCP tool %q", tl.Info().Name)
		}
	}
	if cat := prompt.DeferredCatalogue(); strings.Contains(cat, "fieldkit_") {
		t.Errorf("2.1: deferred catalogue still lists disabled MCP server tools:\n%s", cat)
	}
	if tbl := prompt.ToolTable(); strings.Contains(tbl, "fieldkit_") {
		t.Errorf("2.1: tool table still lists disabled MCP server tools:\n%s", tbl)
	}

	// Turning it back ON restores the tools immediately without restart.
	if !config.LoadoutEnabled("mcp.fieldkit") {
		config.ToggleLoadout("mcp.fieldkit")
	}
	coderOn := CoderAgentTools(nil, nil, nil, nil, nil)
	foundFieldkit := false
	for _, tl := range coderOn {
		if strings.HasPrefix(tl.Info().Name, "fieldkit_") {
			foundFieldkit = true
			break
		}
	}
	if !foundFieldkit {
		t.Errorf("2.1: turning mcp.fieldkit back ON did not restore its tools")
	}
}

// TestOrder16_Part2_3_McpDeferredExcludedFromLowAndSingleSource verifies that
// deferrable MCP tools are excluded from the LOW figure in LoadoutTokenRange
// when tool_search is enabled, and that loadoutIDForTool knows MCP tools.
func TestOrder16_Part2_3_McpDeferredExcludedFromLowAndSingleSource(t *testing.T) {
	isolateConfigDir(t)
	restoreLoadoutComponents(t)
	prevLoaded := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() { mcpLoaded = prevLoaded })

	withFakeMcpTools(t, []*mcpTool{
		fakeMcpTool("bigmcp", "heavy_one", strings.Repeat("Very long schema text. ", 120)),
		fakeMcpTool("bigmcp", "heavy_two", strings.Repeat("Very long schema text. ", 120)),
	})
	tools.MarkMCPDeferrable("bigmcp_heavy_one")
	tools.MarkMCPDeferrable("bigmcp_heavy_two")
	config.RegisterLoadoutComponents(McpLoadoutComponents())
	setLoadoutBoolForTest(t, config.ToolSearchComponentID, true)
	setLoadoutBoolForTest(t, "mcp.bigmcp", true)

	_ = CoderAgentTools(nil, nil, nil, nil, nil)
	lowWithMcp, highWithMcp := config.LoadoutTokenRange()

	if config.LoadoutEnabled("mcp.bigmcp") {
		config.ToggleLoadout("mcp.bigmcp")
	}
	_ = CoderAgentTools(nil, nil, nil, nil, nil)
	lowWithoutMcp, highWithoutMcp := config.LoadoutTokenRange()

	// Because MCP tools are deferrable (withheld until searched), toggling
	// mcp.bigmcp ON must raise CEILING substantially, while LOW must NOT
	// include the full MCP tool schemas (only the tiny 1-line index entry).
	if highWithMcp-highWithoutMcp < 500 {
		t.Fatalf("expected mcp.bigmcp to add >500 tokens to ceiling, got delta=%d", highWithMcp-highWithoutMcp)
	}
	if lowWithMcp-lowWithoutMcp > 100 {
		t.Errorf("2.3: LOW figure included deferred MCP tool schemas: lowWith=%d lowWithout=%d (delta=%d)",
			lowWithMcp, lowWithoutMcp, lowWithMcp-lowWithoutMcp)
	}
	if id, ok := loadoutIDForTool("bigmcp_heavy_one"); !ok || id != "mcp.bigmcp" {
		t.Errorf("2.3: loadoutIDForTool(bigmcp_heavy_one) = (%q, %v), want (mcp.bigmcp, true)", id, ok)
	}
}

// TestOrder16_Part2_2_And_2_6_LowMatchesRealFirstRequestAndNoDoubleCount
// verifies:
//  - Prompt sections, prompt.restraint, and prompt.localtools are NOT counted twice.
//  - LOW from LoadoutTokenRange() is within 10% of the real first request's
//    system prompt + visible tool schemas.
func TestOrder16_Part2_2_And_2_6_LowMatchesRealFirstRequestAndNoDoubleCount(t *testing.T) {
	isolateConfigDir(t)
	restoreLoadoutComponents(t)
	prevLoaded := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() { mcpLoaded = prevLoaded })
	withFakeMcpTools(t, nil)

	prompt.RegisterSectionComponents()
	CalibrateLoadout(nil, &memSessions{}, &memMessages{}, nil, nil)
	fullTools := CoderAgentTools(nil, &memSessions{}, &memMessages{}, nil, nil)

	// Build the real first request (system prompt + upfront visible tools).
	sysPrompt := prompt.GetAgentPrompt(config.AgentCoder, models.ProviderLocal)
	deferring := config.LoadoutEnabled(config.ToolSearchComponentID)
	visibleToolTokens := 0
	for _, tl := range fullTools {
		if deferring && tools.IsDeferrable(tl.Info().Name) {
			continue
		}
		visibleToolTokens += toolTokens(tl)
	}
	realFirstRequestTokens := len(sysPrompt)/4 + visibleToolTokens

	low, _ := config.LoadoutTokenRange()
	diffPct := math.Abs(float64(low-realFirstRequestTokens)) / float64(realFirstRequestTokens) * 100
	if diffPct > 10.0 {
		for _, c := range config.LoadoutComponents {
			if config.LoadoutEnabled(c.ID) {
				t.Logf("  enabled row %-32s tokens=%d", c.ID, config.ComponentTokensForModel(c, config.CoderModelID()))
			}
		}
		t.Errorf("2.2/2.6: LoadoutTokenRange LOW=%d differs from real first request=%d by %.1f%% (allowed <= 10%%; base=%d, sysPrompt=%d, visibleTools=%d)",
			low, realFirstRequestTokens, diffPct, config.LoadoutBaseTokens(), len(sysPrompt)/4, visibleToolTokens)
	}
}

// TestOrder16_Part2_4_CompactProfileMatchesRowFigures verifies that under the
// compact profile, dropped prompt sections report 0 effective tokens and reduce
// LoadoutTokenRange accordingly.
func TestOrder16_Part2_4_CompactProfileMatchesRowFigures(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if _, err := config.Load(dir, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	prompt.RegisterSectionComponents()
	CalibrateLoadout(nil, nil, nil, nil, nil)

	modelID := config.CoderModelID()
	fullLow, fullHigh := config.LoadoutTokenRange()

	// Step from full -> compact.
	p, err := config.StepPromptProfile(modelID, -1)
	if err != nil || p != config.ProfileCompact {
		t.Fatalf("StepPromptProfile -> %q, err=%v (want compact)", p, err)
	}
	defer func() { _, _ = config.StepPromptProfile(modelID, +1) }()

	compactLow, compactHigh := config.LoadoutTokenRange()
	if compactLow >= fullLow || compactHigh >= fullHigh {
		t.Errorf("2.4: compact profile did not reduce LoadoutTokenRange: full=(%d,%d) compact=(%d,%d)",
			fullLow, fullHigh, compactLow, compactHigh)
	}
}

// TestOrder16_Part2_6_EveryLoadoutRowObeysSwitch is a table test over EVERY
// row in config.LoadoutComponents: switching a row OFF must remove its tool or
// prompt text from the real built request AND reduce the reported total by
// about its shown token count. Any row that nothing obeys fails this test.
func TestOrder16_Part2_6_EveryLoadoutRowObeysSwitch(t *testing.T) {
	isolateConfigDir(t)
	restoreLoadoutComponents(t)
	prevLoaded := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() { mcpLoaded = prevLoaded })

	withFakeMcpTools(t, []*mcpTool{
		fakeMcpTool("demo", "ping", strings.Repeat("Demo ping tool. ", 20)),
	})
	prompt.RegisterSectionComponents()
	config.RegisterLoadoutComponents(McpLoadoutComponents())

	sess := &memSessions{}
	msgs := &memMessages{}
	CalibrateLoadout(nil, sess, msgs, nil, nil)

	// Start with deferral OFF so every enabled tool is directly present in the
	// built tool slice and ceiling == upfront.
	setLoadoutBoolForTest(t, config.ToolSearchComponentID, false)

	modelID := config.CoderModelID()
	rows := append([]config.LoadoutComponent(nil), config.LoadoutComponents...)

	for _, c := range rows {
		c := c
		// Skip per-LSP rows and diagnostics/lsp when no LSP client is running.
		if strings.HasPrefix(c.ID, "lsp.") || c.ID == "tool.diagnostics" || c.ID == "prompt.lsp" {
			continue
		}
		// Skip OS-gated tool.windows on non-Windows platforms.
		if c.ID == config.WindowsComponentID && !tools.WindowsToolAvailable() {
			continue
		}
		t.Run(c.ID, func(t *testing.T) {
			shown := config.ComponentTokensForModel(c, modelID)
			if shown == 0 {
				return
			}
			// Ensure row starts ON.
			setLoadoutBoolForTest(t, c.ID, true)
			if c.ID == "tool.agent" || c.ID == "tool.research" || c.ID == config.DossierComponentID {
				// Step off Nuclear leash so agent/research/dossier are active.
				if config.MaxSubAgents() == config.SubAgentsNuclear {
					config.StepMaxSubAgents(+1)
					t.Cleanup(func() { config.StepMaxSubAgents(-1) })
				}
			}
			if c.ID == config.DossierComponentID {
				setLoadoutBoolForTest(t, "tool.research", true)
			}
			// Ensure prompt.section.* parent is ON when testing line-gated rows.
			if c.ID == "prompt.localtools" || c.ID == "prompt.restraint" {
				for _, s := range prompt.CoderSections() {
					setLoadoutBoolForTest(t, s.ID, true)
				}
			}

			toolsOn := CoderAgentTools(nil, sess, msgs, nil, nil)
			var researchTokOn int
			if c.ID == config.DossierComponentID {
				for _, tl := range toolsOn {
					if tl.Info().Name == ResearchToolName {
						researchTokOn = toolTokens(tl)
					}
				}
			}
			promptOn := prompt.GetAgentPrompt(config.AgentCoder, models.ProviderLocal)
			_, highOn := config.LoadoutTokenRange()

			// Turn the row OFF.
			config.ToggleLoadout(c.ID)
			defer func() {
				if !config.LoadoutEnabled(c.ID) {
					config.ToggleLoadout(c.ID)
				}
			}()

			toolsOff := CoderAgentTools(nil, sess, msgs, nil, nil)
			promptOff := prompt.GetAgentPrompt(config.AgentCoder, models.ProviderLocal)
			_, highOff := config.LoadoutTokenRange()

			switch {
			case c.ID == config.ToolSearchComponentID:
				// Toggling tool_search OFF removes the tool_search tool.
				if len(toolsOff) >= len(toolsOn) {
					t.Errorf("turning %s OFF did not remove tool_search (on=%d off=%d)", c.ID, len(toolsOn), len(toolsOff))
				}
			case c.ID == config.DossierComponentID:
				// Toggling tool.dossier OFF shrinks tool.research's schema.
				var researchTokOff int
				for _, tl := range toolsOff {
					if tl.Info().Name == ResearchToolName {
						researchTokOff = toolTokens(tl)
					}
				}
				if researchTokOff >= researchTokOn {
					t.Errorf("turning %s OFF did not shrink research schema (on=%d off=%d)", c.ID, researchTokOn, researchTokOff)
				}
			case strings.HasPrefix(c.ID, "tool.") || strings.HasPrefix(c.ID, "mcp."):
				if len(toolsOff) >= len(toolsOn) {
					t.Errorf("turning %s OFF did not remove any tool from CoderAgentTools (on=%d off=%d)", c.ID, len(toolsOn), len(toolsOff))
				}
			case strings.HasPrefix(c.ID, "prompt."):
				if len(promptOff) >= len(promptOn) {
					t.Errorf("turning %s OFF did not remove text from system prompt (on=%d off=%d bytes)", c.ID, len(promptOn), len(promptOff))
				}
			default:
				t.Errorf("unhandled loadout row kind %q — add explicit verification", c.ID)
			}

			if c.ID != config.ToolSearchComponentID {
				delta := highOn - highOff
				if delta != shown {
					t.Errorf("turning %s OFF changed total by %d, want shown tokens %d", c.ID, delta, shown)
				}
			}
		})
	}
}
