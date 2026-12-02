package agent

import (
	"encoding/json"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// GORILLA FIX (row 29): compaction replaces tool results with a model's prose, and the notes saying
// a read was partial or failed went with them, so later turns claimed material that was never read.
// This list is built from the tool results themselves and appended to the summary.

const readCoverageHeader = "NOT FULLY READ (recorded by Gorilla from tool results, not by the summarizer; do not claim these were read in full):"

const maxReadCoverageLines = 40

var partialReadMarkers = map[string][]struct{ marker, why string }{
	tools.ViewToolName: {
		{"(File has more lines.", "only part of the file was read"},
		{"[truncated: converted text", "converted text was cut"},
		{"[TRUNCATED:", "output was cut"},
	},
	tools.FetchToolName: {
		{"[CUT AT THE TOKEN BUDGET", "only the start was read"},
		{"[TRUNCATED:", "output was cut"},
		{"THIN PAGE:", "almost no readable text"},
		{"no readable text could be", "no readable text"},
	},
}

// readCoverage lists the reads in msgs that were partial or failed, keeping the list an earlier
// summary already carried.
func readCoverage(msgs []message.Message) string {
	targets := map[string]string{}
	seen := map[string]bool{}
	var lines []string
	add := func(line string) {
		if !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	for i, m := range msgs {
		if i == 0 {
			// The first message after slicing is the previous summary, if there was one.
			if _, old, found := strings.Cut(m.Content().Text, readCoverageHeader); found {
				for _, line := range strings.Split(old, "\n") {
					if strings.HasPrefix(line, "- ") {
						add(line)
					}
				}
			}
		}
		for _, call := range m.ToolCalls() {
			var in struct {
				Path string `json:"file_path"`
				URL  string `json:"url"`
			}
			if json.Unmarshal([]byte(call.Input), &in) == nil {
				targets[call.ID] = strings.Join(strings.Fields(in.Path+in.URL), " ")
			}
		}
		for _, res := range m.ToolResults() {
			markers, isRead := partialReadMarkers[res.Name]
			if !isRead {
				continue
			}
			why := ""
			for _, mk := range markers {
				if strings.Contains(res.Content, mk.marker) {
					why = mk.why
					break
				}
			}
			if why == "" && res.IsError {
				why = "the read failed"
			}
			if why == "" {
				continue
			}
			target := targets[res.ToolCallID]
			if target == "" {
				target = "(target unknown)"
			}
			add("- " + res.Name + " " + target + ": " + why)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	if n := len(lines) - maxReadCoverageLines; n > 0 {
		lines = lines[n:]
	}
	return "\n\n" + readCoverageHeader + "\n" + strings.Join(lines, "\n")
}
