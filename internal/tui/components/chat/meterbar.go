package chat

// G5.1 (owner, 2026-12-14): the live token meter is a line of its own under the
// status bar. It is never glued to another message and never cut in the middle
// of a number: when the window is narrow whole figures are dropped, least useful
// first. It stays on screen after the turn ends, until the next request starts.

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/provider"
)

type meterPhase int

const (
	phaseIdle     meterPhase = iota // nothing has run yet
	phaseReading                    // the model is reading the prompt (or the next request is being sent)
	phaseWriting                    // words are arriving
	phaseTool                       // a tool runs, the model waits
	phaseFinished                   // the turn ended; last values kept
)

// meterData is everything one meter line says.
type meterData struct {
	Phase meterPhase

	PromptTotal int // prompt tokens of the current request, 0 = unknown
	PromptDone  int // read so far, -1 = not reported
	PromptExact bool
	ReadRate    float64 // tok/s, 0 = unknown
	ReadExact   bool

	Generated int
	GenExact  bool
	WriteRate float64

	TurnTokens    int   // prompt + generated tokens processed this turn
	SessionTokens int64 // the same for the whole session
	FirstWord     time.Duration
	Elapsed       time.Duration

	Tool     string // name of the running tool
	ToolTime time.Duration
}

type meterSeg struct {
	text string
	prio int // higher = dropped first when the line does not fit
}

func mark(exact bool) string {
	if exact {
		return ""
	}
	return "~"
}

func kTok(n int64) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

func (d meterData) segments(full bool) []meterSeg {
	var segs []meterSeg
	// Reading figure.
	var read string
	rate := ""
	if d.ReadRate > 0 {
		rate = fmt.Sprintf("%s%.0f tok/s", mark(d.ReadExact), d.ReadRate)
	}
	reading := d.Phase == phaseReading
	switch {
	case d.PromptTotal > 0:
		pm := mark(d.PromptExact)
		count := fmt.Sprintf("%s%d", pm, d.PromptTotal)
		if reading && d.PromptDone >= 0 {
			count = fmt.Sprintf("%d/%s%d", d.PromptDone, pm, d.PromptTotal)
		}
		if full {
			verb := "read"
			if reading {
				verb = "reading"
			}
			read = verb + " " + count + " tokens"
		} else {
			read = "R " + count
		}
	case reading:
		if full {
			read = "reading prompt"
		} else {
			read = "R ..."
		}
	}
	if read != "" && rate != "" {
		if full {
			read += ", " + rate
		} else {
			read += " " + rate
		}
	}
	// Writing figure.
	var write string
	if d.Generated > 0 || d.Phase == phaseWriting {
		gm := mark(d.GenExact)
		wr := ""
		if d.WriteRate > 0 {
			wr = fmt.Sprintf("%s%.1f tok/s", gm, d.WriteRate)
		}
		if full {
			verb := "writing"
			if d.Phase == phaseFinished || d.Phase == phaseTool {
				verb = "wrote"
			}
			write = fmt.Sprintf("%s %s%d tokens", verb, gm, d.Generated)
			if wr != "" {
				write += ", " + wr
			}
		} else {
			write = fmt.Sprintf("W %s%d", gm, d.Generated)
			if wr != "" {
				write += " " + wr
			}
		}
	}
	// The figure the person waits on comes first and is dropped last.
	switch d.Phase {
	case phaseTool:
		t := fmt.Sprintf("tool %s %s", d.Tool, meterDur(d.ToolTime))
		segs = append(segs, meterSeg{strings.TrimSpace(t), 0})
		if read != "" {
			segs = append(segs, meterSeg{read, 3})
		}
		if write != "" {
			segs = append(segs, meterSeg{write, 3})
		}
	case phaseWriting:
		segs = append(segs, meterSeg{write, 0})
		if read != "" {
			segs = append(segs, meterSeg{read, 2})
		}
	default:
		if read != "" {
			segs = append(segs, meterSeg{read, 0})
		}
		if write != "" {
			segs = append(segs, meterSeg{write, 1})
		}
	}
	if d.TurnTokens > 0 {
		if full {
			segs = append(segs, meterSeg{fmt.Sprintf("turn %d tokens", d.TurnTokens), 5})
		} else {
			segs = append(segs, meterSeg{"T " + kTok(int64(d.TurnTokens)), 5})
		}
	}
	if d.SessionTokens > 0 {
		if full {
			segs = append(segs, meterSeg{fmt.Sprintf("session %d tokens", d.SessionTokens), 6})
		} else {
			segs = append(segs, meterSeg{"S " + kTok(d.SessionTokens), 6})
		}
	}
	if d.FirstWord > 0 {
		if full {
			segs = append(segs, meterSeg{"first word " + meterDur(d.FirstWord), 4})
		} else {
			segs = append(segs, meterSeg{"1st " + meterDur(d.FirstWord), 4})
		}
	}
	if d.Phase != phaseIdle {
		e := meterDur(d.Elapsed)
		if full {
			e = "elapsed " + e
		}
		segs = append(segs, meterSeg{e, 1})
	}
	// Drop an empty first segment (a tool name never leaves one, but be safe).
	out := segs[:0]
	for _, s := range segs {
		if s.text != "" {
			out = append(out, s)
		}
	}
	return out
}

// meterRefresh is how often the figures are recomputed while a request runs.
const meterRefresh = time.Second

const meterSep = " | "

func joinSegs(segs []meterSeg) string {
	parts := make([]string, len(segs))
	for i, s := range segs {
		parts[i] = s.text
	}
	return strings.Join(parts, meterSep)
}

