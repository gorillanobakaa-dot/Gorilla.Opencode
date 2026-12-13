package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/session"
)

// G5.4 / audit R4: every category BuildContextUsage adds has one plain sentence.
func TestEveryCategoryHasHelp(t *testing.T) {
	isolateConfigDir(t)
	rep := BuildContextUsage(ContextUsageInput{
		Model:           models.Model{ID: "t", Name: "T", ContextWindow: 100_000, DefaultMaxTokens: 8000},
		Session:         session.Session{ID: "s"},
		SystemPrompt:    "system",
		EnvAndToolTable: "env",
		Now:             time.Now(),
	})
	if len(rep.Categories) == 0 {
		t.Fatal("no categories")
	}
	for _, c := range rep.Categories {
		h := CategoryHelp(c.ID)
		if h == "" || !strings.HasSuffix(h, ".") {
			t.Errorf("category %q has no one-sentence help (got %q)", c.ID, h)
		}
	}
	for id, h := range categoryHelp {
		if strings.Contains(h, ". ") {
			t.Errorf("help for %q is more than one sentence", id)
		}
	}
	if TokenHint != "1 token is about 4 characters." {
		t.Errorf("TokenHint = %q", TokenHint)
	}
	if CategoryHelp("nope") != "" {
		t.Error("unknown id must give empty help")
	}
}
