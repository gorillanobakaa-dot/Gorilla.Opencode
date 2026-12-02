package tools

import "testing"

func TestResultStatus(t *testing.T) {
	cases := []struct {
		name, content string
		isError       bool
		want          string
	}{
		{BashToolName, "hello\n", false, "ok"},
		{BashToolName, "boom\n\nExit code 2", false, "exit 2"},
		{BashToolName, "\nExit code 1\nrobocopy: success - files copied", false, "exit 1"},
		{BashToolName, "Exit code 1\nmore output\nand more", false, "ok"},
		{BashToolName, "partial\nCommand was aborted before completion", false, "STOPPED"},
		{BashToolName, "refused", true, "ERROR"},
		{"view", "Exit code 1", false, "ok"},
	}
	for _, c := range cases {
		if got := ResultStatus(c.name, c.content, c.isError); got != c.want {
			t.Errorf("ResultStatus(%q, %q, %v) = %q, want %q", c.name, c.content, c.isError, got, c.want)
		}
	}
}
