package chat

// The speed bar (owner, 2026-12-18; replaces the G5.1 multi-figure meter).
// One compact line: "Writing speed: 92 tokens/s | ...".
//
//   - TPS is output tokens per second over a rolling 15 s window, "~" while it is
//     an estimate. Each chunk is rated over the interval it was generated in, so
//     the first chunk never produces a spike and a stalled stream's rate falls
//     (ported from ChiR24/opencode-tps-meter's tracker; the rolling window and the
//     exact final figure follow floze-the-genius/opencode-tps-meter, both MIT).
//   - When the reply ends the figure is exact: the provider's token count over the
//     generation time, and the "~" is dropped.
//   - During a tool call the last figure stays, shown dim.
//   - Detailed mode (/tps) adds time to first token and tool time.

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

type meterPhase int

const (
	phaseIdle     meterPhase = iota // nothing has run yet
	phaseReading                    // the model is reading the prompt (or the next request is being sent)
	phaseWriting                    // words are arriving
	phaseTool                       // a tool runs, the model waits
	phaseFinished                   // the turn ended; last values kept
)

const (
	tpsWindow     = 15 * time.Second // rolling window of the live figure
	tpsMinSpan    = 50 * time.Millisecond
	tpsMaxEntries = 4096
	// meterRefresh is how often the figures are recomputed while a request runs:
	// once a second (owner, 2026-12-18: no flashing).
	meterRefresh = time.Second // steady: about one update a second, no flashing

	tpsSlow = 15.0 // below this the figure is drawn in the warning colour
	tpsFast = 60.0 // from this the figure is drawn in the success colour
)

// tpsEntry is one chunk and the interval it was generated over.
type tpsEntry struct {
	from, at time.Time
	count    float64
}

// tpsTracker rates each chunk over the time it took to arrive.
type tpsTracker struct {
	entries []tpsEntry
	origin  time.Time // start of the measurable window; zero before the first chunk
	lastAt  time.Time
	rated   float64 // tokens with a known interval
}

func (t *tpsTracker) record(count float64, at time.Time) {
	if count <= 0 {
		return
	}
	if at.Before(t.lastAt) {
		at = t.lastAt // never run the clock backwards
	}
	// The opening chunk (or one in the same instant) was generated over an
	// interval we never saw: it starts the window and adds no rate.
	if t.lastAt.IsZero() || (t.rated == 0 && at.Equal(t.lastAt)) {
		t.origin, t.lastAt = at, at
		return
	}
	t.entries = append(t.entries, tpsEntry{from: t.lastAt, at: at, count: count})
	t.lastAt = at
	t.rated += count
	cut := at.Add(-tpsWindow)
	drop := 0
	for drop < len(t.entries) && !t.entries[drop].at.After(cut) {
		drop++
	}
	t.entries = t.entries[drop:]
	for len(t.entries) > tpsMaxEntries {
		a, b := t.entries[0], t.entries[1]
		t.entries = append([]tpsEntry{{from: a.from, at: b.at, count: a.count + b.count}}, t.entries[2:]...)
	}
}

// rateAt is tokens per second over the window ending at now; ok is false while
// nothing can be measured yet. A quiet stream makes it fall, because now moves on.
func (t *tpsTracker) rateAt(now time.Time) (float64, bool) {
	if t.origin.IsZero() {
		return 0, false
	}
	start := now.Add(-tpsWindow)
	if start.Before(t.origin) {
		start = t.origin
	}
	span := now.Sub(start)
	if span < tpsMinSpan {
		return 0, false
	}
	var tokens float64
	for _, e := range t.entries {
		if !e.at.After(start) || !e.from.Before(now) {
			continue
		}
		length := e.at.Sub(e.from)
		end := e.at
		if now.Before(end) {
			end = now
		}
		from := e.from
		if start.After(from) {
			from = start
		}
		if length > 0 {
			tokens += e.count * float64(end.Sub(from)) / float64(length)
		} else {
			tokens += e.count
		}
	}
	return tokens / span.Seconds(), true
}

// meterData is everything the footer line says.
type meterData struct {
	Phase meterPhase

	TPS      float64 // 0 = not measurable yet
	TPSExact bool    // false = still an estimate, drawn as "about"
	ReadTPS  float64 // prompt tokens read per second, 0 = unknown
	Stale    bool    // the figure is the last one kept (tool phase, or the turn is over)

	Generated int
	CtxTokens int64 // context used, 0 = unknown
	CtxWindow int64 // model context window, 0 = unknown

	FirstWord time.Duration // time to first token
	ToolTotal time.Duration // tool execution time of this turn
	Elapsed   time.Duration
	Tool      string
}

// kCount writes a token count: 850, 18.5K, 1.2M.
func kCount(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%.1fK", float64(n)/1e3)
	}
	return fmt.Sprintf("%d", n)
}

// formatRate: "Writing speed: 92 tokens/s" (plain words, whole numbers from 10 up).
func formatRate(label string, v float64) string {
	switch {
	case v <= 0:
		return label + ": 0 tokens/s"
	case v >= 10:
		return fmt.Sprintf("%s: %s tokens/s", label, thousands(int64(math.Round(v))))
	}
	return fmt.Sprintf("%s: %.1f tokens/s", label, v)
}

