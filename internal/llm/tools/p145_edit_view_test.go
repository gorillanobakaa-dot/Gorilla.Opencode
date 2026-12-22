package tools

// P145: view offset is 1-based and skips nothing; edit never writes then errors.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/history"
)

type fakeFiles struct{ history.Service }

func (fakeFiles) Create(ctx context.Context, s, p, c string) (history.File, error) {
	return history.File{}, nil
}
func (fakeFiles) CreateVersion(ctx context.Context, s, p, c string) (history.File, error) {
	return history.File{}, nil
}
func (fakeFiles) GetByPathAndSession(ctx context.Context, p, s string) (history.File, error) {
	return history.File{}, errors.New("none")
}

func runEdit(t *testing.T, path, old, nw string) ToolResponse {
	t.Helper()
	ctx := context.WithValue(context.Background(), SessionIDContextKey, "s1")
	ctx = context.WithValue(ctx, MessageIDContextKey, "m1")
	r, err := NewEditTool(nil, &recordingPermissions{grant: true}, fakeFiles{}).Run(ctx, ToolCall{
		Input: viewInput(t, path, "old_string", old, "new_string", nw)})
	if err != nil {
		t.Fatalf("edit transport error: %v", err)
	}
	return r
}

func TestViewOffsetOneStartsAtLineOne(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(p, []byte("first\nsecond\nthird\n"), 0o644)
	for _, off := range []int{0, 1} {
		r := viewOf(t, viewInput(t, p, "offset", off))
		if !strings.Contains(r.Content, "     1|first") {
			t.Errorf("offset %d lost line 1: %q", off, r.Content)
		}
	}
	r := viewOf(t, viewInput(t, p, "offset", 2))
	if !strings.Contains(r.Content, "     2|second") || strings.Contains(r.Content, "|first") {
		t.Errorf("offset 2 must start at line 2: %q", r.Content)
	}
	r = viewOf(t, viewInput(t, p, "offset", 3, "limit", 1))
	if !strings.Contains(r.Content, "     3|third") {
		t.Errorf("offset 3 must show line 3: %q", r.Content)
	}
}

func TestEditEmptyOldStringCreatesFileAndSucceeds(t *testing.T) {
	p := filepath.Join(t.TempDir(), "new.md")
	r := runEdit(t, p, "", "hello\n")
	if r.IsError {
		t.Fatalf("creating a file answered an error: %s", r.Content)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "hello\n" {
		t.Errorf("file content %q", b)
	}
}

func TestEditMultipleMatchesWritesNothing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "m.txt")
	os.WriteFile(p, []byte("x\nx\n"), 0o644)
	recordFileRead(p)
	r := runEdit(t, p, "x", "y")
	if !r.IsError || !strings.Contains(r.Content, "multiple times") {
		t.Fatalf("want multiple-times error, got %q", r.Content)
	}
	if b, _ := os.ReadFile(p); string(b) != "x\nx\n" {
		t.Errorf("file changed on error: %q", b)
	}
}

func TestEditAddsNoTrailingNewlines(t *testing.T) {
	p := filepath.Join(t.TempDir(), "l.md")
	os.WriteFile(p, []byte("a\nb"), 0o644)
	recordFileRead(p)
	r := runEdit(t, p, "b", "b\nc")
	if r.IsError {
		t.Fatal(r.Content)
	}
	if b, _ := os.ReadFile(p); string(b) != "a\nb\nc" {
		t.Errorf("got %q", b)
	}
}

func TestEditDeleteContentDoesNotFallThrough(t *testing.T) {
	p := filepath.Join(t.TempDir(), "d.txt")
	os.WriteFile(p, []byte("keep\ndrop\n"), 0o644)
	recordFileRead(p)
	r := runEdit(t, p, "drop\n", "")
	if r.IsError {
		t.Fatalf("delete answered an error: %s", r.Content)
	}
	if b, _ := os.ReadFile(p); string(b) != "keep\n" {
		t.Errorf("got %q", b)
	}
}
