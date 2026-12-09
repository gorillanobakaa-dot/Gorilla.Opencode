package tui

import (
	"slices"
	"testing"
)

func TestFindOpensInEnglishUnlessTheHostWasToldOtherwise(t *testing.T) {
	got := findEnv([]string{"PATH=x"})
	if !slices.Contains(got, "FIELDKIT_LANG_DEFAULT=en") {
		t.Fatalf("no English default passed to Find: %v", got)
	}
	kept := findEnv([]string{"FIELDKIT_LANG_DEFAULT=de"})
	if len(kept) != 1 || kept[0] != "FIELDKIT_LANG_DEFAULT=de" {
		t.Fatalf("an existing default was overwritten: %v", kept)
	}
}