// fitSegs drops the least useful whole figures until the line fits.
func fitSegs(segs []meterSeg, width int) (string, bool) {
	segs = append([]meterSeg(nil), segs...)
	for {
		line := joinSegs(segs)
		if ansi.StringWidth(line) <= width {
			return line, true
		}
		if len(segs) <= 1 {
			return line, false
		}
		worst := 0
		for i, s := range segs {
			if s.prio >= segs[worst].prio {
				worst = i
			}
		}
		segs = append(segs[:worst], segs[worst+1:]...)
	}
}

// renderMeter is the meter line for one width, "" when there is nothing to say.
// style is "auto", "compact" or "full".
func renderMeter(d meterData, width int, style string) string {
	if d.Phase == phaseIdle || width <= 0 {
		return ""
	}
	full := style == "full" || (style != "compact" && width >= 120)
	if full {
		if line, ok := fitSegs(d.segments(true), width); ok {
			return line
		}
		if style == "full" {
			return fitLast(d.segments(true), width)
		}
	}
	if line, ok := fitSegs(d.segments(false), width); ok {
		return line
	}
	return fitLast(d.segments(false), width)
}

// fitLast is the last resort when even the most important figure is wider than
// the window: whole words are dropped from its end, never characters.
func fitLast(segs []meterSeg, width int) string {
	if len(segs) == 0 {
		return ""
	}
	words := strings.Fields(segs[0].text)
	for len(words) > 1 && ansi.StringWidth(strings.Join(words, " ")) > width {
		words = words[:len(words)-1]
	}
	return ansi.Truncate(strings.Join(words, " "), width, "")
}

// meterBar follows one turn and keeps its last figures after it ends.
type meterBar struct {
	on       bool // a turn has been seen
	working  bool
	start    time.Time
	end      time.Time
	firstAt  time.Time
	sessBase int64

	callSince time.Time
	baseTurn  int // tokens of finished requests of this turn
	cur       provider.Progress
	curTokens int

	shownAt time.Time
	data    meterData
	have    bool
}

// Update feeds one frame. toolName is "" when no tool runs. It recomputes at
// most about once a second, and at once when the phase changes.
func (b *meterBar) Update(now time.Time, working bool, toolName string, toolFor time.Duration, snap provider.Progress, sessionTotal int64) meterData {
	phaseChanged := false
	if working && !b.working {
		*b = meterBar{on: true, working: true, start: now, sessBase: sessionTotal}
		phaseChanged = true
	}
	if !working {
		if b.working {
			b.working = false
			b.end = now
			b.shownAt = time.Time{}
			phaseChanged = true
		}
		if !b.on {
			return meterData{}
		}
	}
	if working && snap.Active {
		if !snap.Since.Equal(b.callSince) {
			b.baseTurn += b.curTokens
			b.callSince = snap.Since
		}
		b.cur = snap
		b.curTokens = max(snap.PromptTotal, 0) + snap.Generated
		if b.firstAt.IsZero() && snap.Generated > 0 {
			b.firstAt = now
		}
	}
	if b.have && !phaseChanged && now.Sub(b.shownAt) < meterRefresh && b.data.Phase == b.phase(working, toolName) {
		return b.data
	}
	b.shownAt = now
	b.data = b.compute(now, working, toolName, toolFor)
	b.have = true
	return b.data
}

func (b *meterBar) phase(working bool, tool string) meterPhase {
	switch {
	case !working:
		return phaseFinished
	case tool != "":
		return phaseTool
	case b.cur.Generated > 0 && b.cur.Active:
		return phaseWriting
	}
	return phaseReading
}

func (b *meterBar) compute(now time.Time, working bool, tool string, toolFor time.Duration) meterData {
	snap := b.cur
	d := meterData{Phase: b.phase(working, tool), Tool: tool, ToolTime: toolFor}
	end := now
	if !working {
		end = b.end
	}
	d.Elapsed = end.Sub(b.start)
	d.PromptTotal, d.PromptDone, d.PromptExact = snap.PromptTotal, snap.PromptDone, snap.PromptExact
	d.Generated, d.GenExact = snap.Generated, snap.GenExact
	d.TurnTokens = b.baseTurn + b.curTokens
	if d.TurnTokens > 0 {
		d.SessionTokens = b.sessBase + int64(d.TurnTokens)
	}
	if !b.firstAt.IsZero() {
		d.FirstWord = b.firstAt.Sub(b.start)
	}
	// Read speed: exact progress while reading, else prompt over time to first word.
	sinceCall := end.Sub(snap.Since)
	if d.Phase == phaseReading && snap.PromptExact && snap.PromptDone > 0 && sinceCall >= time.Second {
		d.ReadRate, d.ReadExact = float64(snap.PromptDone)/sinceCall.Seconds(), true
	} else if d.Phase != phaseReading && snap.PromptTotal > 0 && !b.firstAt.IsZero() && b.firstAt.Sub(snap.Since) >= time.Second {
		d.ReadRate, d.ReadExact = float64(snap.PromptTotal)/b.firstAt.Sub(snap.Since).Seconds(), snap.PromptExact
	}
	// Write speed: the endpoint's own, else tokens over the time since the first word.
	d.WriteRate = snap.TokPerSec
	if d.WriteRate <= 0 && snap.Generated > 0 && !b.firstAt.IsZero() {
		if s := end.Sub(b.firstAt).Seconds(); s >= 1 {
			d.WriteRate = float64(snap.Generated) / s
		}
	}
	return d
}
