// Package trace keeps what happened during a run, for the session export (P146).
//
// The stored conversation holds the messages. It does not hold what the
// program did around them: what was really sent to the model, what was left
// out, the hooks, the clock of every tool, the /model switches. Those are
// noted here, in memory, as they happen, and the export writes them next to
// the messages. Nothing leaves the machine; at most maxEvents are kept (the
// oldest go first, and the count of lost ones is kept, never hidden).
package trace

import (
	"sync"
	"time"
)

// Kinds of event.
const (
	KindApp     = "app"     // start_model, model_switch, provider_error, clipboard, compaction
	KindRequest = "request" // one call to the model: what was sent
	KindUsage   = "usage"   // the same call: tokens and cost
	KindPrune   = "prune"   // old messages or tool results left out of what is sent
	KindHook    = "hook"    // one hook run
	KindTool    = "tool"    // one tool call: clock, exit code, timeout
)

const maxEvents = 20000

// Event is one thing that happened. Data holds plain JSON values.
type Event struct {
	Seq     int            `json:"seq"`
	Time    time.Time      `json:"time"`
	Session string         `json:"session,omitempty"`
	Kind    string         `json:"kind"`
	Data    map[string]any `json:"data,omitempty"`
}

// Header is what a person needs to know about the machine and the start.
type Header struct {
	Version      string `json:"app_version"`
	OS           string `json:"os"`
	Shell        string `json:"shell"`
	ShellVersion string `json:"shell_version"`
	WorkDir      string `json:"working_folder"`
	StartModel   string `json:"start_model"`
	Thinking     string `json:"thinking_level"`
}

var (
	mu      sync.Mutex
	events  []Event
	seq     int
	lost    int
	header  Header
	nowFunc = time.Now
)

// Add notes an event. It never blocks the run and never fails.
func Add(session, kind string, data map[string]any) {
	mu.Lock()
	defer mu.Unlock()
	seq++
	events = append(events, Event{Seq: seq, Time: nowFunc(), Session: session, Kind: kind, Data: data})
	if len(events) > maxEvents {
		drop := len(events) - maxEvents
		lost += drop
		events = append([]Event(nil), events[drop:]...)
	}
}

// App notes an app event (name says which; detail is free text).
func App(session, name, detail string) {
	d := map[string]any{"name": name}
	if detail != "" {
		d["detail"] = detail
	}
	Add(session, KindApp, d)
}

// Events returns the events of a session, plus the ones with no session (the
// app's own), in the order they happened.
func Events(session string) []Event {
	mu.Lock()
	defer mu.Unlock()
	var out []Event
	for _, e := range events {
		if e.Session == "" || e.Session == session {
			out = append(out, e)
		}
	}
	return out
}

// Lost is how many of the oldest events were dropped to stay in the limit.
func Lost() int {
	mu.Lock()
	defer mu.Unlock()
	return lost
}

// SetHeader and GetHeader hold the run's header. Set what is known; fields left
// empty stay as they were.
func SetHeader(h Header) {
	mu.Lock()
	defer mu.Unlock()
	pick := func(old *string, n string) {
		if n != "" {
			*old = n
		}
	}
	pick(&header.Version, h.Version)
	pick(&header.OS, h.OS)
	pick(&header.Shell, h.Shell)
	pick(&header.ShellVersion, h.ShellVersion)
	pick(&header.WorkDir, h.WorkDir)
	pick(&header.StartModel, h.StartModel)
	pick(&header.Thinking, h.Thinking)
}

func GetHeader() Header {
	mu.Lock()
	defer mu.Unlock()
	return header
}

// Reset clears everything (tests).
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	events, seq, lost, header = nil, 0, 0, Header{}
	nowFunc = time.Now
}

// SetClock replaces the clock (tests).
func SetClock(f func() time.Time) {
	mu.Lock()
	defer mu.Unlock()
	nowFunc = f
}