// thousands writes 1200 as 1,200.
func thousands(n int64) string {
	s := fmt.Sprintf("%d", n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// text is the figures of the line, in plain words. full adds the tool figures.
// Reading (the prompt) and writing (the answer) are separate, labelled figures.
// short 0 is the full wording; 1 shortens the memory figure; 2 also shortens the
// first-word figure. The writing speed is never shortened or dropped. When
// nothing runs the figures stay on screen and read 0.
func (d meterData) text(full bool, short int) string {
	var parts []string
	switch {
	case d.TPS > 0:
		m := ""
		if !d.TPSExact {
			m = "about "
		}
		w := formatRate("Writing speed", d.TPS)
		parts = append(parts, strings.Replace(w, ": ", ": "+m, 1))
	case d.Phase == phaseReading:
		parts = append(parts, "Reading your request...")
	default:
		parts = append(parts, formatRate("Writing speed", 0))
	}
	if d.ReadTPS > 0 {
		parts = append(parts, formatRate("Reading speed", d.ReadTPS))
	}
	if d.CtxTokens > 0 {
		pct := ""
		if d.CtxWindow > 0 {
			pct = fmt.Sprintf(" (%d%%)", int(math.Round(float64(d.CtxTokens)*100/float64(d.CtxWindow))))
		}
		switch {
		case short >= 1:
			parts = append(parts, "Memory: "+kCount(d.CtxTokens)+pct)
		case d.CtxWindow > 0:
			parts = append(parts, "AI memory used: "+kCount(d.CtxTokens)+" of "+kCount(d.CtxWindow)+pct)
		default:
			parts = append(parts, "AI memory used: "+kCount(d.CtxTokens))
		}
	}
	if d.FirstWord > 0 {
		if short >= 2 {
			parts = append(parts, fmt.Sprintf("First word %.1f s", d.FirstWord.Seconds()))
		} else {
			parts = append(parts, fmt.Sprintf("First word after %.1f s", d.FirstWord.Seconds()))
		}
	}
	if full {
		if d.Phase == phaseTool && d.Tool != "" {
			parts = append(parts, "Running tool: "+d.Tool)
		}
		if d.ToolTotal > 0 {
			parts = append(parts, "Tool time: "+meterDur(d.ToolTotal))
		}
	}
	return strings.Join(parts, " | ")
}

// renderMeter is the left part of the speed bar for one width. style "full" is
// the detailed mode. Labels shorten in a fixed order (memory, then first word);
// whole figures are dropped from the end only after that, never characters, and
// the writing speed always stays.
func renderMeter(d meterData, width int, style string) string {
	if width <= 0 {
		return ""
	}
	var s string
	for short := 0; short <= 2; short++ {
		s = d.text(style == "full", short)
		if ansi.StringWidth(s) <= width {
			return s
		}
	}
	for ansi.StringWidth(s) > width {
		i := strings.LastIndex(s, " | ")
		if i < 0 {
			// No whole figure left to drop: drop whole words, never cut one.
			i = strings.LastIndex(s, " ")
			if i < 0 {
				return ""
			}
		}
		s = s[:i]
	}
	return s
}

// renderFooterLine is the dedicated speed bar: one full-width row of bright,
// bold, high-contrast text on a coloured block, the speed figures on the left
// (they keep their place and are never pushed off) and the working folder at the
// right end when there is room. Exactly width columns wide.
func renderFooterLine(d meterData, width int, style string, folder string) string {
	if width <= 0 {
		return ""
	}
	left := renderMeter(d, width, style)
	t := theme.CurrentTheme()
	bar := lipgloss.NewStyle().Background(t.Primary()).Foreground(t.Background()).Bold(true)
	lw := ansi.StringWidth(left)
	right := ""
	if folder != "" {
		room := width - lw - 4 // two spaces each side
		if room >= 8 {
			right = folder
			if ansi.StringWidth(right) > room {
				right = "..." + ansi.TruncateLeft(right, ansi.StringWidth(right)-(room-3), "")
			}
		}
	}
	gap := width - lw - ansi.StringWidth(right)
	if gap < 0 {
		gap = 0
	}
	if right != "" {
		gap -= 1 // one space of margin at the right edge
	}
	line := left + strings.Repeat(" ", gap) + right
	if right != "" {
		line += " "
	}
	return bar.Render(line)
}

// meterBar follows one turn and keeps its last figures after it ends.
type meterBar struct {
	on      bool // a turn has been seen
	working bool
	start   time.Time
	end     time.Time
	firstAt time.Time

	tr        tpsTracker
	lastGen   int
	callSince time.Time
	genBase   int // tokens of finished requests of this turn
	cur       provider.Progress

	toolOpen  bool
	toolSince time.Time
	toolTotal time.Duration

	// final is the finished reply's own message.Speed (the one the red line under
	// the reply prints). When set, the finished figures come from it alone.
	final *message.Speed

	shownAt time.Time
	data    meterData
	have    bool
}

// Update feeds one frame. toolName is "" when no tool runs. ctx and window are the
// context tokens in use and the model's window (0 = unknown). It recomputes about
// five times a second, and at once when the phase changes.
func (b *meterBar) Update(now time.Time, working bool, toolName string, toolFor time.Duration, snap provider.Progress, ctx, window int64) meterData {
	phaseChanged := false
	if working && !b.working {
		*b = meterBar{on: true, working: true, start: now}
		phaseChanged = true
	}
	if !working {
		if b.working {
			b.working = false
			b.end = now
			b.shownAt = time.Time{}
			phaseChanged = true
			b.closeTool(now)
		}
		if !b.on {
			// Idle: the figures stay on screen and read 0.
			return meterData{Phase: phaseIdle, CtxTokens: ctx, CtxWindow: window}
		}
	}
	if working {
		switch {
		case toolName != "" && !b.toolOpen:
			b.toolOpen, b.toolSince = true, now.Add(-toolFor)
		case toolName == "":
			b.closeTool(now)
		}
	}
	if working && snap.Active {
		if !snap.Since.Equal(b.callSince) {
			b.genBase += b.lastGen
			b.lastGen = 0
			b.callSince = snap.Since
		}
		if g := snap.Generated; g > b.lastGen {
			if b.firstAt.IsZero() {
				b.firstAt = now
			}
			b.tr.record(float64(g-b.lastGen), now)
			b.lastGen = g
		}
	}
	// The provider's exact count arrives as the stream closes, often after the
	// turn ended: keep it, or the finished figure stays an estimate.
	if snap.Active || working || snap.GenExact {
		b.cur = snap
	}
	if b.have && !phaseChanged && now.Sub(b.shownAt) < meterRefresh && b.data.Phase == b.phase(working, toolName) {
		return b.data
	}
	b.shownAt = now
	b.data = b.compute(now, working, toolName, ctx, window)
	b.have = true
	return b.data
}

// SetFinal gives the bar the newest finished reply's measured speed (nil = none).
// The next frame after the turn ends shows exactly that reply's figures.
func (b *meterBar) SetFinal(s *message.Speed) {
	if b.final == nil && s == nil {
		return
	}
	if b.final != nil && s != nil && *b.final == *s {
		return
	}
	b.final = s
	b.shownAt = time.Time{} // recompute at once
}

func (b *meterBar) closeTool(now time.Time) {
	if b.toolOpen {
		b.toolTotal += now.Sub(b.toolSince)
		b.toolOpen = false
	}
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

func (b *meterBar) compute(now time.Time, working bool, tool string, ctx, window int64) meterData {
	d := meterData{Phase: b.phase(working, tool), Tool: tool, CtxTokens: ctx, CtxWindow: window}
	end := now
	if !working {
		end = b.end
	}
	d.Elapsed = end.Sub(b.start)
	d.Generated = b.genBase + b.lastGen
	d.ToolTotal = b.toolTotal
	if b.toolOpen && working {
		d.ToolTotal += now.Sub(b.toolSince)
	}
	if !b.firstAt.IsZero() {
		d.FirstWord = b.firstAt.Sub(b.start)
		if b.cur.PromptTotal > 0 && d.FirstWord >= tpsMinSpan {
			d.ReadTPS = float64(b.cur.PromptTotal) / d.FirstWord.Seconds()
		}
	}
	switch d.Phase {
	case phaseFinished:
		d.Stale = true
		d.TPS, d.TPSExact = b.finalRate()
		if f := b.final; f != nil {
			// One source: the same numbers as the red line of that reply.
			d.TPS, d.TPSExact = f.TokensPerSecond(), f.TokensPerSecond() > 0
			d.FirstWord = time.Duration(f.FirstMS) * time.Millisecond
		}
	case phaseTool:
		d.Stale = true
		if r, ok := b.tr.rateAt(b.tr.lastAt); ok {
			d.TPS = r
		}
		d.TPSExact = b.cur.GenExact
	default:
		if r, ok := b.tr.rateAt(now); ok {
			d.TPS = r
		}
		d.TPSExact = false
		// The endpoint's own figure is exact, and wins when it reports one.
		if b.cur.GenExact && b.cur.TokPerSec > 0 {
			d.TPS, d.TPSExact = b.cur.TokPerSec, true
		}
	}
	return d
}

// finalRate is the speed of the finished reply, ONE computation: output tokens
// over the time from the first token to the last token. The provider's own
// per-second figure is not used, so the line can never disagree with itself.
func (b *meterBar) finalRate() (float64, bool) {
	return finishedRate(b.genBase+b.lastGen, b.firstAt, b.tr.lastAt, b.cur.GenExact)
}

func finishedRate(tokens int, first, last time.Time, exact bool) (float64, bool) {
	if tokens > 0 && !first.IsZero() && !last.IsZero() {
		if s := last.Sub(first).Seconds(); s >= tpsMinSpan.Seconds() {
			return float64(tokens) / s, exact
		}
	}
	return 0, false
}
