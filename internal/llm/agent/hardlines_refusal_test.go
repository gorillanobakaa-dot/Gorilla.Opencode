package agent

import (
	"strings"
	"testing"
)

// F11: a refusal that already says what to run or do gets no second,
// longer instruction after it. It stays a refusal either way.
func TestHardlinesRefusalWithACommandOrWordsAddsOnlyNotRun(t *testing.T) {
	for _, why := range []string{
		"blocked. Copy this: fieldkit ship push --auto",
		"blocked. Do this: use fieldkit size recycle",
	} {
		got := hardlinesRefusal("bash", why)
		if !strings.HasPrefix(got, HookRefusedPrefix) || !strings.Contains(got, "The bash tool was NOT run.") {
			t.Errorf("not a refusal that says it was not run: %q", got)
		}
		if strings.Contains(got, "Do not retry another way") || strings.Contains(got, "never read credential files") {
			t.Errorf("long guidance added beside a reason that has its own instruction: %q", got)
		}
		if !strings.HasSuffix(got, "NOT run.") {
			t.Errorf("text follows the not-run sentence: %q", got)
		}
	}
}

func TestHardlinesRefusalWithNeitherKeepsTheGuidance(t *testing.T) {
	got := hardlinesRefusal("bash", "pushing to main is a hard line.")
	if !strings.HasPrefix(got, HookRefusedPrefix) || !strings.Contains(got, "NOT run") ||
		!strings.Contains(got, "fieldkit ship push") || !strings.Contains(got, "fieldkit size recycle") {
		t.Errorf("guidance missing: %q", got)
	}
}
