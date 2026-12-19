package tui

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"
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

// G4.9: Find must run between the alternate-screen codes, so it never draws under
// the chat status bar; the chat screen comes back after it.
func TestFindRunsOnItsOwnScreen(t *testing.T) {
	if os.Getenv("FIND_HELPER") == "1" {
		fmt.Print("found-it")
		os.Exit(0)
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestFindRunsOnItsOwnScreen")
	cmd.Env = append(os.Environ(), "FIND_HELPER=1")
	var out bytes.Buffer
	if err := (findExec{cmd: cmd, in: strings.NewReader("\n"), out: &out}).Run(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	enter, body, leave := strings.Index(got, "\x1b[?1049h"), strings.Index(got, "found-it"), strings.Index(got, "\x1b[?1049l")
	if enter < 0 || body < enter || leave < body {
		t.Fatalf("Find is not between enter and leave of the alternate screen: %q", got)
	}
}
