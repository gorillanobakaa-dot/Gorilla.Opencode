package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/hostprobe"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// firstRequestMaxTokens is the single ceiling for the real first-turn wire
// request (system prompt + always-sent tool schemas + "yo", default switches).
// Owner order 2026-12-12 (P54): 800 tokens. Budget: system prompt and
// environment 350, the four always-sent schemas 400, the rest 100.
const firstRequestMaxTokens = 800

// fixtureMaxTokens is the ceiling with ALL of Fieldkit's 1,419 tools behind 10
// MCP servers: the same request plus the ten server names, at most 400 more.
const fixtureMaxTokens = firstRequestMaxTokens + 400

// realGlobalRulesPath is where the owner's global rules file really is.
const realGlobalRulesPath = `C:\Users\gorilla1\.gorilla-opencode\AGENTS.md`

// firstRequestPromptProfile, when set by a test, puts the measured request on
// that prompt profile (full, compact or minimal) instead of the default.
var firstRequestPromptProfile string

type toolWireSize struct {
	Name   string
	Bytes  int
	Tokens int
}

type firstRequestBreakdown struct {
	TotalBytes   int
	TotalTokens  int
	PromptBytes  int
	PromptTokens int
	ToolsBytes   int
	ToolsTokens  int
	PerTool      []toolWireSize
}

// hermeticMachine fixes the one thing the budget depends on that CI and a real
// Fieldkit install disagree about: whether the `fieldkit` command is on PATH.
// With it, the prompt carries the harness block and the shell tool carries the
// recycle line (the worst case a real install brings). Without it, neither.
// The result no longer depends on the machine the test runs on.
func hermeticMachine(t *testing.T, withFieldkit bool) {
	t.Helper()
	// One fixed machine in the environment block, whatever runner this is.
	t.Cleanup(hostprobe.SetForTest(hostprobe.Facts{
		OS: "windows", OSName: "Windows 11 Pro 24H2", Arch: "amd64", CPUs: 16,
		Shell: "Windows PowerShell 5.1.26100.9818 (powershell.exe)", Git: true, MSVC: "Build Tools 2022", Terminal: true,
	}))
	names := []string{"fieldkit"}
	if runtime.GOOS == "windows" {
		names = []string{"fieldkit.exe", "fieldkit.cmd", "fieldkit.bat", "fieldkit.com"}
	}
	var keep []string
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		found := false
		for _, n := range names {
			if _, err := os.Stat(filepath.Join(d, n)); err == nil {
				found = true
			}
		}
		if !found {
			keep = append(keep, d)
		}
	}
	if withFieldkit {
		dir := t.TempDir()
		stub := filepath.Join(dir, names[0])
		if err := os.WriteFile(stub, []byte("stub"), 0o755); err != nil {
			t.Fatal(err)
		}
		keep = append([]string{dir}, keep...)
	}
	t.Setenv("PATH", strings.Join(keep, string(os.PathListSeparator)))
}

