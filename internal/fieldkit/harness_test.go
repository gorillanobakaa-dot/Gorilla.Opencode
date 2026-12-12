package fieldkit

import (
	"strings"
	"testing"
)

// GORILLA (2026-12-09, G9.11, with plan row G8.9): the model is told which harnesses Fieldkit has, and finds and
// describes their tools through the same export. If the two ever disagree, a tool is listed that cannot be described,
// or described that nobody can find.

func TestEveryToolHasAHarnessAndTheHarnessListCountsThem(t *testing.T) {
	c, err := readCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Harnesses) == 0 {
		t.Fatal("catalogue.json names no harness: regenerate it (fieldkit emerge run fieldkit-find-opencode)")
	}
	count := map[string]int{}
	for _, tool := range c.Tools {
		if tool.Harness == "" {
			t.Errorf("tool %s has no harness", tool.ID)
		}
		count[tool.Harness]++
	}
	listed := map[string]bool{}
	for _, h := range c.Harnesses {
		listed[h.ID] = true
		if h.Title == "" || h.Tools != count[h.ID] {
			t.Errorf("harness %s: title %q, lists %d tools, the catalogue has %d", h.ID, h.Title, h.Tools, count[h.ID])
		}
	}
	for id := range count {
		if !listed[id] {
			t.Errorf("tools sit in harness %s, which the harness list lacks", id)
		}
	}
}

func TestTheModelFindsExactlyTheToolsItCanDescribe(t *testing.T) {
	c, err := readCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	described := map[string]bool{}
	for _, tool := range c.Tools {
		described[tool.ID] = true
	}
	found := map[string]bool{}
	for _, line := range strings.Split(findList, "\n") {
		f := strings.Split(line, "\t")
		if len(f) >= 6 && f[1] == "tool" {
			found[strings.TrimPrefix(f[0], "tool:")] = true
		}
	}
	for id := range found {
		if !described[id] {
			t.Errorf("fieldkit_find offers %s but the catalogue has no card for fieldkit_describe", id)
		}
	}
	for id := range described {
		if !found[id] {
			t.Errorf("the catalogue describes %s but fieldkit_find never offers it", id)
		}
	}
}

func TestHarnessBlockIsOneLinePerHarnessAndNamesTheTools(t *testing.T) {
	hs, err := Harnesses()
	if err != nil || len(hs) == 0 {
		t.Fatalf("harnesses: %v, %d", err, len(hs))
	}
	server := HarnessBlock(true, false)
	for _, want := range []string{"fieldkit_discover", "fieldkit_describe", "before you write a script"} {
		if !strings.Contains(server, want) {
			t.Errorf("the block lacks %q:\n%s", want, server)
		}
	}
	if got := strings.Count(server, "\n"); got != 1 {
		t.Errorf("%d lines, want exactly one constant line however many harnesses (%d) exist", got, len(hs))
	}
	if !strings.Contains(HarnessBlock(false, true), "fieldkit find WORDS") {
		t.Error("the shell form does not name the command")
	}
	if HarnessBlock(false, false) != "" {
		t.Error("a computer with no Fieldkit must get no block")
	}
	if len(server) > 600 { // about 150 tokens at most
		t.Errorf("the block is %d bytes; it ships every turn and must stay short", len(server))
	}
}
