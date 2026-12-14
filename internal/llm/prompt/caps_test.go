package prompt

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Plan G2.5: text the model receives states a fact once, plainly. Shouting
// imperatives and threats add tokens, not compliance, with current models.
var capsImperative = regexp.MustCompile(`\b(IMPORTANT|CRITICAL|MUST|NEVER|ALWAYS|DO NOT|WARNING|REMEMBER|EXACTLY|ONLY)\b`)

func TestNoCapsImperativesInModelFacingText(t *testing.T) {
	root := filepath.Join("..", "..")
	var checked int
	check := func(where, text string) {
		checked++
		if m := capsImperative.FindStringIndex(text); m != nil {
			t.Errorf("%s: shouting imperative %q in model-facing text: write it in plain words", where, text[m[0]:m[1]])
		}
	}
	// Go string literals in the packages that build what the model reads.
	for _, dir := range []string{"llm/prompt", "llm/tools", "llm/agent"} {
		fset := token.NewFileSet()
		_ = filepath.WalkDir(filepath.Join(root, filepath.FromSlash(dir)), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, perr := parser.ParseFile(fset, path, nil, 0) // comments dropped
			if perr != nil {
				t.Errorf("%s: %v", path, perr)
				return nil
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, uerr := strconv.Unquote(lit.Value); uerr == nil {
						check(fset.Position(lit.Pos()).String(), s)
					}
				}
				return true
			})
			return nil
		})
	}
	// Prompt text files, and the published copies.
	for _, glob := range []string{
		filepath.Join(".", "*.txt"),
		filepath.Join("..", "..", "..", "system-prompts", "current", "*"),
	} {
		files, _ := filepath.Glob(glob)
		for _, p := range files {
			if b, err := os.ReadFile(p); err == nil {
				check(p, string(b))
			}
		}
	}
	if checked < 100 {
		t.Fatalf("scanned only %d texts: the scan is not reaching the code", checked)
	}
}
