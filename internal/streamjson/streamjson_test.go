package streamjson

import (
	"bufio"
	"bytes"
	"encoding/json"
	"testing"
)

func TestFakeRunIsValidJSONAndEndsWithDone(t *testing.T) {
	var buf bytes.Buffer
	SetActive(New(&buf))
	defer SetActive(nil)
	Emit("text", map[string]any{"text": "hello"})
	Emit("tool_start", map[string]any{"tool": "bash", "id": "1"})
	Emit("tool_end", map[string]any{"tool": "bash", "id": "1", "exit_code": 2})
	Emit("cost", map[string]any{"usd": 0.01})
	Emit("done", map[string]any{"ok": true})
	var last map[string]any
	n := 0
	sc := bufio.NewScanner(&buf)
	for sc.Scan() {
		last = nil
		if err := json.Unmarshal(sc.Bytes(), &last); err != nil {
			t.Fatalf("line %d is not JSON: %q", n, sc.Text())
		}
		if last["type"] == nil || last["ts"] == nil {
			t.Fatalf("line %d lacks type or ts", n)
		}
		n++
	}
	if n != 5 || last["type"] != "done" {
		t.Fatalf("got %d lines, last %v; want 5 ending in done", n, last["type"])
	}
}

func TestNoStreamIsSilent(t *testing.T) {
	SetActive(nil)
	Emit("text", nil) // must not panic
	if Active() {
		t.Fatal("no stream was set")
	}
}
