package tui

import (
	"context"
	"strings"
	"testing"
)

// G6.3: /fieldkit alone explains itself and shows how to search.
func TestFieldkitHomePage(t *testing.T) {
	p := fieldkitPage(context.Background(), "")
	var text []string
	for _, l := range p.Lines {
		text = append(text, l.Text)
	}
	got := strings.Join(text, "\n")
	for _, want := range []string{"needs no model", "Installed:", "/fieldkit run TOOL"} {
		if !strings.Contains(got, want) {
			t.Errorf("page lacks %q:\n%s", want, got)
		}
	}
}
