package prompt

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Plan G2.5: no shipped prompt opens with a persona ("you are a ..."). It
// costs tokens and tells a model nothing it can act on.
func TestNoPersonaOpenersInShippedPrompts(t *testing.T) {
	persona := regexp.MustCompile("(?im)(^|[\"`])[ \t]*you are (a|an) ")
	for _, root := range []string{filepath.Join("..", ".."), filepath.Join("..", "..", "..", "system-prompts", "current")} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			ext := filepath.Ext(path)
			if (ext != ".go" && ext != ".txt" && ext != ".md") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if m := persona.FindIndex(body); m != nil {
				line := 1 + strings.Count(string(body[:m[0]]), "\n")
				t.Errorf("%s:%d opens with a persona: %q", path, line, body[m[0]:min(m[1]+40, len(body))])
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
