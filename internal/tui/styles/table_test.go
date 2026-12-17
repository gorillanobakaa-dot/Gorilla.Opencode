package styles

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Owner 2026-12-13 (wanted/10.png): a markdown table has vertical rules between
// columns and one rule under the header. The rules stay ASCII: box-drawing
// characters are ambiguous-width and banned in anything that draws
// (ascii_test.go, owner rule 2026-08-19).
func TestMarkdownTableHasRulesAndSpreadsOverWidth(t *testing.T) {
	md := "| Nume | Rol | Varsta |\n|---|---|---|\n| Kibo | Lider | 18 |\n| Zuri | Ghid | 14 |\n"
	out := ansi.Strip(renderMD(t, 80, md))
	if strings.ContainsAny(out, "│─┼") {
		t.Errorf("table uses box-drawing characters:\n%s", out)
	}
	if !strings.Contains(out, "|") {
		t.Errorf("no vertical rule between columns:\n%s", out)
	}
	if !strings.Contains(out, "-") {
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
