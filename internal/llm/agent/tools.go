package agent

import (
	"context"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/history"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/lsp"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/session"
)

// GORILLA OVERRIDE: every tool is switchable via the context loadout
// (see internal/config/loadout.go and the /context menu). Each tool's
// description rides every turn, so turning a tool off is a real token
// saving — at the cost of that capability.
func loadoutOn(id string) bool { return config.LoadoutEnabled(id) }

func CoderAgentTools(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) []tools.BaseTool {
	full := coderToolSet(permissions, sessions, messages, history, lspClients, true)

	// tool_search is appended LAST and is never itself deferred: it is the only
	// way back to everything that is. It closes over `full`, so its catalogue is
	// the real toolset rather than a second list that could drift out of step
	// with this one.
	//
	// Deliberately NOT wrapped in add(): a loadout that could switch this off
	// while deferral stayed on would hide tools with no way to find them. The
	// deferral mechanism is gated instead, one row, in config.
	if config.LoadoutEnabled(config.ToolSearchComponentID) {
		snapshot := full
		full = append(full, tools.NewToolSearchTool(func() []tools.BaseTool { return snapshot }))
		// Tell the system prompt what it may advertise. Computed from the real
		// toolset, so a tool added above appears in the index without anyone
		// maintaining a second list — the kind of second list that goes stale
		// and leaves a tool undiscoverable.
		block := tools.DeferredCatalogueBlock(snapshot)
		prompt.SetDeferredCatalogue(block)

		// Tell /context which rows are enabled-but-withheld, so the per-turn
		// figure is what actually goes on the wire. Without this the screen
		// that exists to price a turn quotes the cost of schemas nobody sends.
		//
		// Mapped from tool NAME to loadout ID here, because this is the only
		// place that knows both.
		deferredIDs := map[string]bool{}
		for _, t := range snapshot {
			if !tools.IsDeferrable(t.Info().Name) {
				continue
			}
			if id, ok := loadoutIDForTool(t.Info().Name); ok {
				deferredIDs[id] = true
			}
		}
		// A row shared with a tool that IS sent (bash with bash_output) is sent.
		for _, t := range snapshot {
			if tools.IsDeferrable(t.Info().Name) {
				continue
			}
			if id, ok := loadoutIDForTool(t.Info().Name); ok {
				delete(deferredIDs, id)
			}
		}
		// A row whose tool was not built at all (diagnostics without a language
		// server) is not sent either, so the up-front figure must not charge it.
		built := map[string]bool{}
		for _, t := range snapshot {
			built[t.Info().Name] = true
		}
		for name, id := range builtinToolLoadoutIDs {
			if !built[name] {
				deferredIDs[id] = true
			}
		}
		config.SetDeferredComponents(deferredIDs, len(block)/4)
	} else {
		// Cleared, not left behind: advertising tools that are all loaded
		// anyway would tell the model to search for things it already has.
		prompt.SetDeferredCatalogue("")
		config.SetDeferredComponents(nil, 0)
	}
	// GORILLA (2026-10-27, job 06): "Your tools", one line each, from this very
	// set, so the table cannot drift from what the model is sent.
	prompt.SetToolTable(tools.ToolTableBlock(full, config.LoadoutEnabled(config.ToolSearchComponentID)))
	return full
}

// SubCoderAgentTools is what a role=coder helper of the agent tool gets: the
// coder's own tool set, under the same loadout, WITHOUT the two tools that
// spawn helpers (agent, research). A helper that can spawn helpers turns the
// helper-leash, which is counted per parent turn, into a per-level count with
// no ceiling; depth stays at one.
//
// GORILLA OVERRIDE (2026-10-09). Built by the same coderToolSet as the coder,
// so a tool added there reaches the sub-coder without a second list to keep in
// step. Unlike CoderAgentTools it has NO side effects on the prompt catalogue
// or the /context figures: those describe the main conversation, and a helper
// starting must not rewrite them. Its tool_search, when deferral is on, closes
// over its own snapshot, so it can only find what this helper actually has.
func SubCoderAgentTools(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) []tools.BaseTool {
	full := coderToolSet(permissions, sessions, messages, history, lspClients, false)
	if config.LoadoutEnabled(config.ToolSearchComponentID) {
		snapshot := full
		full = append(full, tools.NewToolSearchTool(func() []tools.BaseTool { return snapshot }))
	}
	return full
}

