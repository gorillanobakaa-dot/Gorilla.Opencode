package styles

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Owner 2026-12-13 (wanted/10.png): a markdown table has vertical rules between
// columns, one rule under the header, and fills the width. It was narrow ASCII
// ("|" and "---+---").
func TestMarkdownTableHasRulesAndSpreadsOverWidth(t *testing.T) {
	md := "| Nume | Rol | Varsta |\n|---|---|---|\n| Kibo | Lider | 18 |\n| Zuri | Ghid | 14 |\n"
	out := ansi.Strip(renderMD(t, 80, md))
	if strings.Contains(out, "|") || strings.Contains(out, "+") || strings.Contains(out, "---") {
		t.Errorf("table still ASCII:\n%s", out)
	}
	if !strings.Contains(out, "│") {
		t.Errorf("no vertical rule between columns:\n%s", out)
	}
	if !strings.Contains(out, "─") {
		t.Errorf("no rule under the header:\n%s", out)
	}
}

func renderMD(t *testing.T, width int, md string) string {
	t.Helper()
	out, err := GetMarkdownRenderer(width).Render(md)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
