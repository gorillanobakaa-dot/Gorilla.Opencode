package chat

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// Plan G4.7: the files tool is named after what it did, with the path; a folder
// listing never reads "Edited" followed by the raw request.
func TestFilesStepsAreNamedByActionWithThePath(t *testing.T) {
	for _, c := range []struct{ input, want, path string }{
		{`{"action":"list","path":"/tmp/proj"}`, "Listed", "/tmp/proj"},
		{`{"action":"list","path":"/tmp/proj","pattern":"*.go"}`, "Searched", "*.go in /tmp/proj"},
		{`{"action":"info","path":"/tmp/proj/a.txt"}`, "Read", "/tmp/proj/a.txt"},
		{`{"action":"move","path":"a","dest":"b"}`, "Moved", "a to b"},
	} {
		calls := []message.ToolCall{{ID: "1", Name: tools.FilesToolName, Input: c.input, Finished: true}}
		results := []message.Message{{Role: message.Tool, Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "1", Content: "ok"},
		}}}
		out := ansi.Strip(renderToolSteps(calls, results, 120))
		if !strings.Contains(out, c.want) || !strings.Contains(out, c.path) {
			t.Errorf("%s: want %q with %q, got %q", c.input, c.want, c.path, out)
		}
		if strings.Contains(out, "Edited") || strings.Contains(out, `"action"`) {
			t.Errorf("%s: raw request or wrong verb shown: %q", c.input, out)
		}
	}
}
