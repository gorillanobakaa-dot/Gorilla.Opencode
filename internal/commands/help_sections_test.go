package commands

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEveryKeyBindingHasHelpText enforces Stage B1.1:
//   1. Every key.NewBinding in the core TUI files (tui.go, page/chat.go,
//      components/chat/editor.go, components/chat/list.go) must declare
//      key.WithHelp(...) so no shortcut is undocumented.
//   2. Every binding's help key must appear in commands.Keys so /help's "Keys"
//      group stays in sync with the real bindings.
func TestEveryKeyBindingHasHelpText(t *testing.T) {
	files := []string{
		filepath.Join("..", "tui", "tui.go"),
		filepath.Join("..", "tui", "page", "chat.go"),
		filepath.Join("..", "tui", "components", "chat", "editor.go"),
		filepath.Join("..", "tui", "components", "chat", "list.go"),
	}

	documented := map[string]bool{}
	for _, k := range Keys {
		if strings.TrimSpace(k.Label) == "" || strings.TrimSpace(k.Summary) == "" || strings.TrimSpace(k.Detail) == "" {
			t.Errorf("Keys entry %q must have non-empty Label, Summary and Detail", k.Label)
		}
		for _, bk := range k.BindingKeys {
			documented[strings.ToLower(strings.TrimSpace(bk))] = true
		}
	}

	reBinding := regexp.MustCompile(`(?s)key\.NewBinding\((.*?)\)\s*[,}]`)
	reWithHelp := regexp.MustCompile(`key\.WithHelp\(\s*"([^"]+)"\s*,\s*"([^"]+)"\s*\)`)

	found := 0
	for _, rel := range files {
		raw, err := os.ReadFile(rel)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		src := string(raw)
		for _, m := range reBinding.FindAllStringSubmatch(src, -1) {
			found++
			body := m[1]
			hm := reWithHelp.FindStringSubmatch(body)
			if hm == nil {
				t.Errorf("%s: key.NewBinding has no key.WithHelp(key, desc): %s", rel, strings.TrimSpace(body))
				continue
			}
			helpKey := strings.ToLower(strings.TrimSpace(hm[1]))
			helpDesc := strings.TrimSpace(hm[2])
			if helpKey == "" || helpDesc == "" {
				t.Errorf("%s: key.WithHelp has empty key or description: %q / %q", rel, hm[1], hm[2])
				continue
			}
			if !documented[helpKey] {
				t.Errorf("%s: key binding %q (%s) is not listed in commands.Keys (/help Keys group)", rel, hm[1], hm[2])
			}
		}
	}
	if found < 15 {
		t.Fatalf("expected at least 15 core key bindings, parsed only %d", found)
	}
}

// TestEveryAutomaticBehaviorHasHelpLineAndSetting enforces Stage B1.2:
//   1. Every entry in AutomaticBehaviors has non-empty Label, Setting, Summary
//      and Detail.
//   2. Core automatic settings in config.go / extras.go are each named in
//      AutomaticBehaviors so adding an automatic behavior without a /help line
//      fails the test.
func TestEveryAutomaticBehaviorHasHelpLineAndSetting(t *testing.T) {
	if len(AutomaticBehaviors) == 0 {
		t.Fatal("AutomaticBehaviors is empty")
	}
	var allSettings strings.Builder
	for _, b := range AutomaticBehaviors {
		if strings.TrimSpace(b.Label) == "" || strings.TrimSpace(b.Setting) == "" ||
			strings.TrimSpace(b.Summary) == "" || strings.TrimSpace(b.Detail) == "" {
			t.Errorf("AutomaticBehaviors entry %q must have non-empty Label, Setting, Summary and Detail", b.Label)
		}
		allSettings.WriteString(b.Setting)
		allSettings.WriteByte('\n')
	}
	hay := allSettings.String()

	requiredSettings := []string{
		"autoCompact",
		"fullView",
		"alternateScreen",
		"contextPaths",
		"costWarnUSD",
		"extras-reasoning-show",
		"extras-toolcalls-show",
		"extras-timestamps-show",
		"preferredLocalModels",
	}
	for _, s := range requiredSettings {
		if !strings.Contains(hay, s) {
			t.Errorf("automatic behavior setting %q is missing from commands.AutomaticBehaviors (/help 'Happens by itself')", s)
		}
	}
}
