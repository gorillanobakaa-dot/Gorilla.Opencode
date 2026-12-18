package provider

import (
	"encoding/json"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"strings"
	"sync"
	"time"
)

// Live progress of the model request in flight, for the status bar (P54).
//
// What each endpoint really reports:
//   - llama.cpp server (and LM Studio builds on it) with "return_progress": true
//     streams chunks carrying prompt_progress {total, cache, processed, time_ms}
//     while it reads the prompt, and timings {prompt_n, predicted_n,
//     predicted_per_second} on the last chunk. Those numbers are exact.
//   - Any OpenAI-compatible stream: every content or reasoning delta is about
//     one token, so deltas are counted; the final usage chunk then corrects the
//     count. Until then the figure is an estimate and is marked "~".
//   - Prompt size with no progress at all: the request body size divided by four.
//     An estimate, marked "~", with no "done so far" part.
//
// The state is process wide, written by the stream goroutine and read by the
// terminal on each frame; the latest stream wins. That is deliberate: a turn has
// one model request at a time, and a new request in the same turn replaces the
// last one's numbers.

// Progress is one reading of the request in flight.
type Progress struct {
	Active bool      // a stream is open
	Since  time.Time // when it was opened

	PromptTotal int  // prompt tokens, 0 = unknown
	PromptDone  int  // prompt tokens read so far, -1 = not reported
	PromptExact bool // PromptTotal is reported by the endpoint, not guessed

	Generated  int  // tokens generated so far
	GenExact   bool // Generated is reported by the endpoint, not counted from deltas
	TokPerSec  float64
	firstDelta time.Time
}

var live struct {
	mu sync.Mutex
	p  Progress
}

// CurrentProgress returns the latest reading.
func CurrentProgress() Progress {
	live.mu.Lock()
	defer live.mu.Unlock()
	return live.p
}

func progressBegin(estPromptTokens int) {
	live.mu.Lock()
	live.p = Progress{Active: true, Since: time.Now(), PromptTotal: estPromptTokens, PromptDone: -1}
	live.mu.Unlock()
}

func progressEnd() {
	live.mu.Lock()
	live.p.Active = false
	live.mu.Unlock()
}

// progressDelta counts one delta as one token (one-token-per-chunk servers).
func progressDelta(now time.Time) { progressDeltaN(now, 1) }

// deltaTokens estimates the tokens in one streamed piece of text: about four
// characters per token, at least one. Cloud providers (Antigravity, Gemini) send
// pieces of ~40 tokens; counting each piece as one token showed 6.79 "tokens/s"
// for a reply the provider itself rated at 279.8 (owner screenshot 2026-12-18).
func deltaTokens(text string) int {
	n := (len([]rune(text)) + 3) / 4
	if n < 1 {
		return 1
	}
	return n
}

// progressDeltaN counts one content or reasoning delta worth n tokens.
func progressDeltaN(now time.Time, n int) {
	live.mu.Lock()
	defer live.mu.Unlock()
	p := &live.p
	if p.firstDelta.IsZero() {
		p.firstDelta = now
		if p.PromptTotal > 0 && p.PromptDone >= 0 {
			p.PromptDone = p.PromptTotal
		}
	}
	if !p.GenExact {
		p.Generated += n
		if d := now.Sub(p.firstDelta).Seconds(); d >= 1 {
			p.TokPerSec = float64(p.Generated) / d
		}
	}
}

// progressChunk reads the progress fields of one raw stream chunk.
func progressChunk(raw string) {
	hasPP := strings.Contains(raw, `"prompt_progress"`)
	hasT := strings.Contains(raw, `"timings"`)
	if !hasPP && !hasT {
		return
	}
	var c struct {
		PromptProgress *struct {
			Total     int `json:"total"`
			Processed int `json:"processed"`
		} `json:"prompt_progress"`
		Timings *struct {
			PredictedN  int     `json:"predicted_n"`
			PredictedPS float64 `json:"predicted_per_second"`
		} `json:"timings"`
	}
	if json.Unmarshal([]byte(raw), &c) != nil {
		return
	}
	live.mu.Lock()
	defer live.mu.Unlock()
	if pp := c.PromptProgress; pp != nil && pp.Total > 0 {
		live.p.PromptTotal, live.p.PromptDone, live.p.PromptExact = pp.Total, pp.Processed, true
	}
	if t := c.Timings; t != nil && t.PredictedN > 0 {
		live.p.Generated, live.p.GenExact = t.PredictedN, true
		if t.PredictedPS > 0 {
			live.p.TokPerSec = t.PredictedPS
		}
	}
}

// progressUsage takes the final usage report as the exact generated count.
func progressUsage(completionTokens int) {
	if completionTokens <= 0 {
		return
	}
	live.mu.Lock()
	live.p.Generated, live.p.GenExact = completionTokens, true
	live.mu.Unlock()
}

// estimatePromptTokens guesses the prompt size from the text sent: four bytes a
// token. An estimate, shown with "~" until the endpoint reports its own figure.
func estimatePromptTokens(messages []message.Message, ts []tools.BaseTool) int {
	n := 0
	for _, m := range messages {
		n += len(m.Content().String())
		for _, c := range m.ToolCalls() {
			n += len(c.Input)
		}
		for _, r := range m.ToolResults() {
			n += len(r.Content)
		}
	}
	for _, t := range ts {
		if i := t.Info(); i.Name != "" {
			n += len(i.Name) + len(i.Description) + 200
		}
	}
	return n / 4
}

// meterStream is the one place every provider stream feeds the live meter, so a
// new provider cannot forget it: it opens the reading, counts each content or
// reasoning delta, takes the final usage as the exact figure, and closes it.
func meterStream(in <-chan ProviderEvent, estPrompt int) <-chan ProviderEvent {
	out := make(chan ProviderEvent)
	progressBegin(estPrompt)
	go func() {
		defer logging.RecoverPanic("meterStream", nil)
		defer close(out)
		defer progressEnd()
		for ev := range in {
			switch ev.Type {
			case EventContentDelta, EventThinkingDelta:
				progressDeltaN(time.Now(), deltaTokens(ev.Content+ev.Thinking))
			case EventComplete:
				if ev.Response != nil {
					u := ev.Response.Usage
					progressFinal(int(u.InputTokens+u.CacheReadTokens+u.CacheCreationTokens), int(u.OutputTokens))
				}
			}
			out <- ev
		}
	}()
	return out
}

// progressFinal takes the usage report: exact prompt and generated counts.
func progressFinal(prompt, generated int) {
	live.mu.Lock()
	defer live.mu.Unlock()
	if prompt > 0 && !live.p.PromptExact {
		live.p.PromptTotal, live.p.PromptExact = prompt, true
		if live.p.PromptDone >= 0 || !live.p.firstDelta.IsZero() {
			live.p.PromptDone = prompt
		}
	}
	if generated > 0 {
		live.p.Generated, live.p.GenExact = generated, true
	}
}
