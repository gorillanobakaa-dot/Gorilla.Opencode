package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/arsenal"
)

// G6.1: the model sees the same manifest as /arsenal, with what is installed.
func TestArsenalTool(t *testing.T) {
	m, err := arsenal.Load()
	if err != nil {
		t.Fatal(err)
	}
	first := arsenal.ForPlatform(m).Series[0].Entries[0]
	nothing := arsenalTool{probe: func(arsenal.Manifest) (arsenal.PackageManager, map[string]arsenal.Status) {
		return arsenal.APT, map[string]arsenal.Status{}
	}}
	run := func(input string) string {
		r, err := nothing.Run(context.Background(), ToolCall{Input: input})
		if err != nil {
			t.Fatal(err)
		}
		return r.Content
	}
	if got := run(`{"action":"list"}`); !strings.Contains(got, first.ID+" ("+first.Title+"): missing") {
		t.Errorf("list lacks %s: %s", first.ID, got)
	}
	if got := run(`{"action":"need","query":"` + first.Title + `"}`); !strings.Contains(got, first.ID) {
		t.Errorf("need did not find %s: %s", first.ID, got)
	}
	if got := run(`{"action":"offer","query":"` + first.ID + `"}`); !strings.Contains(got, "do not run the command yourself") && !strings.Contains(got, first.ID+":") {
		t.Errorf("offer: %s", got)
	}
}
