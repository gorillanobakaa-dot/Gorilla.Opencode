package agent

// F19 and F26: a small-model profile. A 24B model given thirty tool schemas
// loses the few rules that matter; this sends it six tools and nothing else.
//
// SWITCH, NOT A TABLE. The profile is chosen by the person (or the launcher
// that starts a local model) with GORILLA_SMALL_PROFILE=1. It is NOT selected
// from a typed list of model names, and it is not yet selected by a probe: no
// measured signal separates a model that needs it from one that does not, and
// a guess would silently strip tools from a model that uses them. Off by
// default; when off visibleTools is unchanged.
//
// The six tools are read (view), write, edit, list (files), search (find) and
// run (bash). Build is run through the shell (`fieldkit emerge`), and the
// report is the person's /sitrep, built from the record.
//
// Limits already enforced by the harness and shown in /sitrep: the retry
// budget is the stuck detector (warn at 2, stop at 4 failures of one class);
// the project root is the first workspace root and every write outside it
// asks. The reasoning budget is enforced by the provider for every model on this
// machine (provider/thinkbudget.go), and so are the short descriptions
// (tools/brief.go): neither takes a tool away, so neither needs this switch.

import (
	"os"
	"strings"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
)

const smallProfileEnv = "GORILLA_SMALL_PROFILE"

var smallProfileNames = []string{
	tools.ViewToolName, tools.WriteToolName, tools.EditToolName,
	tools.FilesToolName, tools.FindToolName, tools.BashToolName,
	tools.BashOutputToolName, tools.BashStopToolName,
}

func smallProfileOn() bool {
	if config.SmallProfileEnabled() {
		return true
	}
	v := strings.ToLower(strings.TrimSpace(os.Getenv(smallProfileEnv)))
	return v == "1" || v == "true" || v == "yes"
}

// smallProfileTools keeps only the profile's tools, in their original order.
func smallProfileTools(all []tools.BaseTool) []tools.BaseTool {
	keep := map[string]bool{}
	for _, n := range smallProfileNames {
		keep[n] = true
	}
	out := make([]tools.BaseTool, 0, len(smallProfileNames))
	for _, t := range all {
		if keep[t.Info().Name] {
			out = append(out, t)
		}
	}
	return out
}
