// Package sitrep builds the status report of a session from what was
// recorded, not from what the model says it did (F20, F24, F25).
//
// A small model asked "sitrep" invents: it reports work it never did and
// builds it never ran. Everything here is read from the stored tool calls and
// their results, so the report cannot say more than the record does:
//
//   - STATUS is SUCCESS only when the last tool result is a success. With no
//     tool record at all it is INCOMPLETE, never SUCCESS.
//   - A file that was written is listed as written. It is never reported as
//     built; the build line comes only from a build or test command's result.
//   - A test that was attempted and failed is reported as failed.
//
// The package is pure: no clock, no filesystem, no model.
package sitrep

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

// Status is the standard report status (F25).
type Status string

const (
	Success    Status = "SUCCESS"
	Failed     Status = "FAILED"
	Blocked    Status = "BLOCKED"
	Incomplete Status = "INCOMPLETE"
)

// Env is what the harness knows outside the message record.
type Env struct {
	OS             string
	Shell          string
	Roots          []string // first is the project root
	Trusted        []string
	PermissionMode string
	Model          string // when empty, the model of the last assistant message
}

// Step is one tool call with its result, in order.
type Step struct {
	ID      string
	Tool    string
	Summary string // the command, path or pattern the call named
	Result  string // tools.ResultStatus: ok, ERROR, exit N, STOPPED
	Line    string // the first line of the result, for evidence
	Blocked bool
	Done    bool // a result was recorded
}

// Report is the structured form; Lines renders it.
type Report struct {
	Env         Env
	Objective   string
	Steps       []Step
	Status      Status
	LastSuccess *Step
	LastFailure *Step
	Written     []string
	Build       string
}

var buildWords = []string{"build", "cargo check", "cargo test", "go test", "go vet", "project test", "emerge", "pytest", "npm test", "make", "cmake", "tsc", "dotnet test"}

// Build reads the messages of one session.
func Build(env Env, msgs []message.Message) Report {
	r := Report{Env: env}
	byID := map[string]int{}
	for _, m := range msgs {
		switch m.Role {
		case message.User:
			if t := strings.TrimSpace(m.Content().String()); t != "" {
				r.Objective = t
			}
		case message.Assistant:
			if r.Env.Model == "" && m.Model != "" {
				r.Env.Model = string(m.Model)
			}
			for _, tc := range m.ToolCalls() {
				byID[tc.ID] = len(r.Steps)
				r.Steps = append(r.Steps, Step{ID: tc.ID, Tool: tc.Name, Summary: summarize(tc.Name, tc.Input)})
			}
		case message.Tool:
			for _, tr := range m.ToolResults() {
				i, ok := byID[tr.ToolCallID]
				if !ok {
					continue
				}
				s := &r.Steps[i]
				s.Done = true
				s.Result = tools.ResultStatus(s.Tool, tr.Content, tr.IsError)
				s.Line = firstLine(tr.Content)
				s.Blocked = s.Result != "ok" && isBlocked(tr.Content)
			}
		}
	}
	for i := range r.Steps {
		s := &r.Steps[i]
		if !s.Done {
			continue
		}
		if s.Result == "ok" && !s.Blocked {
			r.LastSuccess = s
			if (s.Tool == "write" || s.Tool == "edit") && s.Summary != "" {
				r.Written = appendOnce(r.Written, s.Summary)
			}
		} else {
			r.LastFailure = s
		}
		if isBuild(s) {
			r.Build = buildLine(s)
		}
	}
	r.Status = status(r.Steps)
	return r
}

func status(steps []Step) Status {
	if len(steps) == 0 {
		return Incomplete
	}
	last := steps[len(steps)-1]
	switch {
	case !last.Done:
		return Incomplete
	case last.Blocked:
		return Blocked
	case last.Result != "ok":
		return Failed
	}
	return Success
}

func isBlocked(content string) bool {
	low := strings.ToLower(content)
	return strings.Contains(low, "was not run") || strings.Contains(low, "tool was not run") ||
		strings.Contains(low, "permission denied") || strings.Contains(low, "denied by the person") ||
		strings.Contains(low, "blocked")
}

