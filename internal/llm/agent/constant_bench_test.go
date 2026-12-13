package agent

// Plan G2.7: "change one constant" is the smallest real task, and it once took
// a local model 14 minutes. This runs it through the real loop with a stand-in
// model and fails when the program's own share (turns, and tokens sent over all
// requests: system prompt, tool schemas, history, tool results) grows past the
// budget.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

const (
	constantTaskMaxRequests = 3     // view, edit, answer
	constantTaskMaxTokens   = 9_000 // over all requests
)

// editStandIn carries the real edit schema and does the replacement itself:
// the real tool needs a history database that has no part in this budget.
type editStandIn struct {
	tools.BaseTool
	path string
}

func (e editStandIn) Run(context.Context, tools.ToolCall) (tools.ToolResponse, error) {
	body, err := os.ReadFile(e.path)
	if err != nil {
		return tools.NewTextErrorResponse(err.Error()), nil
	}
	body = []byte(strings.Replace(string(body), "const fontSize = 20", "const fontSize = 22", 1))
	if err := os.WriteFile(e.path, body, 0o600); err != nil {
		return tools.NewTextErrorResponse(err.Error()), nil
	}
	return tools.NewTextResponse("File edited: " + e.path), nil
}

func TestBenchmarkChangeOneConstant(t *testing.T) {
	var src strings.Builder
	src.WriteString("package ui\n\nconst fontSize = 20\n\n")
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&src, "func helper%d(a, b int) int { return a*%d + b }\n", i, i)
	}
	path := filepath.Join(t.TempDir(), "ui.go")
	if err := os.WriteFile(path, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	arg := strings.ReplaceAll(path, `\`, `\\`)
	p := &scriptedProvider{script: []reply{
		{calls: []message.ToolCall{{ID: "c1", Name: tools.ViewToolName, Type: "function", Finished: true,
			Input: `{"file_path":"` + arg + `"}`}}},
		{calls: []message.ToolCall{{ID: "c2", Name: tools.EditToolName, Type: "function", Finished: true,
			Input: `{"file_path":"` + arg + `","old_string":"const fontSize = 20","new_string":"const fontSize = 22"}`}}},
		{text: "fontSize is now 22."},
	}}

	a, _ := newLoopAgent(t, config.AgentCoder, p)
	var set []tools.BaseTool
	for _, tl := range CoderAgentTools(nil, nil, nil, nil, nil) {
		if tl.Info().Name == tools.EditToolName {
			tl = editStandIn{tl, path}
		}
		set = append(set, tl)
	}
	a.tools = set

	ev := runTurn(t, a, "constant", "change fontSize from 20 to 22 in "+path)
	if ev.Error != nil {
		t.Fatalf("turn failed: %v", ev.Error)
	}
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "const fontSize = 22") {
		t.Fatal("the constant was not changed")
	}
	if p.asked > constantTaskMaxRequests {
		t.Fatalf("%d model requests, budget is %d", p.asked, constantTaskMaxRequests)
	}
	system := prompt.GetAgentPrompt(config.AgentCoder, p.Model().Provider)
	total := 0
	for i, sent := range p.history {
		n := EstimateRequestTokens(system, sent, a.visibleTools("constant"))
		t.Logf("request %d: about %d tokens", i+1, n)
		total += n
	}
	if total > constantTaskMaxTokens {
		t.Fatalf("about %d tokens sent for one constant, budget is %d", total, constantTaskMaxTokens)
	}
}
