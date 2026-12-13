package agent

import "testing"

// G4.10: model-answer previews do not show markdown markup.
func TestPlainMarkdownKeepsTheWords(t *testing.T) {
	for in, want := range map[string]string{
		"**What you asked:** **18**":       "What you asked: 18",
		"## Result\n- one\n- two":          "Result\none\ntwo",
		"see [the docs](https://x.test/a)": "see the docs",
		"run `read_file` on 2 * 3 * 4":     "run read_file on 2 * 3 * 4",
		"```go\nx := 1\n```":               "\nx := 1\n",
	} {
		if got := plainMarkdown(in); got != want {
			t.Errorf("plainMarkdown(%q) = %q, want %q", in, got, want)
		}
	}
}