// coderToolSet builds the coder's tools before tool_search is added. spawners
// says whether the helper-spawning tools (agent, research) are included.
func coderToolSet(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
	spawners bool,
) []tools.BaseTool {
	ctx := context.Background()
	// GORILLA FIX (2026-08-19, updated Order 16 Part 2.1): register every MCP
	// server in the loadout FIRST, then obey each server's mcp.<server> switch
	// so turning a server OFF removes its tools from the coder, sub-coder,
	// tool_search catalogue and tool table, and turning it ON brings them back
	// without a restart.
	allMcp := GetMcpTools(ctx, permissions)
	config.RegisterLoadoutComponents(McpLoadoutComponents())
	otherTools := make([]tools.BaseTool, 0, len(allMcp)+1)
	for _, t := range allMcp {
		if id, ok := mcpLoadoutIDForTool(t); ok && !loadoutOn(id) {
			continue
		}
		otherTools = append(otherTools, t)
	}
	if len(lspClients) > 0 && loadoutOn("tool.diagnostics") {
		otherTools = append(otherTools, tools.NewDiagnosticsTool(lspClients))
	}
	var coderTools []tools.BaseTool
	add := func(id string, t tools.BaseTool) {
		if loadoutOn(id) {
			coderTools = append(coderTools, t)
		}
	}
	add("tool.bash", tools.NewBashTool(permissions))
	// P148: read and stop the commands bash started with background:true.
	add("tool.bash", tools.NewBashOutputTool())
	add("tool.bash", tools.NewBashStopTool())
	add("tool.edit", tools.NewEditTool(lspClients, permissions, history))
	add("tool.fetch", tools.NewFetchTool(permissions))
	// GORILLA OVERRIDE: without a search tool the agent hand-builds query
	// URLs for publisher sites, gets 403s, and has been observed fabricating
	// citations rather than reporting the failure.
	add("tool.websearch", tools.NewWebSearchTool(permissions))
	// GORILLA OVERRIDE: one find tool replaces glob + grep + ls. Those three
	// carried ~1,485 tokens of description on EVERY turn, and grep could only
	// return PATHS — so answering any question cost a second turn and a
	// whole-file view (measured on this repo: a 16-token grep answer with an
	// 1,829-token view behind it). find returns matching lines with context,
	// so that second turn usually does not happen, and one tool instead of
	// three removes the tool-choice mistake that smaller models kept making on
	// large trees. The three tools still exist and still compile; restoring
	// them is three lines here. See internal/llm/tools/find.go.
	add("tool.find", tools.NewFindTool())
	add("tool.view", tools.NewViewTool(lspClients))
	add("tool.patch", tools.NewPatchTool(lspClients, permissions, history))
	add("tool.write", tools.NewWriteTool(lspClients, permissions, history))
	// GORILLA (2026-10-27, job 05): copy/mirror/move (robocopy on Windows),
	// attributes, bulk rename, details, delete to the Recycle Bin. Never
	// deferred: the owner's complaint was a model that did not know it could.
	add(config.FilesComponentID, tools.NewFilesTool(permissions))
	// GORILLA (2026-10-27, job 09): registry, services, event log, scheduled
	// tasks and CIM, read-only and always allowed. Windows only.
	if tools.WindowsToolAvailable() {
		add(config.WindowsComponentID, tools.NewWindowsTool())
	}
	// GORILLA OVERRIDE: on the Nuclear Option (helper-leash = 0) omit the
	// agent tool entirely, so its schema tokens vanish too — not just its
	// spawns (which subagent_guard.go would refuse anyway).
	if spawners && config.MaxSubAgents() != config.SubAgentsNuclear {
		add("tool.agent", NewAgentTool(sessions, messages, lspClients, permissions, history))
		// GORILLA OVERRIDE: multi-role research. Gated on the same Nuclear
		// Option as the agent tool — it spawns helpers, so with helpers off its
		// schema tokens should go too.
		add("tool.research", NewResearchTool(sessions, messages, lspClients, permissions))
	}
	// GORILLA OVERRIDE: kernel semantic checker, default off in the loadout.
	add("tool.sparse", tools.NewSparseTool(permissions))
	// GORILLA OVERRIDE (2026-08-18): the code-review toolkit, ~30 analysers
	// embedded in the binary. Loadout-gated because its description is not
	// free and most turns are not reviews — but ON by default, because a
	// review capability nobody knows about is not a capability.
	add("tool.review", tools.NewReviewTool(permissions))
	// Ported patches are the other half of the embedded toolkit. Same
	// loadout gating and the same reason: most turns are not ports, but a
	// capability nobody can reach is not a capability.
	add("tool.patch_port", tools.NewPatchPortTool(permissions))
	add("tool.bio_lookup", tools.NewBioDataTool(permissions))
	// GORILLA (2026-10-10): session messaging, main conversation only. A helper
	// speaks to its parent, not to other programs; the person sees one sender
	// per session, which is what the receiving side names.
	if spawners {
		add(config.PeersComponentID, tools.NewPeersTool())
		add(config.PeersComponentID, tools.NewSendMessageTool(permissions))
		// GORILLA (2026-10-21): the main conversation's cost and allowance, in
		// one call. Main conversation only: it reports THIS session's ledger.
		add(config.UsageComponentID, tools.NewUsageTool(sessions))
	}
	// GORILLA (2026-10-21): binary and forensics toolkit, phase 1 (pure Go).
	add(config.BinaryInspectComponentID, tools.NewBinaryInspectTool())
	add(config.ArchiveComponentID, tools.NewArchiveTool(permissions))
	add(config.ConvertComponentID, tools.NewConvertTool(permissions))
	add(config.RepomapComponentID, tools.NewRepomapTool())
	// G6.1: the model sees what /arsenal shows the person.
	add(config.ArsenalComponentID, tools.NewArsenalTool())

	return append(coderTools, otherTools...)
}

