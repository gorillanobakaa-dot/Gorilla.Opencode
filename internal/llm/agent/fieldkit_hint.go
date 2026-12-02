package agent

// GORILLA (2026-10-19): put the Fieldkit tools that fit a request in front of
// the model, matched in-process (internal/fieldkit, milliseconds, no server
// start). Gemma 4 E2B, measured that day, answered "no such tool" for the TV,
// an Office file and the cooling profile without ever calling discover.

import (
	"strings"
	"unicode"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/fieldkit"
	"github.com/opencode-ai/opencode/internal/logging"
)

// fieldkitHintLimit is how many tools the hint names: enough to cover a family
// (hdmi-status, hdmi-diag...), few enough that a small model reads them all.
const fieldkitHintLimit = 5

// fieldkitHint returns the hint for a request, or "" when no Fieldkit MCP
// server is configured (the model could not call the tools) or nothing fits.
func fieldkitHint(request string) string {
	cfg := config.Get()
	if cfg == nil {
		return ""
	}
	if _, ok := cfg.MCPServers["fieldkit"]; !ok {
		return ""
	}
	if !hasSearchIntent(request) {
		return ""
	}
	c, err := fieldkit.Load()
	if err != nil {
		logging.Warn("fieldkit catalogue unreadable; no hint", "error", err)
		return ""
	}
	return fieldkit.Hint(c, request, fieldkitHintLimit)
}

// fillerWords are the words of an approval or a "keep going" (English and
// Romanian). A request made only of them names nothing to search for.
var fillerWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("y yes yeah yep ok okay sure fine good great nice thanks thank you please go ahead on continue proceed do it that this the now next again carry keep going approved approve lgtm no stop wait and then all da nu bine continua mergi merge mai departe fa te rog multumesc aprob gata") {
		m[w] = true
	}
	return m
}()

// hasSearchIntent is false for a one-word message and for an approval or
// continuation, where a hint is noise that costs tokens every turn.
func hasSearchIntent(request string) bool {
	words := strings.FieldsFunc(strings.ToLower(request), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) < 2 {
		return false
	}
	for _, w := range words {
		if !fillerWords[w] {
			return true
		}
	}
	return false
}
