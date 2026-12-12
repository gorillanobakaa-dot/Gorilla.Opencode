package tools

import (

	"github.com/opencode-ai/opencode/internal/hostprobe"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
)

// P54 (owner order 2026-12-12, 800-token first request): the few tools that
// send a schema on every turn go out as lean as a model can still call them:
// one or two sentences, parameter names and types, no per-property prose, no
// examples, no policy text. Everything longer is the tool's full description,
// which tool_search returns on demand (query="help:NAME"). Nothing here allows
// or refuses anything: the permission gate does that, whatever the model read.

const (
	leanEdit = `Replace one exact, unique old_string with new_string in file_path. Empty old_string creates, empty new_string deletes.`
	leanView = `Read a file with line numbers (offset, limit). OCRs images.`
	leanTool = `Load a tool: query is select:NAME or keywords; help:NAME gives docs.`
)

func leanShell() string {
	if shell.IsWindowsPowerShell() {
		chain := "chain with ';'"
		if hostprobe.IsPowerShell7() {
			chain = "chain with ';' or '&&'"
		}
		return "Run one PowerShell command; " + chain + ". 60 s default: pass timeout (ms). view and find, not cat or grep."
	}
	return "Run one shell command. 60 s default: pass timeout (ms). view and find, not cat or grep."
}

// leanDrop are optional parameters left off the always-sent schemas. Their
// full text is in the tool's description, which tool_search returns on demand
// (query="help:NAME"): console and input are for the rare command that asks a
// question, max_results for a search that wants more than the default.
var leanDrop = map[string]bool{"console": true, "input": true, "max_results": true, "workdir": true}

// leanWire is a tool with a lean description and no per-property prose.
type leanWire struct {
	BaseTool
	text string
}

func (t leanWire) Info() ToolInfo {
	i := t.BaseTool.Info()
	i.Description = t.text
	if len(i.Parameters) > 0 {
		clean := make(map[string]any, len(i.Parameters))
		for k, raw := range i.Parameters {
			m, ok := raw.(map[string]any)
			if !ok {
				clean[k] = raw
				continue
			}
			c := make(map[string]any, len(m))
			if leanDrop[k] {
				continue
			}
			for pk, pv := range m {
				if pk != "description" {
					c[pk] = pv
				}
			}
			clean[k] = c
		}
		i.Parameters = clean
	}
	return i
}

// WithLeanSchemas is the wire form of the always-sent tools. Tools it has no
// lean text for (everything else the caller sends because the model loaded
// it) go out with brief descriptions and compact schemas, as before.
func WithLeanSchemas(all []BaseTool) []BaseTool {
	out := make([]BaseTool, len(all))
	for i, t := range all {
		text := ""
		switch t.Info().Name {
		case BashToolName:
			text = leanShell()
		case EditToolName:
			text = leanEdit
		case ViewToolName:
			text = leanView
		case ToolSearchToolName:
			text = leanTool
		}
		if text == "" {
			out[i] = WithCompactSchemas([]BaseTool{t})[0]
			continue
		}
		out[i] = leanWire{t, text}
	}
	return out
}

