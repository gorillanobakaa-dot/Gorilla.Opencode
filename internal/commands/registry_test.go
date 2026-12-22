package commands

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// dispatchedNames extracts every name the TUI actually accepts, by reading the
// slash-command switch in internal/tui/tui.go.
//
// Reading the source is deliberate. The alternative — a hand-kept list in the
// test — drifts exactly as fast as the reference it is supposed to protect, and
// the failure being guarded against IS drift: someone adds a command and never
// documents it, or renames one and leaves a reference entry pointing nowhere.
// This is the only mechanical link between the two.
func dispatchedNames(t *testing.T) []string {
	t.Helper()

	path := filepath.Join("..", "tui", "tui.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("cannot read %s: %v", path, err)
	}
	src := string(data)

	start := strings.Index(src, "case chat.SlashCommandMsg:")
	if start < 0 {
		t.Fatalf("could not find the slash-command dispatch in %s — if it moved, this test must be pointed at it, not deleted", path)
	}
	// The switch ends at its default arm.
	rest := src[start:]
	if end := strings.Index(rest, "\t\tdefault:"); end > 0 {
		rest = rest[:end]
	}

	caseRe := regexp.MustCompile(`case ((?:"[a-z0-9?-]+"(?:,\s*)?)+):`)
	strRe := regexp.MustCompile(`"([a-z0-9?-]+)"`)

	var names []string
	for _, m := range caseRe.FindAllStringSubmatch(rest, -1) {
		for _, s := range strRe.FindAllStringSubmatch(m[1], -1) {
			names = append(names, s[1])
		}
	}
	if len(names) == 0 {
		t.Fatal("extracted no command names; the parser no longer matches the dispatch code")
	}
	return names
}

// Every command a user can type must be documented, or the reference is a lie by
// omission — which is worse than no reference, because it is believed.
func TestEveryDispatchedCommandIsDocumented(t *testing.T) {
	for _, name := range dispatchedNames(t) {
		if ByName(name) == nil {
			t.Errorf("/%s can be typed but is not in the reference; add it to All in registry.go", name)
		}
	}
}

// And the reverse: a documented command that does nothing sends the user in
// circles.
func TestEveryDocumentedCommandIsDispatched(t *testing.T) {
	dispatched := dispatchedNames(t)
	for _, c := range All {
		for _, name := range []string{c.Name} {
			if !slices.Contains(dispatched, name) {
				t.Errorf("/%s is documented but not handled by the TUI — typing it does nothing", name)
			}
		}
	}
}

// The whole point is plain language. A blank or jargon-shaped entry defeats it.
func TestEveryCommandExplainsItself(t *testing.T) {
	seen := map[string]string{}

	for i := range All {
		c := &All[i]
		t.Run(c.Name, func(t *testing.T) {
			if strings.TrimSpace(c.Name) == "" {
				t.Fatal("empty name")
			}
			if prev, dup := seen[c.Name]; dup {
				t.Fatalf("name %q already used by %q", c.Name, prev)
			}
			seen[c.Name] = c.Name
			for _, a := range c.Aliases {
				if prev, dup := seen[a]; dup {
					t.Errorf("alias %q collides with %q", a, prev)
				}
				seen[a] = c.Name
			}

			if strings.TrimSpace(c.Summary) == "" {
				t.Error("empty Summary — the row would render nameless")
			}
			if !strings.HasSuffix(strings.TrimSpace(c.Summary), ".") {
				t.Errorf("Summary should be a sentence: %q", c.Summary)
			}
			if n := len(c.Summary); n > 60 {
				t.Errorf("Summary is %d chars; it has to fit one line: %q", n, c.Summary)
			}
			if strings.TrimSpace(c.Detail) == "" {
				t.Error("empty Detail — no explanation of why anyone would use this")
			}
			if !slices.Contains(GroupOrder, c.Group) {
				t.Errorf("group %q is not in GroupOrder, so the command would never be displayed", c.Group)
			}

			// Internal vocabulary that means nothing to someone who has not read
			// the code. "loadout" and "root" are the words this codebase uses for
			// the feature switches and the working folders; neither belongs in
			// user-facing text.
			for _, jargon := range []string{"loadout", "workspace root", "pubsub", "tea.", "LSP client", "provider entry"} {
				if strings.Contains(strings.ToLower(c.Summary+" "+c.Detail), strings.ToLower(jargon)) {
					t.Errorf("uses internal jargon %q: the reference exists because the user said they were getting confused", jargon)
				}
			}
		})
	}
}

// Every group with commands must be displayable, and no group may be empty.
func TestGroupsAreConsistent(t *testing.T) {
	for _, g := range GroupOrder {
		if len(InGroup(g)) == 0 {
			t.Errorf("group %q has no commands but is in GroupOrder — it would render as an empty heading", g)
		}
	}
}

func TestByName(t *testing.T) {
	if c := ByName("models"); c == nil || c.Name != "model" {
		t.Errorf("alias lookup failed: %v", c)
	}
	if c := ByName("/CD"); c == nil || c.Name != "cd" {
		t.Errorf("lookup should tolerate a leading slash and case: %v", c)
	}
	if c := ByName("  settings "); c == nil {
		t.Error("lookup should tolerate surrounding space")
	}
	if c := ByName("definitely-not-a-command"); c != nil {
		t.Errorf("unknown name returned %v", c)
	}
}

