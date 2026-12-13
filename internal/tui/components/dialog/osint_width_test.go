package dialog

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// At 80x24 the frame is 74 columns wide; no page line may be longer than the
// room inside it, or the frame would cut it with an ellipsis.
func TestOsintPageIsWrappedToTheRealWidthAt80x24(t *testing.T) {
	const room = 80 - 6 - 1 // dialogWidth(80, 104, 6) minus the one spare column
	for _, l := range osintContentAt(room) {
		if n := utf8.RuneCountInString(l.text); n > room {
			t.Errorf("line of %d columns does not fit %d: %q", n, room, l.text)
		}
	}
}

func TestOsintPageViewAt80x24CutsNothing(t *testing.T) {
	p := NewOsintPageCmp()
	p.SetSize(80, 24)
	for _, line := range strings.Split(p.View(), "\n") {
		// The "... N more line(s)" footer is the page's own; a cut line ends in "...".
		if strings.Contains(line, "...") && !strings.Contains(line, "more line(s)") {
			t.Errorf("the 80x24 view cuts a line: %q", line)
		}
	}
}