// builtinToolLoadoutIDs is the single source of truth mapping a built-in
// tool's wire name to its /context loadout row ID (Order 16 Part 2.3).
// Both loadoutIDForTool and deferredToolNames derive from this table + MCP tools.
var builtinToolLoadoutIDs = map[string]string{
	tools.BashToolName:          "tool.bash",
	tools.BashOutputToolName:    "tool.bash",
	tools.BashStopToolName:      "tool.bash",
	tools.EditToolName:          "tool.edit",
	tools.ViewToolName:          "tool.view",
	tools.WriteToolName:         "tool.write",
	tools.PatchToolName:         "tool.patch",
	tools.FindToolName:          "tool.find",
	tools.FilesToolName:         config.FilesComponentID,
	tools.DiagnosticsToolName:   "tool.diagnostics",
	ResearchToolName:            "tool.research",
	tools.ReviewToolName:        "tool.review",
	tools.PatchPortToolName:     "tool.patch_port",
	tools.BioDataToolName:       "tool.bio_lookup",
	tools.SparseToolName:        "tool.sparse",
	tools.WebSearchToolName:     "tool.websearch",
	tools.FetchToolName:         "tool.fetch",
	AgentToolName:               "tool.agent",
	tools.BinaryInspectToolName: config.BinaryInspectComponentID,
	tools.ArchiveToolName:       config.ArchiveComponentID,
	tools.ConvertToolName:       config.ConvertComponentID,
	tools.RepomapToolName:       config.RepomapComponentID,
	tools.PeersToolName:         config.PeersComponentID,
	tools.SendMessageToolName:   config.PeersComponentID,
	tools.WindowsToolName:       config.WindowsComponentID,
	tools.UsageToolName:         config.UsageComponentID,
	tools.ArsenalToolName:       config.ArsenalComponentID,
	tools.ToolSearchToolName:    config.ToolSearchComponentID,
}

func mcpLoadoutIDForTool(t tools.BaseTool) (string, bool) {
	if mt, ok := t.(*mcpTool); ok && mt.mcpName != "" {
		return "mcp." + mt.mcpName, true
	}
	return "", false
}

