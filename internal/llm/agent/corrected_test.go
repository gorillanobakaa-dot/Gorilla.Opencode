package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

const routed = HookRefusedPrefix + " (Fieldkit hard lines): TOOL ROUTER: search with fieldkit (find). Copy this:\n" +
	"  python -m fieldkit size find C:/work --name x.rs The bash tool was NOT run."

func TestTheCorrectionIsReadFromTheRefusal(t *testing.T) {
	if got := correctionIn(routed); got != "python -m fieldkit size find C:/work --name x.rs" {
		t.Fatalf("correction %q", got)
	}
	for name, refusal := range map[string]string{
		"a hard line":    strings.Replace(routed, "TOOL ROUTER:", "HARD LINE:", 1),
		"words only":     HookRefusedPrefix + ": TOOL ROUTER: no equivalent. Do this: ask the person.",
		"a chain":        strings.Replace(routed, "--name x.rs", "--name x.rs; del y", 1),
		"a substitution": strings.Replace(routed, "x.rs", "$(whoami)", 1),
		"two commands":   routed + "\nCopy this:\n  git status",
	} {
		if got := correctionIn(refusal); got != "" {
			t.Errorf("%s gave %q", name, got)
		}
	}
}

func TestOnlyALookOrTheGuardedCommandIsSafe(t *testing.T) {
	for _, c := range []struct {
		refused, correction string
		want                bool
	}{
		{"find . -name x", "python -m fieldkit size find . --name x", true},
		{"find . -name x", "fieldkit size find . --name x", true},
		{"git  status", "git status", true},
		{"cargo check", "python -m fieldkit guard -- cargo check", true},
		{"cargo check", "python -m fieldkit guard -- cargo publish", false},
		{"rm x", "python -m fieldkit size recycle x", false},
		{"git push", "python -m fieldkit ship push", false},
		{"x", "python -m fieldkit", false},
		{"x", "python evil.py size find", false},
	} {
		if got := correctionIsSafe(c.refused, c.correction); got != c.want {
			t.Errorf("%q -> %q: %v, want %v", c.refused, c.correction, got, c.want)
		}
	}
}

// fakeShell stands in for the bash tool: it records what it was told to run.
type fakeShell struct {
	covered bool
	ran     []string
}

func (f *fakeShell) Info() tools.ToolInfo { return tools.ToolInfo{Name: "bash"} }
func (f *fakeShell) Run(_ context.Context, c tools.ToolCall) (tools.ToolResponse, error) {
	var in map[string]any
	_ = json.Unmarshal([]byte(c.Input), &in)
	f.ran = append(f.ran, in["command"].(string)+"|"+in["workdir"].(string))
	return tools.NewTextResponse("found it"), nil
}
func (f *fakeShell) RunsWithoutAsking(string, string) bool { return f.covered }

func TestTheCorrectedCommandRunsOnlyWhenNobodyWouldBeAsked(t *testing.T) {
	a, _ := hardlinesAgent(t, config.AgentCoder)
	t.Setenv("GORILLA_HARDLINES_CMD", standInDeny())
	call := tools.ToolCall{ID: "c", Name: "bash", Input: `{"command":"find . -name x.rs","workdir":"w"}`}

	asks := &fakeShell{}
	if _, ok := a.runCorrection(context.Background(), "s", asks, call, routed); ok || len(asks.ran) != 0 {
		t.Fatalf("ran although the person would have been asked: %v", asks.ran)
	}
	sh := &fakeShell{covered: true}
	res, ok := a.runCorrection(context.Background(), "s", sh, call, routed)
	if !ok || len(sh.ran) != 1 || sh.ran[0] != "python -m fieldkit size find C:/work --name x.rs|w" {
		t.Fatalf("ok %v, ran %v", ok, sh.ran)
	}
	if !strings.HasPrefix(res.Content, CorrectedPrefix+"python -m fieldkit size find") || !strings.HasSuffix(res.Content, "found it") {
		t.Fatalf("result %q", res.Content)
	}
	// The gate looks at the correction too.
	denied := &fakeShell{covered: true}
	if _, ok := a.runCorrection(context.Background(), "s", denied, call, strings.Replace(routed, "x.rs", "a.env", 1)); ok || len(denied.ran) != 0 {
		t.Fatalf("a correction the gate refuses was run: %v", denied.ran)
	}
}

func TestTheReportIsAttachedToALoopStop(t *testing.T) {
	a, m := newLoopAgent(t, config.AgentCoder, &scriptedProvider{})
	if _, err := m.Create(context.Background(), "s", message.CreateMessageParams{
		Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "build the window"}}}); err != nil {
		t.Fatal(err)
	}
	var err error = &StuckError{Reason: "round in circles", Report: a.stopReport("s")}
	var stuck *StuckError
	if !errors.As(err, &stuck) || !strings.Contains(stuck.Report, "OBJECTIVE: build the window") || !strings.Contains(stuck.Report, "STATUS: ") {
		t.Fatalf("report %q", stuck.Report)
	}
	if err.Error() != "round in circles" {
		t.Fatalf("the status line must stay one sentence, got %q", err.Error())
	}
}
