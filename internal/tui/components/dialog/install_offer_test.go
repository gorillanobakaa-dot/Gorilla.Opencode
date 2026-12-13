package dialog

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/opencode-ai/opencode/internal/arsenal"
)

// G6.2: only a deliberate y installs; typed-ahead keys do nothing.
func TestInstallOfferKeys(t *testing.T) {
	t0 := time.Unix(100, 0)
	d := OpenInstallOffer(arsenal.Offer{ID: "ocr", Title: "OCR", Commands: []string{"apt install tesseract-ocr"}}, t0)
	key := func(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }
	if _, install, closed := d.Key(key('y'), t0.Add(200*time.Millisecond)); install || closed {
		t.Error("a key typed before the question could be read answered it")
	}
	if _, install, closed := d.Key(key('y'), t0.Add(2*time.Second)); !install || !closed {
		t.Error("y did not install")
	}
	if _, install, closed := d.Key(key('n'), t0.Add(2*time.Second)); install || !closed {
		t.Error("n must close without installing")
	}
	view := d.View(80)
	for _, want := range []string{"apt install tesseract-ocr", "[y]", "[n]", "never"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}
}