// loadoutIDForTool maps a tool's wire name (built-in or MCP) to its /context row.
func loadoutIDForTool(name string) (string, bool) {
	if id, ok := builtinToolLoadoutIDs[name]; ok {
		return id, true
	}
	for _, t := range mcpTools {
		if t.Info().Name == name {
			return mcpLoadoutIDForTool(t)
		}
	}
	return "", false
}

// ResearchAgentTools is what a research helper gets. It is TaskAgentTools plus
// the web, and that difference is the point: a helper told to find prior art or
// read a specification cannot do it with glob and grep. Still strictly
// read-only — no bash, edit, write or patch — so a helper can investigate
// anything and change nothing.
//
// GORILLA OVERRIDE: fetch and websearch are NOT loadout-gated here, unlike in
// CoderAgentTools. Their descriptions ride only the helper's own turns, never
// the main conversation, so they cost nothing when research is not running; and
// a research helper without them is a research helper that fabricates. That has
// been observed — see the websearch note in CoderAgentTools.
func ResearchAgentTools(lspClients map[string]*lsp.Client, permissions permission.Service) []tools.BaseTool {
	researchTools := []tools.BaseTool{
		tools.NewFetchTool(permissions),
		tools.NewWebSearchTool(permissions),
		tools.NewFindTool(),
		tools.NewViewTool(lspClients),
	}
	if len(lspClients) > 0 {
		researchTools = append(researchTools, tools.NewDiagnosticsTool(lspClients))
	}
	return researchTools
}

func TaskAgentTools(lspClients map[string]*lsp.Client, permissions permission.Service) []tools.BaseTool {
	var taskTools []tools.BaseTool
	add := func(id string, t tools.BaseTool) {
		if loadoutOn(id) {
			taskTools = append(taskTools, t)
		}
	}
	add("tool.find", tools.NewFindTool())
	add("tool.view", tools.NewViewTool(lspClients))
	return taskTools
}

// PlanAgentTools is what a role=plan helper gets: the explore helper's
// read-only tools plus diagnostics when a language server is running, because
// a plan that names a line the compiler already rejects is a plan built on
// sand. Still strictly read-only — no bash, edit, write or patch.
//
// GORILLA OVERRIDE (2026-10-09). Diagnostics is not loadout-gated here, for
// the reason given on ResearchAgentTools: its description rides only the
// helper's own turns, never the main conversation.
func PlanAgentTools(lspClients map[string]*lsp.Client, permissions permission.Service) []tools.BaseTool {
	planTools := TaskAgentTools(lspClients, permissions)
	if len(lspClients) > 0 {
		planTools = append(planTools, tools.NewDiagnosticsTool(lspClients))
	}
	return planTools
}

// registerDeferredComponents tells config which loadout rows are enabled but
// withheld, so /context can price a turn by what is actually sent.
//
// Called from both CoderAgentTools and CalibrateLoadout. Either alone would
// leave the figure depending on which ran first.
func registerDeferredComponents(notSent ...string) {
	if !config.LoadoutEnabled(config.ToolSearchComponentID) {
		config.SetDeferredComponents(nil, 0)
		return
	}
	ids := map[string]bool{}
	for name := range deferredToolNames() {
		if id, ok := loadoutIDForTool(name); ok {
			ids[id] = true
		}
	}
	// A row shared with a tool that IS sent (bash with bash_output) is sent.
	for name, id := range builtinToolLoadoutIDs {
		if !tools.IsDeferrable(name) {
			delete(ids, id)
		}
	}
	// Rows whose tool is not built at all (diagnostics without a language
	// server) are not sent either: the up-front figure must not charge for them.
	for _, id := range notSent {
		ids[id] = true
	}
	config.SetDeferredComponents(ids, len(prompt.DeferredCatalogue())/4)
}

// deferredToolNames is the set of tool names withheld by default, derived from
// the same single source (builtinToolLoadoutIDs + mcpTools) as loadoutIDForTool.
func deferredToolNames() map[string]bool {
	out := map[string]bool{}
	for name := range builtinToolLoadoutIDs {
		if tools.IsDeferrable(name) {
			out[name] = true
		}
	}
	for _, t := range mcpTools {
		name := t.Info().Name
		if tools.IsDeferrable(name) {
			out[name] = true
		}
	}
	return out
}
