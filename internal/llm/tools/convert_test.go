package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestConvertSaysWhenGaIsMissing(t *testing.T) {
	old := gaBinary
	gaBinary = func() string { return "" }
	defer func() { gaBinary = old }()
	if _, err := ConvertToMarkdown(context.Background(), "a.pdf"); err == nil || !strings.Contains(err.Error(), "ga") {
		t.Fatalf("want an error naming ga, got %v", err)
	}
}

func TestConvertToolRefusesWebAddresses(t *testing.T) {
	in, err := json.Marshal(map[string]string{"path": "https://example.com/a.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewConvertTool(nil).Run(context.Background(), ToolCall{Name: ConvertToolName, Input: string(in)})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content, "local files") {
		t.Fatalf("want a refusal, got %+v", r)
	}
}

func TestWriteNewFileNeverOverwrites(t *testing.T) {
	p := t.TempDir() + "/a.md"
	if err := WriteNewFile(p, "one"); err != nil {
		t.Fatal(err)
	}
	if err := WriteNewFile(p, "two"); err == nil {
		t.Fatal("overwrote an existing file")
	}
}
