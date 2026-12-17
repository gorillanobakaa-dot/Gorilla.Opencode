package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

func TestHasSearchIntent(t *testing.T) {
	for request, want := range map[string]bool{
		"":                            false,
		"yes":                         false,
		"ok, go ahead":                false,
		"da, continua":                false,
		"turn off the TV":             true,
		"find my old sessions":        true,
		"read the text in this image": true,
	} {
		if got := hasSearchIntent(request); got != want {
			t.Errorf("hasSearchIntent(%q) = %v, want %v", request, got, want)
		}
	}
}

// 2026-12-07: the hint named gorilla-size and said to call fieldkit_describe,
// which was not loaded, and the model listed folders by hand instead.
func TestAHintLoadsTheToolsItNames(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatal(err)
	}
	cfg := config.Get()
	old := cfg.MCPServers
	t.Cleanup(func() { cfg.MCPServers = old })
	cfg.MCPServers = map[string]config.MCPServer{"fieldkit": {}}
	const sid = "hint-loads"
	t.Cleanup(func() { tools.ForgetSession(sid) })

	if h := fieldkitHint(sid, "explain what this function does"); h != "" || tools.DiscoveredCount(sid) != 0 {
		t.Fatalf("ordinary work: %d tools loaded, hint %q", tools.DiscoveredCount(sid), h)
	}
	if h := fieldkitHint(sid, "vreau sa curat discul"); !strings.Contains(h, "- gorilla-size [") {
		t.Fatalf("hint %q", h)
	}
	for _, name := range []string{"fieldkit_describe", "fieldkit_run"} {
		if !tools.IsDiscovered(sid, name) {
			t.Errorf("%s is named in the hint and not loaded", name)
		}
	}
}