func isBuild(s *Step) bool {
	if s.Tool != tools.BashToolName && s.Tool != tools.PowerShellToolName {
		return false
	}
	return IsBuildCommand(s.Summary)
}

// IsBuildCommand reports whether a shell command builds or tests something.
func IsBuildCommand(command string) bool {
	low := strings.ToLower(command)
	for _, w := range buildWords {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

func buildLine(s *Step) string {
	switch {
	case s.Blocked:
		return "blocked, not run: " + s.Summary
	case s.Result == "ok":
		return "last build or test passed: " + s.Summary
	}
	return "last build or test FAILED (" + s.Result + "): " + s.Summary
}

func summarize(tool, input string) string {
	var args map[string]any
	if json.Unmarshal([]byte(input), &args) != nil {
		return clip(strings.TrimSpace(input), 100)
	}
	for _, k := range []string{"command", "file_path", "path", "pattern", "url", "query"} {
		if v, ok := args[k].(string); ok && v != "" {
			return clip(v, 100)
		}
	}
	return ""
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return clip(l, 100)
		}
	}
	return ""
}

func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "..."
	}
	return s
}

func appendOnce(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// Lines renders the report in the standard format: the F25 fields first, then
// what the record adds, then the environment.
func (r Report) Lines() []string {
	var out []string
	add := func(f string, a ...any) { out = append(out, fmt.Sprintf(f, a...)) }

	objective := clip(r.Objective, 100)
	if objective == "" {
		objective = "none recorded"
	}
	add("OBJECTIVE: %s", objective)
	if n := len(r.Steps); n == 0 {
		add("ACTION: none recorded")
		add("TOOL: none")
		add("RESULT: no tool call is recorded in this session")
	} else {
		last := r.Steps[n-1]
		add("ACTION: %s", orNone(last.Summary))
		add("TOOL: %s", last.Tool)
		switch {
		case !last.Done:
			add("RESULT: no result recorded yet")
		default:
			add("RESULT: %s", last.Result)
		}
	}
	add("STATUS: %s", r.Status)
	if n := len(r.Steps); n > 0 && r.Steps[n-1].Done {
		l := r.Steps[n-1]
		add("EVIDENCE: call %s: %s", l.ID, orNone(l.Line))
	} else {
		add("EVIDENCE: none")
	}
	add("NEXT ACTION: %s", r.next())

	add("LAST SUCCESS: %s", describe(r.LastSuccess))
	add("LAST FAILURE: %s", describe(r.LastFailure))
	if len(r.Written) == 0 {
		add("FILES WRITTEN: none recorded")
	} else {
		add("FILES WRITTEN: %s (written is not built)", strings.Join(r.Written, ", "))
	}
	if r.Build == "" {
		add("BUILD: none attempted in this session")
	} else {
		add("BUILD: %s", r.Build)
	}
	add("STEPS RECORDED: %d", len(r.Steps))

	if r.Env.Model != "" {
		add("MODEL: %s", r.Env.Model)
	}
	if r.Env.OS != "" {
		add("OS: %s", r.Env.OS)
	}
	if r.Env.Shell != "" {
		add("SHELL: %s", r.Env.Shell)
	}
	if len(r.Env.Roots) > 0 {
		add("PROJECT ROOT: %s", r.Env.Roots[0])
		if len(r.Env.Roots) > 1 {
			add("OTHER FOLDERS: %s", strings.Join(r.Env.Roots[1:], ", "))
		}
	}
	if len(r.Env.Trusted) > 0 {
		add("TRUSTED FOLDERS: %s", strings.Join(r.Env.Trusted, ", "))
	}
	if r.Env.PermissionMode != "" {
		add("PERMISSION MODE: %s", r.Env.PermissionMode)
	}
	return out
}

func (r Report) next() string {
	switch r.Status {
	case Failed:
		return "fix the cause in EVIDENCE; do not repeat the same call"
	case Blocked:
		return "do not retry; use the command or sentence the refusal gave, or ask the person"
	case Incomplete:
		return "run the next step and read its result"
	}
	return "continue with the task, or report"
}

func describe(s *Step) string {
	if s == nil {
		return "none recorded"
	}
	return fmt.Sprintf("%s %s (call %s)", s.Tool, orNone(s.Summary), s.ID)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
