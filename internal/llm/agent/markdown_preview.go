package agent

import (
	"regexp"
	"strings"
)

// The details pages show one line of each model answer, and a model writes
// markdown: without this the page reads "**What you asked:** **18**".
var (
	mdLink  = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdBlock = regexp.MustCompile("(?m)^[ \t]*(#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|```.*$)")
	mdBold  = regexp.MustCompile(`\*\*([^*\n]+)\*\*|__([^_\n]+)__`)
)

// plainMarkdown keeps the words and drops the markup. Underscores inside names
// (read_file) and lone asterisks (2 * 3) are left alone.
func plainMarkdown(s string) string {
	s = mdBlock.ReplaceAllString(s, "")
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdBold.ReplaceAllString(s, "$1$2")
	return strings.ReplaceAll(s, "`", "")
}
