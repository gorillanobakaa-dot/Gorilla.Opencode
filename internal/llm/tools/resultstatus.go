package tools

import "regexp"

// bashExitTailRe matches the exit line bash appends at the very end of a
// result, with at most the one meaning line ExitCodeMeaning adds after it.
// Anchored to the end so output that merely contains those words is not read
// as a failure.
var bashExitTailRe = regexp.MustCompile(`(?:^|\n)Exit code ([1-9]\d*)\r?(?:\n[^\n]*)?\s*$`)

var bashAbortedTailRe = regexp.MustCompile(`(?:^|\n)Command was aborted before completion\s*$`)

// ResultStatus is the short label shown beside a tool result.
//
// GORILLA FIX (2026-11-30): a non-zero exit is deliberately not a tool error
// (grep exits 1 for "no match"), so a label read from IsError alone printed
// "(ok)" beside a command that had failed.
func ResultStatus(name, content string, isError bool) string {
	if isError {
		return "ERROR"
	}
	if name == BashToolName {
		if bashAbortedTailRe.MatchString(content) {
			return "STOPPED"
		}
		if m := bashExitTailRe.FindStringSubmatch(content); m != nil {
			return "exit " + m[1]
		}
	}
	return "ok"
}
