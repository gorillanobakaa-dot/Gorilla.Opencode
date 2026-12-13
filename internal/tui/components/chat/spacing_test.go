package chat

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// Plan G4.4: one blank line between block kinds, diffs keep their blank context
// lines, and the "+N more lines" footer stands on its own line.
func TestDiffAndErrorBlocksAreSpacedByOneBlankLine(t *testing.T) {
	diffText := "--- a/x.go\n+++ b/x.go\n@@ -1,4 +1,4 @@\n first\n\n-old\n+new\n last\n"
	meta, _ := json.Marshal(tools.EditResponseMetadata{Diff: diffText})
	calls := []message.ToolCall{
		{ID: "1", Name: tools.BashToolName, Input: `{"command":"ls"}`, Finished: true},
		{ID: "2", Name: tools.EditToolName, Input: `{"file_path":"x.go"}`, Finished: true},
		{ID: "3", Name: tools.ViewToolName, Input: `{"file_path":"x.go"}`, Finished: true},
	}
	results := []message.Message{{Role: message.Tool, Parts: []message.ContentPart{
		message.ToolResult{ToolCallID: "1", Content: "ok"},
		message.ToolResult{ToolCallID: "2", Content: "ok", Metadata: string(meta)},
		message.ToolResult{ToolCallID: "3", Content: "boom", IsError: true},
	}}}

	out := ansi.Strip(renderToolSteps(calls, results, 120))
	lines := strings.Split(out, "\n")
	if lines[0] == "" || lines[len(lines)-1] == "" {
		t.Errorf("a block must not start or end blank:\n%q", out)
	}
	blank := 0
	for _, l := range lines {
		if l == "" {
			blank++
		}
	}
	if strings.Contains(out, "\n\n\n") || blank < 2 {
		t.Errorf("want one blank line before the diff and one after it:\n%s", out)
	}
	if lines[1] != "" {
		t.Errorf("no blank line between the first step and the diff block:\n%s", out)
	}
}

func TestShortEditDiffKeepsBlankLinesAndOwnFooter(t *testing.T) {
	raw := "not a diff\n\n\nsecond\n" + strings.Repeat("more\n", 40)
	got := renderShortEditDiff(raw, 80)
	joined := ansi.Strip(strings.Join(got, "\n"))
	if !strings.Contains(joined, "not a diff\n\n    second") {
		t.Errorf("the blank line inside the diff was dropped or doubled:\n%q", joined)
	}
	if last := ansi.Strip(got[len(got)-1]); !strings.HasPrefix(strings.TrimSpace(last), "... +") {
		t.Errorf("the footer is not on its own line: %q", last)
	}
}
