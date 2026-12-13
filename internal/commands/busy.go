package commands

import (
	"slices"
	"strings"
)

// GORILLA (2026-12-13, plan G4.1): what a command does to a running turn was
// written by hand in the editor gate, its warning text and this reference, and
// the three disagreed. Each command now carries it here and everything else is
// generated from it.

// Class groups a command by what running it mid-turn would touch
// (docs/AUDIT-ROADMAP-2026-12-09.md, slash-command audit).
type Class string

const (
	ClassShow    Class = "A" // only shows something
	ClassSetting Class = "B" // changes a setting that applies later
	ClassSwap    Class = "C" // replaces the provider, model or session
	ClassWork    Class = "D" // starts work the model sees
)

// Busy is what happens when the command is typed while the agent works.
type Busy int

const (
	BusyRefused  Busy = iota + 1 // not now
	BusyRuns                     // runs at once
	BusyRunsBare                 // bare (or a Toggles word) runs at once, anything else does not
)

// RunsWhileBusy reports whether "/word args" runs while a turn is in flight.
func RunsWhileBusy(word, args string) bool {
	c := ByName(word)
	if c == nil {
		return false
	}
	switch c.Busy {
	case BusyRuns:
		return true
	case BusyRunsBare:
		a := strings.ToLower(strings.TrimSpace(args))
		return a == "" || slices.Contains(c.Toggles, a)
	}
	return false
}

// BusyText says the busy behaviour in plain words, for /help and docs.
func (c Command) BusyText() string {
	switch c.Busy {
	case BusyRuns:
		return "runs at once."
	case BusyRunsBare:
		if len(c.Toggles) > 0 {
			return "/" + c.Name + " and /" + c.Name + " " + strings.Join(c.Toggles, "|") + " run at once; the other forms wait until the turn ends."
		}
		return "/" + c.Name + " on its own runs at once; with text after it, it waits until the turn ends."
	}
	return "not accepted; type it again when the turn ends."
}

// LiveNames lists the commands that can be typed while the agent works.
func LiveNames() string {
	var out []string
	for _, c := range All {
		if c.Busy == BusyRuns || c.Busy == BusyRunsBare {
			out = append(out, "/"+c.Name)
		}
	}
	return strings.Join(out, ", ")
}

// Canonical turns a typed word into the command's name; unknown words come
// back unchanged.
func Canonical(word string) string {
	if c := ByName(word); c != nil {
		return c.Name
	}
	return word
}
