package featurecheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// kindCase is one kind of feature as the real rules.yaml finds it: the file it
// lives in, a declaration of one feature called "zzfeat", and the screen file
// with and without it.
type kindCase struct {
	kind, source, declared, screen, shown, hidden string
}

var kindCases = []kindCase{
	{"command", "internal/commands/registry.go", "\tName: \"zzfeat\",\n",
		"docs/COMMANDS.md", "### `/zzfeat`\n", "### `/other`\n"},
	{"key", "internal/tui/tui.go", "key.NewBinding(key.WithKeys(\"x\"), key.WithHelp(\"zzfeat\", \"does it\"))\n",
		"internal/commands/help_sections.go", "BindingKeys: []string{\"zzfeat\"},\n", "BindingKeys: []string{\"other\"},\n"},
	{"tool", "internal/llm/tools/zz.go", "const ZZToolName = \"zzfeat\"\n",
		"internal/commands/help_sections.go", "{Label: \"zzfeat\", Summary: \"s\"},\n", "{Label: \"other\"},\n"},
	{"built-in program", "internal/toolbox/SHA256SUMS", strings.Repeat("a", 64) + "  windows-amd64/zzfeat.exe\n",
		"internal/toolbox/helpers.json", "[{\"name\": \"zzfeat\"}]\n", "[{\"name\": \"other\"}]\n"},
	{"setting", "internal/config/settings.go", "\t\tID:      \"zzfeat\",\n",
		"docs/SETTINGS.md", "| `zzfeat` | x |\n", "| `other` | x |\n"},
	{"hook event", "internal/config/hooks.go", "\tHookZZ = \"zzfeat\"\n",
		"internal/helppages/helppages.go", "b.p(\"zzfeat runs at the end\")\n", "b.p(\"other\")\n"},
	{"helper role", "internal/llm/agent/agent-tool.go", "\tAgentRoleZZ = \"zzfeat\"\n",
		"internal/helppages/helppages.go", "b.h(\"zzfeat: does it\")\n", "b.h(\"other: x\")\n"},
}

func findingsOf(t *testing.T, root, kind string) []Finding {
	t.Helper()
	items, found, err := Inventory(root)
	if err != nil {
		t.Fatal(err)
	}
	var mine []Finding
	for _, f := range found {
		if f.Kind == "not-shown" && strings.Contains(f.Detail, kind+" zzfeat ") {
			mine = append(mine, f)
		}
	}
	seen := false
	for _, it := range items {
		if it.Kind == kind && it.Name == "zzfeat" {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("%s zzfeat was not found in %s: the find pattern in rules.yaml does not match", kind, root)
	}
	return mine
}

// One failing test per kind (B1.4): a feature that is in the code but not on
// its screen is a finding; once the screen shows it, the finding is gone.
func TestEachKindFailsWhenItsScreenLeavesAFeatureOut(t *testing.T) {
	for _, c := range kindCases {
		t.Run(c.kind, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, c.source, c.declared)
			write(t, root, c.screen, c.hidden)
			if got := findingsOf(t, root, c.kind); len(got) != 1 {
				t.Fatalf("a %s missing from %s must be one finding, got %v", c.kind, c.screen, got)
			}
			write(t, root, c.screen, c.shown)
			if got := findingsOf(t, root, c.kind); len(got) != 0 {
				t.Fatalf("a %s shown on %s must pass, got %v", c.kind, c.screen, got)
			}
		})
	}
}

func TestEveryKindInRulesHasACase(t *testing.T) {
	_, found, err := Inventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cased := map[string]bool{}
	for _, c := range kindCases {
		cased[c.kind] = true
	}
	kinds := 0
	for _, f := range found {
		if f.Kind != "nothing-found" {
			continue
		}
		kinds++
		if !cased[f.Surface] {
			t.Errorf("kind %q in rules.yaml has no case in kindCases: add one that proves it can fail", f.Surface)
		}
	}
	if kinds != len(kindCases) {
		t.Errorf("an empty tree must report nothing-found once per kind: %d kinds, %d cases", kinds, len(kindCases))
	}
}

