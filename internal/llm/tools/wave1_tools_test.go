package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

func TestFileRecordNormalisesSlashesAndRelativePaths(t *testing.T) {
	tmp := t.TempDir()
	if _, err := config.Load(tmp, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	f := filepath.Join(tmp, "sub", "hello.txt")
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Record read via relative forward-slash path, query via absolute clean path.
	recordFileRead("sub/hello.txt")
	if getLastReadTime(f).IsZero() {
		t.Fatalf("getLastReadTime(%q) missed read recorded as relative forward-slash path", f)
	}
}

func TestEmptyFileViewRecordsReadForSubsequentEdit(t *testing.T) {
	tmp := t.TempDir()
	if _, err := config.Load(tmp, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	f := filepath.Join(tmp, "empty.txt")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	v := NewViewTool(nil)
	resp, err := v.Run(context.Background(), ToolCall{Name: ViewToolName, Input: `{"file_path":"empty.txt"}`})
	if err != nil || resp.IsError {
		t.Fatalf("view on empty file failed: err=%v resp=%+v", err, resp)
	}
	if getLastReadTime(f).IsZero() {
		t.Fatal("viewing a 0-byte file did not recordFileRead")
	}
}

func TestExitCodeMeaningControlsBashErrorClassification(t *testing.T) {
	if _, ok := ExitCodeMeaning("python -c 'import sys; sys.exit(2)'", 2); ok {
		t.Fatal("non-zero python exit must be classified as error (ok=false)")
	}
	if _, ok := ExitCodeMeaning("diff a.txt b.txt", 1); !ok {
		t.Fatal("diff exit 1 (files differ) must remain informational (ok=true)")
	}
}