// realUserShape makes the isolated machine look like the owner's: a big global
// rules file in the config folder (the real one was ~2,060 tokens) and the
// Fieldkit MCP server configured. The owner's real first request was ~3,100
// tokens while a gate on a bare fixture said 725 (report 2026-12-12).
func realUserShape(t *testing.T) {
	t.Helper()
	p := prompt.GlobalRulesPath()
	if p == "" {
		t.Fatal("no global rules path")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	rules := strings.Repeat("Rule: never weaken a guard; run fieldkit for every build and push. ", 130) // ~8.7 KB, 2,100+ tokens
	if err := os.WriteFile(p, []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg := config.Get(); cfg != nil {
		old := cfg.MCPServers
		t.Cleanup(func() { cfg.MCPServers = old })
		cfg.MCPServers = map[string]config.MCPServer{"fieldkit": {}}
	}
	prompt.InvalidateContextCache()
	t.Cleanup(prompt.InvalidateContextCache)
}

func measureFirstRequest(t *testing.T, extraTools ...tools.BaseTool) firstRequestBreakdown {
	t.Helper()
	isolateConfigDir(t)
	realUserShape(t)
	restoreLoadoutComponents(t)
	if firstRequestPromptProfile != "" {
		for i := 0; i < 3 && config.PromptProfile("") != firstRequestPromptProfile; i++ {
			dir := -1
			if firstRequestPromptProfile == config.ProfileFull {
				dir = +1
			}
			if _, err := config.StepPromptProfile("", dir); err != nil {
				t.Fatal(err)
			}
		}
		if got := config.PromptProfile(""); got != firstRequestPromptProfile {
			t.Fatalf("prompt profile is %q, want %q", got, firstRequestPromptProfile)
		}
	}
	prevLoaded := mcpLoaded
	mcpLoaded = true
	t.Cleanup(func() { mcpLoaded = prevLoaded })

	config.ResetLoadout()
	all := CoderAgentTools(nil, nil, nil, nil, nil)
	const sid = "order17-first-request-limit"
	tools.ForgetSession(sid)
	t.Cleanup(func() { tools.ForgetSession(sid) })

	// The program's own wire filter: stubs for everything but the three
	// always-sent tools, minimal schemas (P54).
	visible := (&agent{tools: all}).visibleTools(sid)
	wireTools := withAdvertisedShell(visible)
	wireTools = append(wireTools, extraTools...)
	sysPrompt := prompt.GetAgentPrompt(config.AgentCoder, "")
	// The test's config folder is a long temp path; the owner's is
	// C:\Users\gorilla1\.gorilla-opencode. Count the pointer at the real length,
	// like hermeticMachine fixes the host facts.
	sysPrompt = strings.ReplaceAll(sysPrompt, prompt.GlobalRulesPath(), realGlobalRulesPath)
	msgs := []message.Message{
		{
			Role:  message.User,
			Parts: []message.ContentPart{message.TextContent{Text: "yo"}},
		},
	}

	payload, err := provider.MarshalChatGPTRequest("gpt-6-luna", sysPrompt, msgs, wireTools)
	if err != nil {
		t.Fatalf("MarshalChatGPTRequest: %v", err)
	}

	perTool := make([]toolWireSize, 0, len(wireTools))
	toolsBytes := 0
	for _, tl := range wireTools {
		single, err := provider.MarshalChatGPTRequest("gpt-6-luna", "", nil, []tools.BaseTool{tl})
		if err != nil {
			t.Fatalf("MarshalChatGPTRequest(%s): %v", tl.Info().Name, err)
		}
		// Measure just the tool object bytes via JSON round-trip.
		var envelope struct {
			Tools []json.RawMessage `json:"tools"`
		}
		if err := json.Unmarshal(single, &envelope); err != nil || len(envelope.Tools) != 1 {
			t.Fatalf("extract tool bytes for %s: err=%v len=%d", tl.Info().Name, err, len(envelope.Tools))
		}
		b := len(envelope.Tools[0])
		toolsBytes += b
		perTool = append(perTool, toolWireSize{
			Name:   tl.Info().Name,
			Bytes:  b,
			Tokens: (b + 3) / 4,
		})
	}
	sort.Slice(perTool, func(i, j int) bool {
		if perTool[i].Bytes != perTool[j].Bytes {
			return perTool[i].Bytes > perTool[j].Bytes
		}
		return perTool[i].Name < perTool[j].Name
	})

	return firstRequestBreakdown{
		TotalBytes:   len(payload),
		TotalTokens:  (len(payload) + 3) / 4,
		PromptBytes:  len(sysPrompt),
		PromptTokens: (len(sysPrompt) + 3) / 4,
		ToolsBytes:   toolsBytes,
		ToolsTokens:  (toolsBytes + 3) / 4,
		PerTool:      perTool,
	}
}

func checkFirstRequestLimit(b firstRequestBreakdown, limit int) error {
	if b.TotalTokens <= limit {
		return nil
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "first request exceeds limit: %d tokens > %d max (%d bytes total; system_prompt=%d tokens/%d bytes, tools=%d tokens/%d bytes)\n",
		b.TotalTokens, limit, b.TotalBytes, b.PromptTokens, b.PromptBytes, b.ToolsTokens, b.ToolsBytes)
	sb.WriteString("Per-tool wire schema size:\n")
	for _, tl := range b.PerTool {
		fmt.Fprintf(&sb, "  %-20s %5d tokens (%6d bytes)\n", tl.Name, tl.Tokens, tl.Bytes)
	}
	return fmt.Errorf("%s", sb.String())
}

// TestOrder17_Part2_FirstRequestWithinLimit builds the real first-turn request
// with default switches using the program's own request builder and fails if it
// exceeds firstRequestMaxTokens, listing each tool's size in the failure text.
func TestOrder17_Part2_FirstRequestWithinLimit(t *testing.T) {
	for _, full := range []bool{false, true} {
		name := "ci-baseline"
		if full {
			name = "full-machine-fieldkit-installed"
		}
		t.Run(name, func(t *testing.T) {
			hermeticMachine(t, full)
			assertWithinLimit(t)
		})
	}
}

func assertWithinLimit(t *testing.T) {
	t.Helper()
	b := measureFirstRequest(t)
	t.Logf("first request: %d tokens (%d bytes) | prompt=%d tokens | tools=%d tokens (%d tools)",
		b.TotalTokens, b.TotalBytes, b.PromptTokens, b.ToolsTokens, len(b.PerTool))
	for _, tl := range b.PerTool {
		t.Logf("  %-20s %5d tokens (%6d bytes)", tl.Name, tl.Tokens, tl.Bytes)
	}
	if err := checkFirstRequestLimit(b, firstRequestMaxTokens); err != nil {
		t.Fatal(err)
	}
}

// TestOrder17_Part2_FirstRequestLimitCanFail proves that the growth guard fails
// and reports per-tool sizes when the request exceeds the limit.
func TestOrder17_Part2_FirstRequestLimitCanFail(t *testing.T) {
	hermeticMachine(t, true)
	b := measureFirstRequest(t)
	err := checkFirstRequestLimit(b, b.TotalTokens-1)
	if err == nil {
		t.Fatalf("expected checkFirstRequestLimit to fail when limit (%d) < total (%d)", b.TotalTokens-1, b.TotalTokens)
	}
	msg := err.Error()
	for _, want := range []string{"first request exceeds limit", "Per-tool wire schema size:", "tool_search", "edit", "view"} {
		if !strings.Contains(msg, want) {
			t.Errorf("failure text missing %q:\n%s", want, msg)
		}
	}
	if !strings.Contains(msg, "bash") && !strings.Contains(msg, "powershell") {
		t.Errorf("failure text missing shell tool (bash/powershell):\n%s", msg)
	}
}

// The loadout screen quotes the real first request, not a sum of rows (owner,
// 2026-12-12: 5,208 on screen, 3.1K counted by the server). Within 10%.
func TestP54_TheLoadoutScreenFigureMatchesTheRealFirstRequest(t *testing.T) {
	hermeticMachine(t, true)
	b := measureFirstRequest(t)
	CalibrateLoadout(nil, nil, nil, nil, nil)
	got, ok := config.MeasuredFirstRequestTokens()
	if !ok {
		t.Fatal("no measured first-request figure after calibration")
	}
	diff := got - b.TotalTokens
	if diff < 0 {
		diff = -diff
	}
	if diff*10 > b.TotalTokens {
		t.Fatalf("screen says %d tokens, the real first request is %d (more than 10%% apart)", got, b.TotalTokens)
	}
}

// firstRequestProfileCeiling is the owner's order of 2026-12-12 as a hard
// ceiling for EVERY profile: the first request, with all 1,419 Fieldkit tools
// behind the MCP servers, is at most 2,500 tokens. The default profile keeps
// its tighter gate above (800 bare, 1,200 with the fixture).
const firstRequestProfileCeiling = 2500

// G2.1: the real first request on every profile the owner can pick: three
// prompt profiles, each with and without the small-model tool profile (six
// real schemas). The test builds the request the program sends, so a part that
// grows (prompt, tool block, rules pointer, MCP list) fails here with the table.
func TestG21_FirstRequestStaysUnderTheCeilingOnEveryProfile(t *testing.T) {
	for _, small := range []bool{false, true} {
		for _, profile := range []string{config.ProfileFull, config.ProfileCompact, config.ProfileMinimal} {
			name := profile + "/default-tools"
			if small {
				name = profile + "/small-tools"
			}
			t.Run(name, func(t *testing.T) {
				hermeticMachine(t, true)
				if small {
					t.Setenv(smallProfileEnv, "1")
				} else {
					t.Setenv(smallProfileEnv, "")
				}
				firstRequestPromptProfile = profile
				t.Cleanup(func() { firstRequestPromptProfile = "" })
				b := measureFirstRequest(t)
				t.Logf("G2.1 %s: total=%d system=%d tools=%d tokens", name, b.TotalTokens, b.PromptTokens, b.ToolsTokens)
				if err := checkFirstRequestLimit(b, firstRequestProfileCeiling); err != nil {
					t.Fatal(err)
				}
				if !small && profile == config.ProfileFull {
					return
				}
				// A smaller profile never costs more than the full one.
				firstRequestPromptProfile = config.ProfileFull
				if full := measureFirstRequest(t); !small && b.TotalTokens > full.TotalTokens {
					t.Errorf("%s is %d tokens, more than full (%d)", name, b.TotalTokens, full.TotalTokens)
				}
			})
		}
	}
}
