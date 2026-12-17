package chat

// P59 (2026-12-13): a tool that runs for minutes showed only "Waiting for
// response..." and the last turn's model figures. Now the bottom line says what
// runs, for how long, what past runs of the same tool took, and that esc
// cancels. Nothing here ends a tool: the person's esc is the only cancel.

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/opencode-ai/opencode/internal/message"
)

// toolHistory keeps the last few run times of each tool, for the estimate.
type toolHistory struct {
	mu   sync.Mutex
	runs map[string][]time.Duration
}

const toolHistoryKeep = 5

var pastToolRuns = &toolHistory{runs: map[string][]time.Duration{}}

func (h *toolHistory) record(name string, d time.Duration) {
	if d < time.Second {
		return // a quick call tells nothing worth showing
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	r := append(h.runs[name], d)
	if len(r) > toolHistoryKeep {
		r = r[len(r)-toolHistoryKeep:]
	}
	h.runs[name] = r
}

// typical is the median of the past runs, 0 when there are none.
func (h *toolHistory) typical(name string) time.Duration {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := append([]time.Duration(nil), h.runs[name]...)
	if len(r) == 0 {
		return 0
	}
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return r[len(r)/2]
}

// toolRunLine: "bash running 2m10s | model waits for the tool | past runs ~40s | esc cancels".
func toolRunLine(name string, elapsed, typical time.Duration) string {
	line := fmt.Sprintf("%s running %s | model waits for the tool", name, meterDur(elapsed))
	if typical > 0 {
		line += " | past runs ~" + meterDur(typical)
	}
	return line + " | esc cancels"
}

// pendingTool is the tool call of the newest assistant message that has no
// result yet.
func pendingTool(msgs []message.Message) (message.ToolCall, bool) {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == message.User {
			break
		}
		if msgs[i].Role != message.Assistant {
			continue
		}
		for _, c := range msgs[i].ToolCalls() {
			if c.Finished && findToolResponse(c.ID, msgs[i+1:]) == nil {
				return c, true
			}
		}
	}
	return message.ToolCall{}, false
}

// toolWatch times the pending tool call from the first frame that saw it.
type toolWatch struct {
	id, name string
	since    time.Time
}

// Observe returns the line for the pending tool, "" when none runs. When the
// call it watched has ended, its time goes to the history.
func (w *toolWatch) Observe(now time.Time, msgs []message.Message) string {
	c, ok := pendingTool(msgs)
	if w.id != "" && (!ok || c.ID != w.id) {
		pastToolRuns.record(w.name, now.Sub(w.since))
		*w = toolWatch{}
	}
	if !ok {
		return ""
	}
	if w.id == "" {
		*w = toolWatch{id: c.ID, name: c.Name, since: now}
	}
	return toolRunLine(toolName(c.Name), now.Sub(w.since), pastToolRuns.typical(c.Name))
}
