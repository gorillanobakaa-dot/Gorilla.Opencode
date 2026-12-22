package checkpoint

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

func newStore(t *testing.T) *Store {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func read(t *testing.T, p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRewindEditEditThenBackToFirstContent(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	f := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(f, []byte("zero"), 0o644)
	s.Save(ctx, "s", "m1", f)
	os.WriteFile(f, []byte("one"), 0o644)
	s.Save(ctx, "s", "m2", f)
	os.WriteFile(f, []byte("two"), 0o644)
	// rewind 2: back to the content before step 2 ("one")
	if _, err := s.Rewind(ctx, "s", 2); err != nil || read(t, f) != "one" {
		t.Fatalf("rewind 2: %v %q", err, read(t, f))
	}
	// rewind 1: back to the first content
	ch, err := s.Rewind(ctx, "s", 1)
	if err != nil || read(t, f) != "zero" || len(ch) != 1 {
		t.Fatalf("rewind 1: %v %q %v", err, read(t, f), ch)
	}
}

func TestRewindRemovesFileTheAgentCreated(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	f := filepath.Join(t.TempDir(), "new.txt")
	s.Save(ctx, "s", "m1", f) // does not exist yet
	os.WriteFile(f, []byte("made"), 0o644)
	ch, err := s.Rewind(ctx, "s", 1)
	if err != nil || len(ch) != 1 || !ch[0].Removed {
		t.Fatalf("%v %v", err, ch)
	}
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatal("file must be removed")
	}
	if !strings.Contains(PlainResult(1, ch), "removed") {
		t.Fatal("plain words missing")
	}
}

func TestOldestDroppedFirstUnderCap(t *testing.T) {
	s := newStore(t)
	s.maxSession = 10
	ctx := context.Background()
	d := t.TempDir()
	for i, name := range []string{"a", "b", "c"} {
		f := filepath.Join(d, name)
		os.WriteFile(f, []byte("123456"), 0o644)
		s.Save(ctx, "s", "m"+string(rune('1'+i)), f)
	}
	steps, _ := s.Steps(ctx, "s")
	if len(steps) != 1 || filepath.Base(steps[0].Files[0]) != "c" {
		t.Fatalf("only the newest should be kept: %v", steps)
	}
}
