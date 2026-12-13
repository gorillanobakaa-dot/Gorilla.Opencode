package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/session"
)

// Plan G2.4: the stops act only when set, and name the limit and how to change it.
func TestWorkLimitStop(t *testing.T) {
	s := session.Session{Cost: 3, CumulativePromptTokens: 90_000, CumulativeCompletionTokens: 20_000}
	if got := workLimitStop(config.WorkLimits{}, s, 0); got != "" {
		t.Fatalf("no limit set, stopped anyway: %s", got)
	}
	if got := workLimitStop(config.WorkLimits{SessionUSD: 2}, s, 0); !strings.Contains(got, "/work budget") {
		t.Fatalf("session budget: %q", got)
	}
	if got := workLimitStop(config.WorkLimits{TurnTokens: 50_000}, s, 10_000); !strings.Contains(got, "/work tokens") {
		t.Fatalf("turn ceiling: %q", got)
	}
	if got := workLimitStop(config.WorkLimits{TurnTokens: 50_000, SessionUSD: 10}, s, 100_000); got != "" {
		t.Fatalf("this turn used 10000 tokens, under both limits: %s", got)
	}
}
