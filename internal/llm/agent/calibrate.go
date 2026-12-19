// GORILLA OVERRIDE: this file did not exist upstream. It measures the
// REAL per-turn token cost of every switchable component (each tool's
// serialised schema, and the base system prompt) and feeds the numbers
// into the context loadout, so the /context menu reports what the model
// actually receives — not a guess. Called once at startup.
package agent

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/history"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/lsp"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/session"
)

// toolTokens approximates the tokens a tool adds to every request: its
// name, description, and JSON-Schema parameters, at ~4 chars/token.
func toolTokens(t tools.BaseTool) int { return infoTokens(t.Info()) }

// infoTokens is the same measurement against an explicit schema, so a tool
// whose Info() varies with configuration can be measured in a known state.
func infoTokens(i tools.ToolInfo) int {
	b, _ := json.Marshal(map[string]any{
		"name":        i.Name,
		"description": i.Description,
		"parameters": map[string]any{
			"type":       "object",
			"properties": i.Parameters,
			"required":   i.Required,
		},
	})
	return len(b) / 4
}

// CalibrateLoadout measures real token costs and records them in the
// config loadout. Deps are the same ones used to build the tools.
func CalibrateLoadout(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) {
	// Defensive: measuring the prompt reads config; never let a startup
	// ordering change turn calibration into a crash — fall back to the
	// built-in estimates instead.
	defer func() { _ = recover() }()

	set := func(id string, t tools.BaseTool) { config.SetLoadoutTokens(id, toolTokens(t)) }
	set("tool.bash", tools.NewBashTool(permissions))
	set("tool.edit", tools.NewEditTool(lspClients, permissions, history))
	set("tool.fetch", tools.NewFetchTool(permissions))
	set("tool.websearch", tools.NewWebSearchTool(permissions))
	set("tool.find", tools.NewFindTool())
	set("tool.view", tools.NewViewTool(lspClients))
	set("tool.patch", tools.NewPatchTool(lspClients, permissions, history))
	set("tool.write", tools.NewWriteTool(lspClients, permissions, history))
	set(config.FilesComponentID, tools.NewFilesTool(permissions))
	if tools.WindowsToolAvailable() {
		set(config.WindowsComponentID, tools.NewWindowsTool())
	} else {
		config.SetLoadoutTokens(config.WindowsComponentID, 0) // not registered here
	}
	set("tool.agent", NewAgentTool(sessions, messages, lspClients, permissions, history))
	// GORILLA FIX (2026-08-17): measure the research tool WITHOUT the dossier
	// addition, and the dossier row as that addition alone. Measuring Info()
	// here counted the dossier's tokens in BOTH rows whenever it was armed.
	if rt, ok := NewResearchTool(sessions, messages, lspClients, permissions).(*researchTool); ok {
		config.SetLoadoutTokens("tool.research", infoTokens(rt.infoBase()))
	}
	// The dossier row's cost is the MARGINAL schema the research tool gains
	// when it is armed — measured from the actual strings, not guessed.
	config.SetLoadoutTokens(config.DossierComponentID, DossierSchemaTokens())
	set("tool.sparse", tools.NewSparseTool(permissions))
	set("tool.review", tools.NewReviewTool(permissions))
	set("tool.patch_port", tools.NewPatchPortTool(permissions))
	set("tool.bio_lookup", tools.NewBioDataTool(permissions))
	// GORILLA (2026-10-10): one row, two tools; the row costs both schemas.
	config.SetLoadoutTokens(config.PeersComponentID,
		toolTokens(tools.NewPeersTool())+toolTokens(tools.NewSendMessageTool(permissions)))
	// The schema does not depend on the session store, so nil measures it.
	set(config.UsageComponentID, tools.NewUsageTool(nil))
	set(config.BinaryInspectComponentID, tools.NewBinaryInspectTool())
	set(config.ArchiveComponentID, tools.NewArchiveTool(permissions))
	set(config.ConvertComponentID, tools.NewConvertTool(permissions))
	set(config.RepomapComponentID, tools.NewRepomapTool())
	set(config.ArsenalComponentID, tools.NewArsenalTool())
	config.SetLoadoutTokens("prompt.global_rules", prompt.GlobalRulesTokens())
	// The search tool's own schema is fixed, so an empty catalogue measures it
	// correctly -- the catalogue affects what it FINDS, never what it costs to
	// declare.
	set(config.ToolSearchComponentID, tools.NewToolSearchTool(func() []tools.BaseTool { return nil }))

	// Register which rows are withheld-but-enabled, here as well as in
	// CoderAgentTools.
	//
	// /context asks config for the per-turn cost, and config can only subtract
	// the deferred schemas if something has told it which they are. That used to
	// happen ONLY when the agent built its toolset, so the number was right by
	// luck of ordering: render /context before that and it reported a figure
	// HIGHER than deferral off, with no range and no explanation. Measured at
	// 12,460 against a true 9,331.
	//
	// Calibration runs at startup and already walks every tool, so doing it here
	// too removes the ordering dependency entirely.
	if len(lspClients) == 0 {
		registerDeferredComponents("tool.diagnostics")
	} else {
		registerDeferredComponents()
	}
	// GORILLA OVERRIDE: measure diagnostics unconditionally. This was guarded on
	// having LSP clients, but the tool's SCHEMA is static — the clients only affect
	// what it returns at call time, not what it costs to declare. With every
	// language server switched off (a supported and common setup) the guard left
	// /context showing the hand-written estimate for this one row while every other
	// row showed a measured value, which is the worst of both.
	set("tool.diagnostics", tools.NewDiagnosticsTool(lspClients))

	// Base system prompt (always on) and the switchable env/lsp blocks.
	// Order 16 Part 2.2: count each part ONCE. BaseCoderPrompt is assembled
	// from the switchable prompt.section.* rows (plus prompt.localtools and
	// prompt.restraint), so the unswitchable base is only what no switch can
	// remove (prompt.UnswitchableBaseTokens).
	prompt.RefreshSectionTokenOverrides()
	config.SetBasePromptTokens(prompt.UnswitchableBaseTokens())
	config.SetLoadoutTokens("prompt.env", len(prompt.EnvironmentInfoBlock())/4)
	// GORILLA FIX (2026-08-19): line-gated rows need measuring too. Rows gated
	// per SECTION are measured by section; prompt.localtools is gated per LINE
	// and had nothing measuring it, so it would have shipped displaying a
	// hand-typed guess on the one screen built not to do that. The sentinel in
	// calibrate_test.go caught it on the first run.
	config.SetLoadoutTokens("prompt.localtools", prompt.GatedLineTokens("prompt.localtools"))
	config.SetLoadoutTokens("prompt.restraint", prompt.GatedLineTokens("prompt.restraint"))
	config.SetLoadoutTokens("prompt.lsp", len(prompt.LSPInfoBlock())/4)
	config.SetFirstRequestMeter(newFirstRequestMeter(permissions, sessions, messages, history, lspClients))
}

