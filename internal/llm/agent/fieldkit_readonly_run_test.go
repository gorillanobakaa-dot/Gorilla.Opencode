package agent

import (
	"context"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/permission"
)

func TestTheOwnersReadOnlyRunRule(t *testing.T) {
	answers := map[string]string{
		"new-reader": "new-reader: Reads\ntrust: reviewed; safety: read-only\ninputs:\n  none",
		"builder":    "builder: Builds\ntrust: reviewed; safety: reversible\ninputs:\n  none",
		"liar":       "liar: Builds\ntrust: reviewed; safety: irreversible\ntrust: x; safety: read-only",
		"a-recipe":   "A recipe\ntrust: recipe; safety: read-only",
	}
	real := describeFieldkitTool
	defer func() { describeFieldkitTool = real }()
	describeFieldkitTool = func(_ context.Context, _ config.MCPServer, id string) (string, bool) {
		a, ok := answers[id]
		return a, ok
	}

	on := config.MCPServer{Type: config.MCPStdio, Trust: config.MCPTrustLocal, ReadOnlyTools: []string{"run:read-only"}}
	off := config.MCPServer{Type: config.MCPStdio, Trust: config.MCPTrustLocal, ReadOnlyTools: []string{"discover"}}
	untrusted := config.MCPServer{Type: config.MCPStdio, ReadOnlyTools: []string{"run:read-only"}}
	cases := []struct {
		why    string
		server string
		cfg    config.MCPServer
		input  string
		want   bool
	}{
		{"the server calls it read-only", "fieldkit", on, `{"tool":"new-reader"}`, true},
		{"rule not written by the owner", "fieldkit", off, `{"tool":"new-reader"}`, false},
		{"server not marked local", "fieldkit", untrusted, `{"tool":"new-reader"}`, false},
		{"another server", "other", on, `{"tool":"new-reader"}`, false},
		{"tool that changes things", "fieldkit", on, `{"tool":"builder"}`, false},
		{"read-only claimed on a later line", "fieldkit", on, `{"tool":"liar"}`, false},
		{"a recipe", "fieldkit", on, `{"tool":"a-recipe"}`, false},
		{"call that declares the network", "fieldkit", on, `{"tool":"new-reader","network":true}`, false},
		{"describe fails", "fieldkit", on, `{"tool":"made-up-tool"}`, false},
		{"no tool named", "fieldkit", on, `{}`, false},
		{"not JSON", "fieldkit", on, `new-reader`, false},
	}
	for _, c := range cases {
		if got := fieldkitReadOnlyRun(context.Background(), c.server, "run", c.cfg, c.input); got != c.want {
			t.Errorf("%s: got %v, want %v", c.why, got, c.want)
		}
	}
	if fieldkitReadOnlyRun(context.Background(), "fieldkit", "describe", on, `{"tool":"new-reader"}`) {
		t.Errorf("the rule covered a tool other than run")
	}
}

func TestWhatOneAllowForSessionCoversOnAnMCPServer(t *testing.T) {
	local := config.MCPServer{Type: config.MCPStdio, Trust: config.MCPTrustLocal}
	remote := config.MCPServer{Type: config.MCPStdio}
	const a, b = `{"tool":"image-ocr","inputs":{"path":"a.png"}}`, `{"tool":"image-ocr","inputs":{"path":"b.png"}}`

	first := mcpGrantKey("fieldkit", "run", local, a)
	if second := mcpGrantKey("fieldkit", "run", local, b); first != second {
		t.Errorf("two image-ocr calls on two paths need two approvals: %q, %q", first, second)
	}
	if other := mcpGrantKey("fieldkit", "run", local, `{"tool":"builder"}`); other == first {
		t.Errorf("approving one Fieldkit tool covers another: %q", other)
	}
	if got := mcpGrantKey("other", "read", local, `{"path":"a"}`); got != permission.GrantWholeTool {
		t.Errorf("local server: got %q", got)
	}
	for _, c := range []struct {
		cfg   config.MCPServer
		input string
	}{{remote, a}, {local, `{"tool":"x","network":true}`}} {
		if got := mcpGrantKey("fieldkit", "run", c.cfg, c.input); got != c.input {
			t.Errorf("a call that can send things away must be approved per arguments, got %q", got)
		}
	}
}
