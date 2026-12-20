package chat

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/provider"
)

func meterPhases() map[string]meterData {
	return map[string]meterData{
		"streaming": {Phase: phaseWriting, TPS: 92.14, CtxTokens: 18500, CtxWindow: 264000,
			FirstWord: 800 * time.Millisecond, ToolTotal: 12 * time.Second},
		"tool": {Phase: phaseTool, Stale: true, TPS: 92.14, Tool: "Bash", CtxTokens: 18500, CtxWindow: 264000,
			FirstWord: 800 * time.Millisecond, ToolTotal: 12 * time.Second},
		"finished": {Phase: phaseFinished, Stale: true, TPS: 88.0, TPSExact: true, CtxTokens: 18500, CtxWindow: 264000,
			FirstWord: 800 * time.Millisecond, ToolTotal: 12 * time.Second},
	}
}

func TestMeterGolden(t *testing.T) {
	short := map[string]string{
		"streaming": "Writing speed: about 92 tokens/s | AI memory used: 18.5K of 264.0K (7%) | First word after 0.8 s",
		"tool":      "Writing speed: about 92 tokens/s | AI memory used: 18.5K of 264.0K (7%) | First word after 0.8 s",
		"finished":  "Writing speed: 88 tokens/s | AI memory used: 18.5K of 264.0K (7%) | First word after 0.8 s",
	}
	detailed := map[string]string{
		"streaming": short["streaming"] + " | Tool time: 12s",
		"tool":      short["tool"] + " | Running tool: Bash | Tool time: 12s",
		"finished":  short["finished"] + " | Tool time: 12s",
	}
	for name, d := range meterPhases() {
		for _, w := range []int{80, 120, 160} {
			want := fitTo(short[name], w)
			if w == 80 { // memory shortens first, then the line still fits
				want = strings.Replace(short[name], "AI memory used: 18.5K of 264.0K (7%)", "Memory: 18.5K (7%)", 1)
			}
			if got := renderMeter(d, w, "auto"); got != want {
				t.Errorf("%s short at %d: got %q want %q", name, w, got, want)
			}
			if got := renderMeter(d, w, "full"); ansi.StringWidth(got) > w || !strings.Contains(got, "Writing speed: ") {
				t.Errorf("%s detailed at %d: %q", name, w, got)
			}
			if w == 160 {
				if got := renderMeter(d, w, "full"); got != detailed[name] {
					t.Errorf("%s detailed at 160: got %q want %q", name, got, detailed[name])
				}
			}
			line := ansi.Strip(renderFooterLine(d, w, "auto", "/home/me/project"))
			if ansi.StringWidth(line) != w {
				t.Errorf("%s bar at %d columns is %d wide", name, w, ansi.StringWidth(line))
			}
			if !strings.HasPrefix(line, want) {
				t.Errorf("%s bar at %d: figures must stay on the left: %q", name, w, line)
			}
			if w >= 120 && !strings.Contains(line, "/home/me/project") {
				t.Errorf("%s bar at %d lost the folder: %q", name, w, line)
			}
		}
	}
	// A narrow window shortens, then drops whole figures from the end; the
	// writing speed always stays.
	if got := renderMeter(meterPhases()["streaming"], 40, "auto"); got != "Writing speed: about 92 tokens/s" {
		t.Errorf("narrow: %q", got)
	}
	// Idle: still on screen, reading 0.
	if got := renderMeter(meterData{}, 80, "auto"); got != "Writing speed: 0 tokens/s" {
		t.Errorf("idle meter: %q", got)
	}
	// An idle bar before any turn keeps the memory figure and a 0 speed.
	var idle meterBar
	if d := idle.Update(time.Unix(1, 0), false, "", 0, provider.Progress{}, 0, 0); !strings.Contains(renderMeter(d, 80, "auto"), "Writing speed: 0 tokens/s") {
		t.Error("idle bar must read 0")
	}
}

func approx(a, b float64) bool { return math.Abs(a-b) < 0.01*b }

// The first chunk must not produce a spike, and a stalled stream must fall.
func TestTPSTrackerNoSpikeAndFallsOnStall(t *testing.T) {
	var tr tpsTracker
	t0 := time.Unix(1000, 0)
	tr.record(50, t0) // opening chunk: no known interval
	if _, ok := tr.rateAt(t0); ok {
		t.Error("a rate before any interval is measurable")
	}
	if r, ok := tr.rateAt(t0.Add(time.Second)); ok && r > 1 {
		t.Errorf("first chunk spiked: %.1f", r)
	}
	for i := 1; i <= 10; i++ { // 10 tokens every 100 ms = 100 TPS
		tr.record(10, t0.Add(time.Duration(i)*100*time.Millisecond))
	}
	end := t0.Add(time.Second)
	r, ok := tr.rateAt(end)
	if !ok || !approx(r, 100) {
		t.Fatalf("steady rate: %.1f ok=%v", r, ok)
	}
	later, _ := tr.rateAt(end.Add(5 * time.Second))
	if later >= r/2 {
		t.Errorf("a quiet stream must fall: %.1f -> %.1f", r, later)
	}
	// Old chunks leave the 15 s window.
	tr.record(10, end.Add(40*time.Second))
	if len(tr.entries) != 1 {
		t.Errorf("window kept %d entries", len(tr.entries))
	}
}

