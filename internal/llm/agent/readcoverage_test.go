package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

func read(id, name, input, content string, isError bool) []message.Message {
	return []message.Message{
		{Role: message.Assistant, Parts: []message.ContentPart{message.ToolCall{ID: id, Name: name, Input: input}}},
		{Role: message.Tool, Parts: []message.ContentPart{message.ToolResult{ToolCallID: id, Name: name, Content: content, IsError: isError}}},
	}
}

func TestReadCoverageSurvivesCompaction(t *testing.T) {
	var msgs []message.Message
	msgs = append(msgs, read("1", "web_fetch", `{"url":"https://example.com/share"}`, "How: THIN PAGE: only 11 characters of readable text\n\nShared chat", false)...)
	msgs = append(msgs, read("2", "view", `{"file_path":"/a/big.go"}`, "x\n\n(File has more lines. Use 'offset' parameter to read beyond line 2000)", false)...)
	msgs = append(msgs, read("3", "view", `{"file_path":"/a/whole.go"}`, "all of it", false)...)

	got := readCoverage(msgs)
	for _, want := range []string{"web_fetch https://example.com/share: almost no readable text", "view /a/big.go: only part"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "whole.go") {
		t.Errorf("a complete read was listed: %q", got)
	}

	// A second compaction starts from the first summary and must keep the list.
	again := readCoverage([]message.Message{{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "summary" + got}}}})
	if again != got {
		t.Errorf("list changed across compactions:\n%q\n%q", got, again)
	}
}
