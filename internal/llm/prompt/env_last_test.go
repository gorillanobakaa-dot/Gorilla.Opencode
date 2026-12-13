package prompt

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
)

// Plan G1.6: the volatile <env> block comes after everything that stays the
// same, so a prompt cache keeps the rest.
func TestEnvBlockIsLast(t *testing.T) {
	stable, volatile := coderPromptParts(models.Model{})
	if strings.Contains(stable, "<env>") || !strings.Contains(volatile, "<env>") {
		t.Fatalf("the <env> block is not the volatile part:\n%s", stable)
	}
	if got := CoderPromptFor(models.Model{}); !strings.HasSuffix(strings.TrimSpace(got), strings.TrimSpace(volatile)) {
		t.Fatalf("the prompt does not end with the <env> block:\n%s", got)
	}
}
