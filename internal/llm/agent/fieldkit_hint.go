package agent

// GORILLA (2026-10-19): put the Fieldkit tools that fit a request in front of
// the model, matched in-process (internal/fieldkit, milliseconds, no server
// start). Gemma 4 E2B, measured that day, answered "no such tool" for the TV,
// an Office file and the cooling profile without ever calling discover.

import (
	"os/exec"
	"strings"
	"sync"
	"unicode"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/fieldkit"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
)

// fieldkitHint returns the hint for a request, or "" when nothing fits or this
// computer has no Fieldkit: neither its MCP server nor its command.
func fieldkitHint(sessionID, request string) string {
	cfg := config.Get()
	if cfg == nil {
		return ""
	}
	if !hasSearchIntent(request) {
		return ""
	}
	// P59: a read question gets the cheap built-in tools first, always.
	read := fieldkit.ReadHint(request)
	_, server := cfg.MCPServers["fieldkit"]
	_, err := exec.LookPath("fieldkit")
	seen := hintsSeen(sessionID)
	hint, used, err := fieldkit.HintExcept(request, server, err == nil, seen)
	for _, k := range used {
		seen[k] = true // never the same tool twice in one conversation
	}
	if err != nil {
		logging.Warn("the Fieldkit search failed; no hint", "error", err)
	}
	// GORILLA (2026-12-07): MCP tools are not loaded until searched for. A model
	// told to call fieldkit_describe did not have it, and did the work by hand.
	if strings.Contains(hint, "fieldkit_describe") {
		tools.MarkDiscovered(sessionID, "fieldkit_describe", "fieldkit_run")
	}
	return read + hint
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

var (
	seenMu    sync.Mutex
	seenHints = map[string]map[string]bool{}
)

// hintsSeen is the set of hint entries already sent in this conversation.
// One message at a time is built per session, so the set has one writer.
func hintsSeen(sessionID string) map[string]bool {
	seenMu.Lock()
	defer seenMu.Unlock()
	m := seenHints[sessionID]
	if m == nil {
		m = map[string]bool{}
		seenHints[sessionID] = m
	}
	return m
}
