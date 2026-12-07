package tui

import (
	"reflect"
	"testing"

	"github.com/opencode-ai/opencode/internal/commands"
)

func TestFindKeepsThePersonsWordsAndIsListed(t *testing.T) {
	if got := findArgs("  "); !reflect.DeepEqual(got, []string{"find"}) {
		t.Fatalf("no words: %q", got)
	}
	if got := findArgs("my  computer --json"); !reflect.DeepEqual(got, []string{"find", "--", "my", "computer", "--json"}) {
		t.Fatalf("words: %q", got)
	}
	for _, c := range commands.All {
		if c.Name == "find" {
			return
		}
	}
	t.Fatal("/find is not in the command list a person reads")
}
