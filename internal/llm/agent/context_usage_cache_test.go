package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
)

// G5.2: a server that reports no cache figures must never be shown as "0".
func TestUnreportedCacheIsNeverZero(t *testing.T) {
	line := func(p models.ModelProvider, u provider.TokenUsage) string {
		return FormatContextUsagePlain(BuildContextUsage(ContextUsageInput{
			Model:     models.Model{ID: "m", Provider: p, ContextWindow: 32000},
			LastUsage: u,
		}), 100)
	}
	silent := provider.TokenUsage{InputTokens: 100, OutputTokens: 10}
	if got := line(models.ProviderLocal, silent); !strings.Contains(got, "re-used from its cache: not reported by this server (so this is not zero). Thinking") {
		t.Errorf("unreported cache shown as a number:\n%s", got)
	}
	// An OpenAI-style server that reports cached_tokens=0: a real zero read,
	// still no word about writes.
	zero := silent
	zero.CacheReported = true
	if got := line(models.ProviderLocal, zero); !strings.Contains(got, "re-used from its cache: 0 tokens. Thinking") {
		t.Errorf("reported zero read lost, or write invented:\n%s", got)
	}
	if got := line(models.ProviderAnthropic, zero); !strings.Contains(got, "re-used from its cache: 0 tokens. Saved in the cache for next time: 0 tokens.") {
		t.Errorf("Anthropic reports both:\n%s", got)
	}
}
