// Package streamjson writes one JSON object per line for a script that reads a
// run while it happens (--output-format stream-json). P149.
//
// Line types: text, tool_start, tool_end (with exit_code when the tool has
// one), cost, done. The last line of a run is always "done". Nothing here is
// tied to one provider.
package streamjson

import (
	"encoding/json"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// Format is the --output-format value that turns this on.
const Format = "stream-json"

// Writer serialises lines from many goroutines.
type Writer struct {
	mu sync.Mutex
	w  io.Writer
}

func New(w io.Writer) *Writer { return &Writer{w: w} }

// Emit writes one line: the fields plus "type" and "ts" (RFC 3339).
func (s *Writer) Emit(typ string, fields map[string]any) {
	if s == nil {
		return
	}
	m := make(map[string]any, len(fields)+2)
	for k, v := range fields {
		m[k] = v
	}
	m["type"] = typ
	m["ts"] = time.Now().UTC().Format(time.RFC3339Nano)
	b, err := json.Marshal(m)
	if err != nil {
		b, _ = json.Marshal(map[string]any{"type": "error", "error": err.Error()})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.w.Write(append(b, '\n'))
}

var active atomic.Pointer[Writer]

// SetActive makes w receive Emit calls; nil turns streaming off.
func SetActive(w *Writer) { active.Store(w) }

// Active reports whether a stream is on.
func Active() bool { return active.Load() != nil }

// Emit writes to the active stream; a no-op when none is on.
func Emit(typ string, fields map[string]any) { active.Load().Emit(typ, fields) }