const leftOutRules = `inventory:
  - kind: tool
    find:
      - {glob: "t.go", pattern: 'ToolName\s*=\s*"([a-z_]+)"'}
    shown_on:
      - {surface: "/help", glob: "help.go", pattern: 'Label:\s*"{name}"'}
    left_out:
      - {name: hidden, reason: "only for tests"}
      - {name: quiet, reason: ""}
      - {name: gone, reason: "removed last year"}
`

func TestLeftOutNeedsAReasonAndAFeatureThatExists(t *testing.T) {
	root := t.TempDir()
	write(t, root, "t.go", "AToolName = \"hidden\"\nBToolName = \"quiet\"\nCToolName = \"shown\"\n")
	write(t, root, "help.go", "{Label: \"shown\"}\n")
	items, found, err := inventoryWith(root, []byte(leftOutRules))
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, f := range found {
		kinds[f.Kind] += f.Detail + ";"
	}
	if !strings.Contains(kinds["no-reason"], "quiet") {
		t.Errorf("a left-out name without a reason must be a finding: %v", found)
	}
	if !strings.Contains(kinds["stale-left-out"], "gone") {
		t.Errorf("a left-out name the code no longer has must be a finding: %v", found)
	}
	if strings.Contains(kinds["not-shown"], "hidden") || strings.Contains(kinds["not-shown"], "shown is") {
		t.Errorf("a left-out name or a shown one is not missing: %v", found)
	}
	var lines []string
	for _, it := range items {
		lines = append(lines, it.Line())
	}
	all := strings.Join(lines, "\n")
	if !strings.Contains(all, "LEFT OUT") || !strings.Contains(all, "reason: only for tests") {
		t.Errorf("the list must show the left-out item and its reason:\n%s", all)
	}
}

func TestTestFilesAreNeverReadAsFeatures(t *testing.T) {
	root := t.TempDir()
	write(t, root, "internal/llm/tools/zz_test.go", "const ZZToolName = \"zzfeat\"\n")
	items, _, err := Inventory(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.Name == "zzfeat" {
			t.Fatal("a name declared only in a _test.go file was taken as a feature")
		}
	}
}

// The B1.3 list on this source tree: every feature the code has is on its
// screen. CI runs this on every pull request (.github/workflows/ci.yml).
func TestTheRealTreeShowsEveryFeature(t *testing.T) {
	root := filepath.Join("..", "..")
	items, found, err := Inventory(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Errorf("%s", f)
	}
	per := map[string]int{}
	for _, it := range items {
		per[it.Kind]++
	}
	least := map[string]int{"command": 40, "key": 15, "tool": 20, "built-in program": 5, "setting": 10,
		"hook event": 3, "helper role": 3}
	for kind, n := range least {
		if per[kind] < n {
			t.Errorf("only %d %s(s) found, expected at least %d: a find pattern stopped matching", per[kind], kind, n)
		}
	}
}

// B1.5: CI runs the checklist on every pull request, not only when the diff
// touches this package (the test selector would skip it otherwise).
func TestCIRunsTheChecklistOnEveryPullRequest(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ci := string(b)
	step := strings.Index(ci, "name: feature checklist")
	if step < 0 {
		t.Fatal("ci.yml has no 'feature checklist' step: a hidden feature could merge")
	}
	body := ci[step:]
	if next := strings.Index(body[1:], "- name:"); next > 0 {
		body = body[:next+1]
	}
	for _, want := range []string{"steps.select.outputs.mode != 'all'", "./internal/featurecheck/", "TestTheRealTreeShowsEveryFeature"} {
		if !strings.Contains(body, want) {
			t.Errorf("the feature checklist step in ci.yml lost %q", want)
		}
	}
}