// newFirstRequestMeter counts the real first request: the system prompt and the
// tool list exactly as the agent puts them on the wire for a one-word message.
// The answer is kept until a switch, the prompt's inputs or the MCP load change.
func newFirstRequestMeter(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) func() int {
	var mu sync.Mutex
	var lastKey string
	var last int
	return func() int {
		defer func() { _ = recover() }()
		var key strings.Builder
		for _, c := range config.LoadoutComponents {
			if config.LoadoutEnabled(c.ID) {
				key.WriteString(c.ID)
				key.WriteByte(',')
			}
		}
		fmt.Fprintf(&key, "|%v|%d|%s", mcpLoaded, prompt.GlobalRulesTokens(), config.CoderModelID())
		mu.Lock()
		defer mu.Unlock()
		if k := key.String(); k == lastKey && last > 0 {
			return last
		} else {
			lastKey = k
		}
		last = measureFirstRequestTokens(CoderAgentTools(permissions, sessions, messages, history, lspClients))
		return last
	}
}

// measureFirstRequestTokens is the size of the first request over this tool list.
func measureFirstRequestTokens(all []tools.BaseTool) int {
	const sid = "loadout-first-request-meter"
	defer tools.ForgetSession(sid)
	wire := withAdvertisedShell((&agent{tools: all}).visibleTools(sid))
	sys := prompt.GetAgentPrompt(config.AgentCoder, "")
	msgs := []message.Message{{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "yo"}}}}
	payload, err := provider.MarshalChatGPTRequest("gpt-6-luna", sys, msgs, wire)
	if err != nil {
		return 0
	}
	return (len(payload) + 3) / 4
}
