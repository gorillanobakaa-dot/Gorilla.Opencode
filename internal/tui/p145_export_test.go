package tui

import "testing"

func TestTrimLineEndsRemovesPaddingAndTrailingBlankArea(t *testing.T) {
	in := "hello      \n  indented\t \n\n          \n          \n"
	want := "hello\n  indented\n"
	if got := trimLineEnds(in); got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
