package agent

import (
	"context"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/tools"
)

type profileFake struct{ name string }

func (f profileFake) Info() tools.ToolInfo { return tools.ToolInfo{Name: f.name} }
func (f profileFake) Run(context.Context, tools.ToolCall) (tools.ToolResponse, error) {
	return tools.ToolResponse{}, nil
}

func TestSmallProfileKeepsSixToolsInOrderAndIsOffByDefault(t *testing.T) {
	t.Setenv(smallProfileEnv, "")
	if smallProfileOn() {
		t.Fatal("the profile must be off by default")
	}
	t.Setenv(smallProfileEnv, "1")
	if !smallProfileOn() {
		t.Fatal("GORILLA_SMALL_PROFILE=1 must switch it on")
	}
	var all []tools.BaseTool
	for _, n := range []string{"web_search", "bash", "view", "windows", "write", "review", "edit", "files", "find", "patch"} {
		all = append(all, profileFake{n})
	}
	got := smallProfileTools(all)
	want := []string{"bash", "view", "write", "edit", "files", "find"}
	if len(got) != len(want) {
		t.Fatalf("kept %d tools, want %d", len(got), len(want))
	}
	for i, g := range got {
		if g.Info().Name != want[i] {
			t.Errorf("tool %d is %s, want %s", i, g.Info().Name, want[i])
		}
	}
}
