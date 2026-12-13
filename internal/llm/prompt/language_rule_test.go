package prompt

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
)

// Plan G7.2: the answer language follows a stated rule, not whatever language
// the history happens to be in.
func TestAnswerLanguageRule(t *testing.T) {
	if got := CoderPromptFor(models.Model{}); !strings.Contains(got, "language of the user's latest message") {
		t.Fatalf("the coder prompt has no answer-language rule:\n%s", got)
	}
}
