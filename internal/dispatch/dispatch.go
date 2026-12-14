// Package dispatch lets whoever holds the Zero seat (Antigravity, or any other
// agent) hand a written brief to a worker on another provider, and move it to
// the next provider when credits run out on the first (G14.49).
//
// It never starts a model itself: it builds one `fieldkit task start` command,
// so quota guards, leases and titles stay where they already live. No
// provider is typed in as "the" answer; the order is a list the owner can
// change (--order), and the default only says who is tried first.
package dispatch

import (
	"errors"
	"fmt"
	"strings"
)

// DefaultOrder is the order workers are tried in when none is given.
var DefaultOrder = []string{"claude", "codex", "kiro", "gorilla-opencode"}

// Request is one brief to place.
type Request struct {
	Brief     string   // path of the brief file (the job description)
	Title     string   // plain title; a job with none is not started
	Cwd       string   // folder or worktree the worker runs in
	Order     []string // providers to try, first wins; empty = DefaultOrder
	Exhausted []string // providers with no credit left right now
	Model     string   // optional, passed through
}

// Plan is the answer: which worker, the command, and who was skipped and why.
type Plan struct {
	Agent   string
	Argv    []string
	Skipped []string // "name: out of credit"
}

// Choose picks the first provider in order that is not exhausted.
func Choose(r Request) (Plan, error) {
	if strings.TrimSpace(r.Brief) == "" {
		return Plan{}, errors.New("no brief file given: write the job in a file and pass its path")
	}
	if strings.TrimSpace(r.Title) == "" {
		return Plan{}, errors.New("no title given: a job with no plain title is not started (use --title)")
	}
	order := r.Order
	if len(order) == 0 {
		order = DefaultOrder
	}
	out := map[string]bool{}
	for _, e := range r.Exhausted {
		out[strings.ToLower(strings.TrimSpace(e))] = true
	}
	var p Plan
	for _, name := range order {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		if out[name] {
			p.Skipped = append(p.Skipped, name+": out of credit")
			continue
		}
		p.Agent = name
		p.Argv = argv(r, name)
		return p, nil
	}
	return p, fmt.Errorf("every provider is out of credit (%s): the brief waits; run again when one has credit", strings.Join(p.Skipped, ", "))
}

func argv(r Request, agent string) []string {
	a := []string{"fieldkit", "task", "start", r.Brief, "--agent", agent, "--title", r.Title}
	if r.Cwd != "" {
		a = append(a, "--cwd", r.Cwd)
	}
	if r.Model != "" {
		a = append(a, "--model", r.Model)
	}
	return a
}

// Handoff is the note written next to the brief when work moves from one
// provider to another, so the next worker starts from a file, not a memory.
func Handoff(from, to, brief string, done, next []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Handoff: %s -> %s\n\nBrief: %s\n\n## Done\n", from, to, brief)
	for _, d := range done {
		fmt.Fprintf(&b, "- %s\n", d)
	}
	b.WriteString("\n## Next\n")
	for _, n := range next {
		fmt.Fprintf(&b, "- %s\n", n)
	}
	b.WriteString("\nContinue from the Next list. Do not redo Done.\n")
	return b.String()
}
