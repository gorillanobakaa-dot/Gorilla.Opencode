package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// P148: a prompt longer than Windows' 32,767-character command line still arrives.
func TestPromptFromStdinAndFile(t *testing.T) {
	long := strings.Repeat("brief line\n", 8000) // 88,000 characters
	got, err := resolvePrompt("-", "", strings.NewReader(long))
	if err != nil || got != long {
		t.Fatalf("stdin: len %d err %v", len(got), err)
	}
	f := filepath.Join(t.TempDir(), "brief.md")
	if err := os.WriteFile(f, []byte("\ufeff"+long), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = resolvePrompt("", f, strings.NewReader(""))
	if err != nil || got != long {
		t.Fatalf("file: len %d err %v", len(got), err)
	}
	if got, _ := resolvePrompt("do it", "", strings.NewReader("")); got != "do it" {
		t.Errorf("a plain -p text must pass through: %q", got)
	}
	if _, err := resolvePrompt("x", f, strings.NewReader("")); err == nil {
		t.Errorf("-p and --prompt-file together must be refused")
	}
	if _, err := resolvePrompt("-", "", strings.NewReader("  \n")); err == nil {
		t.Errorf("an empty prompt must be refused in plain words")
	}
	if _, err := resolvePrompt("", filepath.Join(t.TempDir(), "none"), strings.NewReader("")); err == nil {
		t.Errorf("a missing file must be an error")
	}
}
