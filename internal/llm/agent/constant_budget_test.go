package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/fieldkit"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// P54 (owner order 2026-12-12): the cost of the tool list is CONSTANT. These
// tests are the hard gate: a fixture of ALL of Fieldkit's tools (1,419) behind
// 10 MCP servers must not change the first request, and a tool that sends its
// schema eagerly must fail the build.

// fixtureTool is an MCP-shaped tool with a deliberately fat schema.
type fixtureTool struct{ name string }

func (f fixtureTool) Info() tools.ToolInfo {
	props := map[string]any{}
	for i := 0; i < 6; i++ {
		props[fmt.Sprintf("param%d", i)] = map[string]any{
			"type":        "string",
			"description": strings.Repeat("a long explanation of this parameter ", 8),
		}
	}
	return tools.ToolInfo{
		Name:        f.name,
		Description: strings.Repeat("Does one reviewed job on this computer and reports the result. ", 10),
		Parameters:  props,
		Required:    []string{"param0"},
	}
}

func (f fixtureTool) Run(context.Context, tools.ToolCall) (tools.ToolResponse, error) {
	return tools.NewTextResponse("ok"), nil
}

// withFixtureServers adds n tools spread over 10 MCP servers, registered the
// way NewMcpTool registers a real one (deferred, with its server).
func withFixtureServers(all []tools.BaseTool, n int, tag string) []tools.BaseTool {
	out := append([]tools.BaseTool(nil), all...)
	for i := 0; i < n; i++ {
		srv := fmt.Sprintf("p54%s%d", tag, i%10)
		name := fmt.Sprintf("%s_tool%d", srv, i)
		tools.MarkMCPServerTool(srv, name)
		out = append(out, fixtureTool{name})
	}
	return out
}

// firstRequestTokens is the real first-turn request for "yo" over this toolset,
// built through the same filter, catalogue and table the agent uses.
func firstRequestTokens(t *testing.T, all []tools.BaseTool) (tokens int, sent []tools.BaseTool) {
	t.Helper()
	const sid = "p54-constant-budget"
	tools.ForgetSession(sid)
	t.Cleanup(func() { tools.ForgetSession(sid) })
	prompt.SetDeferredCatalogue(tools.DeferredCatalogueBlock(all))
	prompt.SetToolTable(tools.ToolTableBlock(all, true))
	sent = withAdvertisedShell((&agent{tools: all}).visibleTools(sid))
	sys := prompt.GetAgentPrompt(config.AgentCoder, "")
	msgs := []message.Message{{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "yo"}}}}
	payload, err := provider.MarshalChatGPTRequest("gpt-6-luna", sys, msgs, sent)
	if err != nil {
		t.Fatalf("MarshalChatGPTRequest: %v", err)
	}
	return (len(payload) + 3) / 4, sent
}

// eagerAllowed are the only tools allowed to send a schema on the first request.
var eagerAllowed = map[string]bool{
	tools.PowerShellToolName: true, tools.BashToolName: true,
	tools.EditToolName: true, tools.ViewToolName: true,
	tools.ToolSearchToolName: true, "fieldkit_discover": true,
}

func eagerViolations(sent []tools.BaseTool) []string {
	var bad []string
	for _, tl := range sent {
		if n := tl.Info().Name; !eagerAllowed[n] {
			bad = append(bad, n)
		}
	}
	return bad
}

func prepareConstantBudget(t *testing.T) {
	t.Helper()
	hermeticMachine(t, true)
	isolateConfigDir(t)
	realUserShape(t)
	restoreLoadoutComponents(t)
	prev := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() {
		mcpLoaded = prev
		prompt.SetDeferredCatalogue("")
		prompt.SetToolTable("")
	})
	config.ResetLoadout()
}

func TestP54_AllFieldkitAndTenServersCostNoMoreThanTheBareRequest(t *testing.T) {
	prepareConstantBudget(t)
	base := CoderAgentTools(nil, nil, nil, nil, nil)
	bareTokens, _ := firstRequestTokens(t, base)

	full := withFixtureServers(base, 1419, "a")
	tokens, sent := firstRequestTokens(t, full)
	t.Logf("first request: bare %d tokens; with 1,419 tools on 10 servers %d tokens; %d tools sent", bareTokens, tokens, len(sent))

	if bad := eagerViolations(sent); len(bad) > 0 {
		t.Fatalf("these tools send their schema eagerly: %v", bad)
	}
	if tokens > fixtureMaxTokens {
		t.Fatalf("first request %d tokens > %d", tokens, fixtureMaxTokens)
	}
	// Ten server lines are the whole price of ten servers.
	if tokens-bareTokens > 400 {
		t.Fatalf("1,419 tools on 10 servers added %d tokens; the list must cost one line per server", tokens-bareTokens)
	}
}

func TestP54_AThousandMoreToolsChangeTheRequestByAtMostFiftyTokens(t *testing.T) {
	prepareConstantBudget(t)
	base := CoderAgentTools(nil, nil, nil, nil, nil)
	before, _ := firstRequestTokens(t, withFixtureServers(base, 1419, "b"))
	after, _ := firstRequestTokens(t, withFixtureServers(base, 2419, "b"))
	t.Logf("1,419 tools: %d tokens; 2,419 tools: %d tokens", before, after)
	if d := after - before; d > 50 || d < -50 {
		t.Fatalf("1,000 more tools changed the first request by %d tokens (limit 50)", d)
	}
}

func TestP54_AnEagerSchemaFailsTheGate(t *testing.T) {
	prepareConstantBudget(t)
	base := CoderAgentTools(nil, nil, nil, nil, nil)
	// A tool nobody registered as deferred sends its whole schema.
	leaky := append(append([]tools.BaseTool(nil), base...), fixtureTool{"p54leaky_tool"})
	_, sent := firstRequestTokens(t, leaky)
	bad := eagerViolations(sent)
	if len(bad) != 1 || bad[0] != "p54leaky_tool" {
		t.Fatalf("the gate must name the eager tool, got %v", bad)
	}
}

func TestP54_OnlyThreeEverydayToolsAreEager(t *testing.T) {
	prepareConstantBudget(t)
	_, sent := firstRequestTokens(t, CoderAgentTools(nil, nil, nil, nil, nil))
	n := 0
	for _, tl := range sent {
		if tl.Info().Name != tools.ToolSearchToolName {
			n++
		}
	}
	if n > 3 {
		t.Fatalf("%d tools send a schema on every turn (limit 3 plus tool_search): %v", n, sent)
	}
}

func TestP54_TheFieldkitDiscoverStubIsUnderThirtyWords(t *testing.T) {
	if w := len(strings.Fields(fieldkitDiscoverBrief)); w > 30 {
		t.Fatalf("the discover description is %d words (limit 30)", w)
	}
}

func TestP54_TheFieldkitHarnessLineStaysUnder150Tokens(t *testing.T) {
	prepareConstantBudget(t)
	for _, c := range []struct{ server, shell bool }{{true, false}, {false, true}} {
		if n := len(fieldkit.HarnessBlock(c.server, c.shell)) / 4; n > 150 {
			t.Errorf("harness block (server=%v) is %d tokens (limit 150)", c.server, n)
		}
	}
}
