package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTreeViewListsTheFilesDirectlyInTheRoot(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"b.txt", "a.txt", ".hidden", "c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "tree\n(3 file(s) sit directly in X, not listed here.)\n"
	got := appendDirectRootFiles(body, dir, 2, false)
	if !strings.Contains(got, "  a.txt\n  b.txt\n") || strings.Contains(got, "c.txt") {
		t.Errorf("want a.txt and b.txt only, cut at the limit:\n%s", got)
	}
	if !strings.Contains(got, "and 1 more direct file(s)") {
		t.Errorf("the cut must be said:\n%s", got)
	}
	if strings.Contains(got, ".hidden") || strings.Contains(got, "sub") {
		t.Errorf("hidden files and folders must not be listed:\n%s", got)
	}
	if !strings.Contains(appendDirectRootFiles(body, dir, 0, true), ".hidden") {
		t.Error("hidden files must show when asked for")
	}
	if appendDirectRootFiles(body, filepath.Join(dir, "none"), 5, false) != body {
		t.Error("an unreadable root must leave the body as it was")
	}
}
