package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

func TestViewingAnEmptyFileCountsAsReadingIt(t *testing.T) {
	dir := t.TempDir()
	if _, err := config.Load(dir, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	f := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !getLastReadTime(f).IsZero() {
		t.Fatal("the file counts as read before anyone viewed it")
	}
	input, _ := json.Marshal(map[string]string{"file_path": f})
	resp, err := NewViewTool(nil).Run(context.Background(), ToolCall{Name: ViewToolName, Input: string(input)})
	if err != nil || resp.IsError {
		t.Fatalf("view: err=%v resp=%+v", err, resp)
	}
	if getLastReadTime(f).IsZero() {
		t.Fatal("viewing a 0-byte file was not recorded, so write and edit refuse it for ever")
	}
}

func TestAReadCountsForEverySpellingOfTheSameFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "Sub", "Hello.txt")
	recordFileRead(f)
	if getLastReadTime(filepath.Dir(f) + string(filepath.Separator) + "." + string(filepath.Separator) + "Hello.txt").IsZero() {
		t.Error("a path with a dot in it is the same file")
	}
	other := getLastReadTime(strings.ToLower(f))
	if runtime.GOOS == "windows" && other.IsZero() {
		t.Error("Windows: the same path in other letter case is the same file")
	}
	if runtime.GOOS != "windows" && !other.IsZero() {
		t.Error("only Windows ignores letter case")
	}
}
