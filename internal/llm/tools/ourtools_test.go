package tools

import "testing"

func TestBashReadRedirect(t *testing.T) {
	for _, c := range []struct {
		cmd, want string
	}{
		{"cat README.md", "view"},
		{"Get-Content .\a.txt", "view"},
		{"grep -rn foo src", "find"},
		{"Select-String -Path *.go -Pattern x", "find"},
		{"git log | head -5", ""},
		{"cat a.txt > b.txt", ""},
		{"go build ./...", ""},
		{"", ""},
	} {
		got := bashReadRedirect(c.cmd)
		switch {
		case c.want == "" && got != "":
			t.Errorf("%q: refused, want run: %s", c.cmd, got)
		case c.want != "" && !contains(got, "the "+c.want+" tool"):
			t.Errorf("%q: got %q, want a pointer to %s", c.cmd, got, c.want)
		}
	}
}

func TestGaConvertSkipsNonDocumentsAndMissingBinary(t *testing.T) {
	old := gaBinary
	defer func() { gaBinary = old }()
	gaBinary = func() string { return "" }
	if _, ok := gaConvert(t.Context(), "x.pdf"); ok {
		t.Fatal("converted with no ga installed")
	}
	gaBinary = func() string { t.Fatal("looked up ga for a .go file"); return "" }
	if _, ok := gaConvert(t.Context(), "x.go"); ok {
		t.Fatal("converted a source file")
	}
}
