// Package lint holds repository checks that run as ordinary tests.
package lint

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A discarded value (`_ = f()` or `x, _ := f()`) hides an error. The 145 that
// existed when this check was added are listed in discarded_errors_baseline.txt
// (reviewed, G7.3). A NEW one is refused unless a `//` comment on the same line
// or the line above says why ignoring it is safe. Handle the error or log it
// instead where it matters.
var discarded = regexp.MustCompile(`(^\s*_ = |, _ :?= |^\s*_, _ = )`)

var roots = []string{"internal/tui", "internal/llm/agent", "internal/llm/provider"}

func TestNoNewDiscardedErrorsWithoutAComment(t *testing.T) {
	base := map[string]int{}
	raw, err := os.ReadFile("discarded_errors_baseline.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if l != "" {
			base[l]++
		}
	}
	for _, root := range roots {
		_ = filepath.WalkDir(filepath.Join("..", "..", root), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			data, rerr := os.ReadFile(p)
			if rerr != nil {
				t.Errorf("read %s: %v", p, rerr)
				return nil
			}
			rel := strings.TrimPrefix(filepath.ToSlash(p), "../../")
			lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
			for i, l := range lines {
				if !discarded.MatchString(l) {
					continue
				}
				key := rel + "\t" + strings.TrimSpace(l)
				if base[key] > 0 {
					base[key]--
					continue
				}
				if strings.Contains(l, "//") || (i > 0 && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "//")) {
					continue
				}
				t.Errorf("%s:%d discards a value with no comment: handle or log the error, or say why it is safe (%s)", rel, i+1, strings.TrimSpace(l))
			}
			return nil
		})
	}
}
