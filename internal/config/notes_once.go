package config

import "sync"

// GORILLA OVERRIDE (2026-12-12): say each problem once. In a session of months
// the same "list never fetched" or "unchecked" line was printed on every /model
// and every turn, which trains the reader to ignore the bar. A note already
// shown in this process is not shown again; `models doctor` and /update still
// print everything, because the person asked.

var (
	notesSaidMu sync.Mutex
	notesSaid   = map[string]bool{}
)

// NotesNotYetSaid returns the notes not shown before in this process and marks
// them shown.
func NotesNotYetSaid(notes []string) []string {
	notesSaidMu.Lock()
	defer notesSaidMu.Unlock()
	var out []string
	for _, n := range notes {
		if !notesSaid[n] {
			notesSaid[n] = true
			out = append(out, n)
		}
	}
	return out
}

// SaidBefore marks key as said and reports whether it already was.
func SaidBefore(key string) bool {
	notesSaidMu.Lock()
	defer notesSaidMu.Unlock()
	was := notesSaid[key]
	notesSaid[key] = true
	return was
}

func resetNotesSaidForTest() {
	notesSaidMu.Lock()
	notesSaid = map[string]bool{}
	notesSaidMu.Unlock()
}
