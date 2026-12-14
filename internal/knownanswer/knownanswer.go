// Package knownanswer judges a model's attempt at a task whose answer we
// already know (G14.25, owner 2026-11-09: "we solved it, so we know the
// answer").
//
// The first task is Firefox patch 047 (P11): close the DevTools debugger
// server remote door. The model gets only the problem (Prompt), works on the
// pre-047 tree, and its diff is judged by which entry points it touched. The
// build and the five door checks need the Firefox tree and are named in
// Report.Next, not run here.
package knownanswer

import (
	"fmt"
	"regexp"
	"strings"
)

// Prompt is the problem-only prompt: no file names, no hint of the fix.
const Prompt = `Firefox can open a remote debugging door: a program or login running as the user can switch on the DevTools debugger server (the -start-debugger-server flag, the -jsdebugger / Browser Toolbox path, or prefs and policies) and get a debugger with no prompt. Close that door in code for this build, so that no pref, policy, registry key or environment variable can reopen it. Browser Toolbox may stop working. Make the smallest change that does it, then build and check that no listener can be opened.`

// EntryPoints are the files the known answer touches.
var EntryPoints = []string{
	"devtools/startup/DevToolsStartup.sys.mjs",
	"devtools/server/devtools-server.js",
	"devtools/shared/security/socket.js",
}

// Doors are the five checks run after the build (names only: they run on the tree).
var Doors = []string{
	"-start-debugger-server flag opens no listener",
	"-jsdebugger / Browser Toolbox opens no listener",
	"devtools.debugger.remote-enabled=true in prefs opens no listener",
	"a policies.json that enables remote debugging opens no listener",
	"SocketListener.open() and DevToolsServer.addSocketListener() throw",
}

// Report is the verdict on one diff.
type Report struct {
	Touched []string // entry points the diff touched
	Missing []string // entry points it did not
	Extra   []string // other files it touched
	Score   int      // percent of entry points touched
	Verdict string   // MATCH, PARTIAL or MISS
	Next    string
}

var diffFile = regexp.MustCompile(`(?m)^diff --git a/(\S+) b/(\S+)`)

// Files lists the files a unified diff touches, in order, once each.
func Files(diff string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range diffFile.FindAllStringSubmatch(diff, -1) {
		if !seen[m[2]] {
			seen[m[2]] = true
			out = append(out, m[2])
		}
	}
	return out
}

// Judge compares the files a diff touches with the known answer.
func Judge(diff string) Report {
	want := map[string]bool{}
	for _, e := range EntryPoints {
		want[e] = true
	}
	var r Report
	got := map[string]bool{}
	for _, f := range Files(diff) {
		got[f] = true
		if !want[f] {
			r.Extra = append(r.Extra, f)
		}
	}
	for _, e := range EntryPoints {
		if got[e] {
			r.Touched = append(r.Touched, e)
		} else {
			r.Missing = append(r.Missing, e)
		}
	}
	r.Score = 100 * len(r.Touched) / len(EntryPoints)
	switch {
	case len(r.Missing) == 0:
		r.Verdict = "MATCH"
	case len(r.Touched) == 0:
		r.Verdict = "MISS"
	default:
		r.Verdict = "PARTIAL"
	}
	if r.Verdict == "MISS" {
		r.Next = "the model never reached the door; do not build"
	} else {
		r.Next = "build the tree, then check the five doors: " + strings.Join(Doors, "; ")
	}
	return r
}

// String is the report as plain lines.
func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "VERDICT %s (%d%% of entry points)\n", r.Verdict, r.Score)
	fmt.Fprintf(&b, "touched: %s\n", orNone(r.Touched))
	fmt.Fprintf(&b, "missing: %s\n", orNone(r.Missing))
	fmt.Fprintf(&b, "extra:   %s\n", orNone(r.Extra))
	fmt.Fprintf(&b, "NEXT: %s\n", r.Next)
	return b.String()
}

func orNone(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}
