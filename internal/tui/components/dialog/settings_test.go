package dialog

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/opencode-ai/opencode/internal/config"
)

// G4.8: one total, names in full, and no two on/off settings reading the same.
func TestSettingsShowOneTotalAndWholeNames(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatal(err)
	}
	m := NewSettingsDialogCmp()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 30})

	view := m.View()
	total := len(config.Settings)
	for _, want := range []string{
		fmt.Sprintf("of %d differ", total),
		fmt.Sprintf("of %d)", total),
	} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}

	m.Update(tea.WindowSizeMsg{Width: 200, Height: 200})
	view = m.View()
	for _, s := range config.Settings {
		if !strings.Contains(view, s.Name) {
			t.Errorf("name cut short: %q", s.Name)
		}
	}
}

func TestEveryOnOffSettingHasItsOwnText(t *testing.T) {
	seen := map[string]string{}
	for _, s := range config.Settings {
		if s.Kind != config.KindBool {
			continue
		}
		for _, text := range []string{s.WhenOn, s.WhenOff} {
			if other, dup := seen[text]; dup {
				t.Errorf("%s and %s share the text %q", other, s.ID, text)
			}
			seen[text] = s.ID
		}
	}
}
