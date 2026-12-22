package chat

import (
	"regexp"
	"strings"
)

// P148 (#3): text that is printed into the terminal is copied from it, so no line
// may end in padding. glamour pads every line to the wrap width and lipgloss
// JoinVertical pads to the widest line; a copy then carries thousands of
// invisible spaces. The colour codes at the end of a line are kept, the spaces
// before them go.
var (
	trailingPadRe = regexp.MustCompile(`(?:[ \t]|\x1b\[[0-9;:]*m)+$`)
	escSeqRe      = regexp.MustCompile(`\x1b\[[0-9;:]*m`)
)

func trimLinePadding(s string) string {
	if !strings.ContainsAny(s, " \t") {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		// A table row is drawn as wide as the window on purpose (wanted/10.png).
		if strings.Contains(l, " | ") || strings.Contains(l, "\u2502") {
			continue
		}
		loc := trailingPadRe.FindStringIndex(l)
		if loc == nil {
			continue
		}
		lines[i] = l[:loc[0]] + strings.Join(escSeqRe.FindAllString(l[loc[0]:], -1), "")
	}
	return strings.Join(lines, "\n")
}