// An unknown command should point somewhere useful. The old message listed a
// dozen commands regardless of what was typed.
func TestSuggest(t *testing.T) {
	if got := Suggest("modl", 3); len(got) == 0 {
		t.Error("no suggestion for a near-miss of 'model'")
	}
	if got := Suggest("mod", 3); !slices.Contains(got, "model") {
		t.Errorf("Suggest(\"mod\") = %v, want it to include model", got)
	}
	if got := Suggest("dir", 3); len(got) == 0 {
		t.Errorf("Suggest(\"dir\") = %v, want the dir-ish commands", got)
	}
	if got := Suggest("", 3); got != nil {
		t.Errorf("empty input should suggest nothing, got %v", got)
	}
	if got := Suggest("s", 10); len(got) > 10 {
		t.Errorf("Suggest ignored its limit: %d results", len(got))
	}
}

// paletteCommandIDs extracts the commands registered in the ctrl+k palette.
func paletteCommandIDs(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "tui", "tui.go"))
	if err != nil {
		t.Skipf("cannot read tui.go: %v", err)
	}
	re := regexp.MustCompile(`RegisterCommand\(dialog\.Command\{\s*ID:\s*"([a-z0-9-]+)"`)
	var ids []string
	for _, m := range re.FindAllStringSubmatch(string(data), -1) {
		ids = append(ids, m[1])
	}
	if len(ids) == 0 {
		t.Fatal("found no palette commands; the parser no longer matches RegisterCommand")
	}
	return ids
}

// Anything reachable from the command palette must ALSO be typeable as a slash
// command.
//
// GORILLA OVERRIDE (2026-08-17): this trap has now bitten three times. CLAUDE.md
// records it for /usage — "typed commands dispatch through this switch, NOT the
// command palette, so a palette RegisterCommand alone left /usage reported as
// 'Unknown command'" — and an audit on 2026-08-17 found /compact and /init in
// exactly the same state. /compact is the one that hurt: on a small-context
// model it is the difference between a session that survives and one that
// degrades, and the capability was fully built and simply unreachable by the
// route this program teaches everywhere else.
//
// A palette entry is not a command. Typing it is.
func TestEveryPaletteCommandIsAlsoTypeable(t *testing.T) {
	typed := make(map[string]bool)
	for _, n := range dispatchedNames(t) {
		typed[n] = true
	}
	for _, id := range paletteCommandIDs(t) {
		if !typed[id] {
			t.Errorf("%q is in the command palette but typing /%s answers \"Unknown command\" — add it to the dispatch switch in tui.go and to All in registry.go", id, id)
		}
		if ByName(id) == nil {
			t.Errorf("%q is in the command palette but absent from the reference; it cannot be discovered in /help", id)
		}
	}
}

// The commands below are named here on purpose: each must be in the registry, typeable (a dispatch case in the
// TUI) and explain itself. Adding a command means adding its name to this list; `fieldkit integration check`
// fails until it is there.
func TestListedCommandsAreRegisteredDispatchedAndExplained(t *testing.T) {
	listed := []string{
		"arsenal", "clear", "plain", "review", "port", "resume", "sessions", "copy", "export", "add-dir",
		"connect", "purge", "update", "connection", "providers", "login", "logout", "usage", "context",
		"settings", "tps", "prompts", "reset", "compact", "plan", "init", "mode", "work", "yolo", "tasks",
	}
	dispatched := dispatchedNames(t)
	for _, n := range listed {
		c := ByName(n)
		if c == nil {
			t.Errorf("/%s is not in the registry", n)
			continue
		}
		if c.Summary == "" {
			t.Errorf("/%s has no summary, so /help cannot say what it does", n)
		}
		if !slices.Contains(dispatched, c.Name) {
			t.Errorf("/%s is registered but the TUI has no case for it", n)
		}
	}
}

// F20/F24/F25: /sitrep is typed, dispatched and documented.
func TestSitrepIsDispatchedAndDocumented(t *testing.T) {
	if ByName("sitrep") == nil {
		t.Fatal("/sitrep is not in the reference")
	}
	if !slices.Contains(dispatchedNames(t), "sitrep") {
		t.Fatal("/sitrep is in the reference but the TUI does not dispatch it")
	}
}

func TestExpandAndFullviewAreDispatchedAndDocumented(t *testing.T) {
	dispatched := dispatchedNames(t)
	for _, name := range []string{"expand", "fullview"} {
		if ByName(name) == nil {
			t.Fatalf("/%s is not in the reference", name)
		}
		if !slices.Contains(dispatched, name) {
			t.Fatalf("/%s is in the reference but the TUI does not dispatch it", name)
		}
	}
}

// G6.3: /fieldkit is registered, and /fk is its short alias.
func TestFieldkitCommandAndAlias(t *testing.T) {
	for _, c := range All {
		if c.Name == "fieldkit" {
			if len(c.Aliases) != 1 || c.Aliases[0] != "fk" {
				t.Errorf("fieldkit aliases = %v, want [fk]", c.Aliases)
			}
			return
		}
	}
	t.Error(`command "fieldkit" is not registered`)
}

// P149: /rewind exists, /undo reaches it, and it waits for the turn to end
// (it changes files).
func TestRewindCommandHasUndoAliasAndWaitsForTheTurn(t *testing.T) {
	c := ByName("rewind")
	if c == nil {
		t.Fatal("/rewind is not registered")
	}
	if ByName("undo") != c {
		t.Error("/undo must reach /rewind")
	}
	if RunsWhileBusy("rewind", "") {
		t.Error("/rewind must wait until the turn ends")
	}
}