func TestMeterBarStreamingToolAndFinished(t *testing.T) {
	var b meterBar
	t0 := time.Unix(2000, 0)
	snap := provider.Progress{Active: true, Since: t0}
	b.Update(t0, true, "", 0, snap, 0, 100000)
	// 20 tokens every 200 ms = 100 TPS, estimated.
	var d meterData
	for i := 1; i <= 10; i++ {
		snap.Generated = 20 * i
		d = b.Update(t0.Add(time.Duration(i)*200*time.Millisecond), true, "", 0, snap, 18500, 100000)
	}
	if d.Phase != phaseWriting || d.TPSExact || d.TPS < 80 || d.TPS > 120 {
		t.Fatalf("streaming: %+v", d)
	}
	if got := renderMeter(d, 80, "auto"); !strings.HasPrefix(got, "Writing speed: about ") || !strings.Contains(got, "18.5K (19%)") {
		t.Errorf("streaming line: %q", got)
	}
	// A tool runs: the stream is closed, the last figure stays (dim), never elapsed.
	snap.Active = false
	tool := b.Update(t0.Add(5*time.Second), true, "Bash", 3*time.Second, snap, 18500, 100000)
	if tool.Phase != phaseTool || !tool.Stale || tool.TPS < 80 {
		t.Fatalf("tool phase must keep the last figure: %+v", tool)
	}
	// The turn ends with the provider's exact count: "~" is dropped.
	snap.GenExact, snap.Generated = true, 200
	fin := b.Update(t0.Add(30*time.Second), false, "", 0, snap, 18500, 100000)
	if fin.Phase != phaseFinished || !fin.TPSExact || fin.TPS <= 0 {
		t.Fatalf("finished: %+v -> %q", fin, renderMeter(fin, 80, "auto"))
	}
	if strings.Contains(renderMeter(fin, 80, "auto"), "~") {
		t.Error("finished figure must be exact")
	}
	if later := b.Update(t0.Add(10*time.Minute), false, "", 0, snap, 18500, 100000); later != fin {
		t.Errorf("finished must keep its values:\n %+v\n %+v", fin, later)
	}
	// Before any turn: the bar stays, reading 0. A new request clears the old values.
	var fresh meterBar
	if d := fresh.Update(t0, false, "", 0, provider.Progress{}, 0, 0); renderMeter(d, 80, "auto") != "Writing speed: 0 tokens/s" {
		t.Error("idle meter must read 0")
	}
	d = b.Update(t0.Add(11*time.Minute), true, "", 0, provider.Progress{}, 0, 0)
	if d.Phase != phaseReading || d.TPS != 0 {
		t.Errorf("new turn: %+v", d)
	}
}

// fitTo drops whole figures from the end until the line fits, like renderMeter.
func fitTo(s string, w int) string {
	for ansi.StringWidth(s) > w {
		i := strings.LastIndex(s, " | ")
		if i < 0 {
			return s
		}
		s = s[:i]
	}
	return s
}

func TestFooterIsNormalColourNeverFaint(t *testing.T) {
	for name, d := range meterPhases() {
		if got := renderFooterLine(d, 160, "auto", ""); strings.Contains(got, "\x1b[2m") {
			t.Errorf("%s footer is faint: %q", name, got)
		}
	}
	if strings.Contains(meterPhases()["finished"].text(true, 0), "TPS") {
		t.Error("jargon TPS must not appear")
	}
}

// The owner's screenshot: 1375 tokens, first word after 8.4 s, 14 s in all. The
// old code showed the provider's figure (6.79) while the status bar said 279.8.
// Now ONE rule: tokens / (last token - first token).
func TestFinishedRateIsOneComputation(t *testing.T) {
	var b meterBar
	t0 := time.Unix(3000, 0)
	snap := provider.Progress{Active: true, Since: t0, GenExact: true, TokPerSec: 6.79, PromptTotal: 2900}
	b.Update(t0, true, "", 0, snap, 2900, 1000000)
	snap.Generated = 1
	b.Update(t0.Add(8400*time.Millisecond), true, "", 0, snap, 2900, 1000000)
	snap.Generated = 1375
	b.Update(t0.Add(14*time.Second), true, "", 0, snap, 2900, 1000000)
	fin := b.Update(t0.Add(15*time.Second), false, "", 0, snap, 2900, 1000000)
	want := 1375 / 5.6
	if fin.TPS < want-1 || fin.TPS > want+1 {
		t.Fatalf("finished rate %.2f, want %.2f (6.79 is the provider figure)", fin.TPS, want)
	}
	line := renderMeter(fin, 200, "auto")
	for _, w := range []string{"Writing speed: 246 tokens/s", "Reading speed: 345 tokens/s", "First word after 8.4 s", "AI memory used: 2.9K of 1.0M (0%)"} {
		if !strings.Contains(line, w) {
			t.Errorf("line %q lacks %q", line, w)
		}
	}
}

// G17.14: in a narrow window the speed line loses whole words, never part of one.
func TestRenderMeterNarrowNeverCutsAWord(t *testing.T) {
	d := meterData{}
	words := map[string]bool{}
	for _, w := range strings.Fields(renderMeter(d, 80, "auto")) {
		words[w] = true
	}
	for width := 1; width <= 60; width++ {
		got := renderMeter(d, width, "auto")
		for _, w := range strings.Fields(got) {
			if !words[w] {
				t.Fatalf("width %d: %q cut the word %q", width, got, w)
			}
		}
	}
}
