//go:build !windows

package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// The old os.WriteFile truncated the target in place; on Linux that fails with
// "text file busy" when the binary runs. Rename must leave the old inode alone
// and swap the name, and must not leave temp files behind.
func TestWriteBinaryAtomicReplacesWithoutTouchingOldFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "gorilla-opencode")
	if err := os.WriteFile(p, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	old, err := os.Open(p) // stands in for the running copy
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	if err := writeBinaryAtomic(p, []byte("new")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "new" {
		t.Fatalf("path holds %q, want new", got)
	}
	b := make([]byte, 3)
	old.Read(b)
	if string(b) != "old" {
		t.Fatalf("open old copy changed to %q", b)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o755 {
		t.Fatalf("mode %v, want 0755", fi.Mode().Perm())
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Fatalf("leftover files: %v", ents)
	}
}
