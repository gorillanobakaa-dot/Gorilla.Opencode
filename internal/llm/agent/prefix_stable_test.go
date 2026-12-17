package agent

import (
	"encoding/json"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

// P54 part 3 (owner report 2026-12-12): the first word came after 1.7 s on one
// turn and 4 min 09 s on the next, because the local server re-read the whole
// prompt. Between two turns the system prompt must be byte-identical and the
// tools array may only GROW at its end; a hint rides in the new user message,
// after everything the server has cached.
func TestP54_TwoTurnsShareAByteIdenticalPrefix(t *testing.T) {
	prepareConstantBudget(t)
	all := CoderAgentTools(nil, nil, nil, nil, nil)
	const sid = "p54-prefix-two-turns"
	tools.ForgetSession(sid)
	t.Cleanup(func() { tools.ForgetSession(sid) })
	a := &agent{tools: all}

	wire := func() (string, []string) {
		var out []string
		for _, tl := range withAdvertisedShell(a.visibleTools(sid)) {
			single, err := provider.MarshalChatGPTRequest("gpt-6-luna", "", nil, []tools.BaseTool{tl})
			if err != nil {
				t.Fatal(err)
			}
			var env struct {
				Tools []json.RawMessage `json:"tools"`
			}
			if err := json.Unmarshal(single, &env); err != nil || len(env.Tools) != 1 {
				t.Fatalf("tool bytes: %v", err)
			}
			out = append(out, string(env.Tools[0]))
		}
		return prompt.GetAgentPrompt(config.AgentCoder, ""), out
	}

	sys1, tools1 := wire()
	// Between the turns: the hint loads the Fieldkit tools, then the model
	// loads two more, found in the opposite order to the catalogue.
	tools.MarkDiscovered(sid, "fieldkit_describe", "fieldkit_run")
	tools.MarkDiscovered(sid, tools.PatchPortToolName)
	tools.MarkDiscovered(sid, tools.ReviewToolName)
	sys2, tools2 := wire()

	if sys1 != sys2 {
		t.Fatal("the system prompt changed between two turns")
	}
	if len(tools2) < len(tools1) {
		t.Fatalf("the tools array shrank: %d -> %d", len(tools1), len(tools2))
	}
	for i := range tools1 {
		if tools1[i] != tools2[i] {
			t.Fatalf("tool %d changed between two turns; the array may only grow at its end:\n%s\n%s", i, tools1[i], tools2[i])
		}
	}
}
