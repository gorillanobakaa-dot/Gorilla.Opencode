package sitrep

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

func user(text string) message.Message {
	return message.Message{ID: "u", Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: text}}}
}

func call(id, tool, input string) message.Message {
	return message.Message{ID: "a" + id, Role: message.Assistant, Model: "local.m1",
		Parts: []message.ContentPart{message.ToolCall{ID: id, Name: tool, Input: input}}}
}

func result(id, tool, content string, isErr bool) message.Message {
	return message.Message{ID: "r" + id, Role: message.Tool,
		Parts: []message.ContentPart{message.ToolResult{ToolCallID: id, Name: tool, Content: content, IsError: isErr}}}
}

func text(r Report) string { return strings.Join(r.Lines(), "\n") }

// F25: no tool record, no SUCCESS.
func TestWithNoToolRecordTheStatusIsIncompleteNeverSuccess(t *testing.T) {
	r := Build(Env{}, []message.Message{user("build the project")})
	if r.Status != Incomplete {
		t.Fatalf("status %s with no tool record", r.Status)
	}
	if got := text(r); !strings.Contains(got, "STATUS: INCOMPLETE") || strings.Contains(got, "STATUS: SUCCESS") {
		t.Errorf("report claims more than the record:\n%s", got)
	}
}

// F25: written files are never reported as built; a failed test is failed.
func TestWrittenIsNotBuiltAndAFailedTestIsFailed(t *testing.T) {
	msgs := []message.Message{
		user("make the crate"),
		call("c1", "write", `{"file_path":"src/main.rs","content":"fn main(){}"}`),
		result("c1", "write", "wrote src/main.rs", false),
		call("c2", "bash", `{"command":"cargo test"}`),
		result("c2", "bash", "error[E0425]: cannot find value\nExit code 101", false),
	}
	r := Build(Env{}, msgs)
	got := text(r)
	for _, want := range []string{
		"STATUS: FAILED", "FILES WRITTEN: src/main.rs (written is not built)",
		"BUILD: last build or test FAILED (exit 101): cargo test", "LAST FAILURE: bash cargo test", "LAST SUCCESS: write src/main.rs",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestOnlyWritesGiveNoBuildLine(t *testing.T) {
	msgs := []message.Message{
		call("c1", "write", `{"file_path":"a.go"}`),
		result("c1", "write", "ok", false),
	}
	r := Build(Env{}, msgs)
	if got := text(r); !strings.Contains(got, "BUILD: none attempted") || !strings.Contains(got, "STATUS: SUCCESS") {
		t.Errorf("a write must not read as a build:\n%s", got)
	}
}

func TestARefusalIsBlockedAndACallWithoutResultIsIncomplete(t *testing.T) {
	b := Build(Env{}, []message.Message{
		call("c1", "bash", `{"command":"git push"}`),
		result("c1", "bash", "Hook refused. The bash tool was NOT run.", true),
	})
	if b.Status != Blocked {
		t.Errorf("status %s, want BLOCKED", b.Status)
	}
	i := Build(Env{}, []message.Message{call("c1", "bash", `{"command":"ls"}`)})
	if i.Status != Incomplete {
		t.Errorf("status %s, want INCOMPLETE for a call with no result", i.Status)
	}
}

func TestTheEnvironmentIsReportedFromWhatTheHarnessKnows(t *testing.T) {
	r := Build(Env{OS: "windows", Shell: "powershell", Roots: []string{"C:/p", "C:/q"}, Trusted: []string{"C:/q"}, PermissionMode: "ask"},
		[]message.Message{call("c1", "view", `{"file_path":"a"}`), result("c1", "view", "x", false)})
	got := text(r)
	for _, want := range []string{"MODEL: local.m1", "OS: windows", "SHELL: powershell", "PROJECT ROOT: C:/p", "OTHER FOLDERS: C:/q", "TRUSTED FOLDERS: C:/q", "PERMISSION MODE: ask"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
