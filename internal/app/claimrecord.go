package app

// GORILLA OVERRIDE (2026-12-06): what the session record can say about a claim.
// The words are read in claimguard.go and claimpassed.go; this file holds the
// calls, and which call could have done which claimed action.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/sitrep"
)

// readOnlyTools only look. One that succeeded cannot have deleted, written,
// installed, built or tested anything. A tool not listed here (the shell, files,
// agent, an MCP tool) may have, and the check then stays silent.
var readOnlyTools = map[string]bool{
	tools.ViewToolName: true, "ls": true, "glob": true, "grep": true, // the last three: retired tools, in old sessions
	tools.FindToolName: true, tools.ToolSearchToolName: true, tools.UsageToolName: true,
	tools.WebSearchToolName: true, tools.DiagnosticsToolName: true, tools.BinaryInspectToolName: true,
}

// recapRe is a person asking what was done. The answer is then about the
// session, so an earlier turn's call backs it.
var recapRe = regexp.MustCompile(`\b(sitrep|summary|summari[sz]e|recap|status|report|what (did|have) you|what was done|ce ai facut|ce s-a facut|rezumat|raport)\b`)

// ranCall is one recorded call and how it ended.
type ranCall struct {
	call    message.ToolCall
	outcome string
}

func (r ranCall) ok() bool { return r.outcome == "ok" || strings.HasPrefix(r.outcome, "ok, ") }

// command is the shell command of the call, "" for any other tool.
func (r ranCall) command() string {
	if r.call.Name != tools.BashToolName {
		return ""
	}
	var args struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal([]byte(r.call.Input), &args)
	return args.Command
}

// couldBack reports whether this call could have done what is claimed.
func (r ranCall) couldBack(k claimKind) bool {
	if !r.ok() {
		return false
	}
	switch k {
	case kindRun:
		return true // "I ran a search" is backed by a search
	case kindCompile, kindTest:
		// Some compilers and test runners are on the read-only list ("go
		// build"), so any command will do. Writing a file will not.
		return !readOnlyTools[r.call.Name] && r.call.Name != tools.WriteToolName && r.call.Name != tools.EditToolName
	}
	if r.call.Name == tools.BashToolName {
		return sitrep.IsBuildCommand(r.command()) || !tools.CommandIsReadOnly(r.command())
	}
	return !readOnlyTools[r.call.Name]
}

func callsOf(msgs []message.Message) []ranCall {
	results := map[string]message.ToolResult{}
	for i := range msgs {
		for _, tr := range msgs[i].ToolResults() {
			results[tr.ToolCallID] = tr
		}
	}
	var out []ranCall
	for i := range msgs {
		for _, tc := range msgs[i].ToolCalls() {
			r := ranCall{call: tc, outcome: "no result recorded"}
			if tr, ok := results[tc.ID]; ok {
				r.outcome = outcomeForCall(tc, tr)
			}
			out = append(out, r)
		}
	}
	return out
}

func anyBacks(calls []ranCall, k claimKind) bool {
	for _, c := range calls {
		if c.couldBack(k) {
			return true
		}
	}
	return false
}

// ClaimWarning is ClaimWarningIn for a turn that is the whole session.
func ClaimWarning(turn []message.Message) string { return ClaimWarningIn(nil, turn) }

// ClaimWarningIn reads one turn and returns the warning line, or "" when there
// is nothing to flag. earlier is the session before the turn. The text checked is
// everything the model wrote in the turn; the calls are judged by the receipt's
// outcome rule.
func ClaimWarningIn(earlier, turn []message.Message) string {
	var text strings.Builder
	for i := range turn {
		if turn[i].Role == message.Assistant {
			text.WriteString(turn[i].Content().String())
			text.WriteString("\n")
		}
	}
	claims := findClaims(text.String())
	passed := claimsPassed(text.String())
	if len(claims) == 0 && !passed {
		return ""
	}

	asked := ""
	for i := len(earlier) - 1; i >= 0; i-- {
		if earlier[i].Role == message.User {
			asked = earlier[i].Content().String()
			break
		}
	}
	recap := recapRe.MatchString(foldClaimText(asked))

	calls := callsOf(turn)
	succeeded := 0
	for _, c := range calls {
		if c.ok() {
			succeeded++
		}
	}
	session := append(callsOf(earlier), calls...)

	var inTurn, inSession []claimKind
	for _, c := range claims {
		if succeeded > 0 && !c.own {
			continue // "the file was deleted in March", read from a log
		}
		wide := c.kind.session || recap
		switch {
		case wide && !anyBacks(session, c.kind):
			inSession = append(inSession, c.kind)
		case !wide && !anyBacks(calls, c.kind):
			inTurn = append(inTurn, c.kind)
		}
	}

	var out []string
	if said, nothing := joinKinds(inTurn); said != "" {
		switch {
		case len(calls) == 0:
			out = append(out, fmt.Sprintf("The answer says %s, but no tool ran this turn: nothing was %s.", said, nothing))
		case succeeded == 0:
			out = append(out, fmt.Sprintf("The answer says %s, but every tool call this turn failed (%d of %d): no call succeeded, so nothing was %s by this turn.",
				said, len(calls), len(calls), nothing))
		default:
			out = append(out, fmt.Sprintf("The answer says %s, but the calls that succeeded this turn only read: nothing was %s by them.", said, nothing))
		}
	}
	if said, _ := joinKinds(inSession); said != "" {
		out = append(out, fmt.Sprintf("The answer says %s, but no successful tool call in this session could have done that.", said))
	}
	// A person who says the tests passed is the model's source for saying it.
	if passed && !claimsPassed(asked) {
		if w := passedWarning(session); w != "" {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

func joinKinds(kinds []claimKind) (said, nothing string) {
	claims := make([]string, len(kinds))
	pasts := make([]string, len(kinds))
	for i, k := range kinds {
		claims[i], pasts[i] = k.claim, k.past
	}
	return strings.Join(claims, " and "), strings.Join(pasts, " or ")
}

// passedWarning is the warning for a "passed" claim, or "" when the record
// agrees or cannot tell. A helper, a review or an MCP tool that succeeded may
// have built or tested something, so it counts as agreeing.
func passedWarning(session []ranCall) string {
	var last *ranCall
	for i := range session {
		c := &session[i]
		if command := c.command(); command != "" {
			if sitrep.IsBuildCommand(command) {
				last = c
			}
		} else if c.couldBack(kindTest) {
			last = c
		}
	}
	switch {
	case last == nil:
		return "The answer says a build or a test passed, but no build or test command is recorded in this session."
	case last.ok():
		return ""
	}
	return fmt.Sprintf("The answer says a build or a test passed, but the last one recorded did not (%s): %s",
		last.outcome, clip(last.command()))
}
