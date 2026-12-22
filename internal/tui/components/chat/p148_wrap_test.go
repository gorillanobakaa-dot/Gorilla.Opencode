package chat

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// P148 #3: a line never ends in padding; the colour codes at its end stay.
func TestTrimLinePaddingKeepsColourAndDropsSpaces(t *testing.T) {
	in := "hello     \n\x1b[1mbold\x1b[0m   \x1b[0m\n      \nplain\n"
	got := trimLinePadding(in)
	want := "hello\n\x1b[1mbold\x1b[0m\x1b[0m\n\nplain\n"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

// P148 #3: what the person copies from the terminal carries no invisible padding.
func TestFlatMessageHasNoTrailingPadding(t *testing.T) {
	msg := "A short line.\n\n- one\n- a much longer list entry that is here to make the lines differ in width\n\n```\ncode\n```\n"
	for _, user := range []bool{false, true} {
		out := renderMessageFlat(msg, user, 80)
		for i, l := range strings.Split(ansi.Strip(out), "\n") {
			if l != strings.TrimRight(l, " \t") {
				t.Errorf("user=%v line %d ends in spaces: %q", user, i, l)
			}
		}
	}
	if md := ansi.Strip(toMarkdown(msg, false, 80)); strings.Contains(md, "  \n") {
		t.Errorf("markdown output still pads lines: %q", md)
	}
}

// P148 #4: a paragraph is filled to the window width: the first word of the next
// line would not have fitted on this one. (A break after "large" at half the
// width broke "a large language model" in the Helium test.)
func TestParagraphIsFilledToTheWidth(t *testing.T) {
	const width = 60
	text := strings.Repeat("It is a large language model that fills each line as far as the window allows. ", 4)
	out := ansi.Strip(renderMessageFlat(text, false, width))
	lines := strings.Split(strings.TrimRight(out, "\n "), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected the paragraph to wrap, got %d lines: %q", len(lines), out)
	}
	for i := 0; i+1 < len(lines); i++ {
		cur := strings.TrimRight(lines[i], " ")
		next := strings.Fields(lines[i+1])
		if len(next) == 0 {
			continue
		}
		if ansi.StringWidth(cur)+1+ansi.StringWidth(next[0]) <= width {
			t.Errorf("line %d broke early (%d of %d columns) before %q:\n%s", i, ansi.StringWidth(cur), width, next[0], out)
		}
	}
}
