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
		"streaming": "~92.1 TPS · 18.5K (7%)",
		"tool":      "~92.1 TPS · 18.5K (7%)",
		"finished":  "88.0 TPS · 18.5K (7%)",
	}
	detailed := map[string]string{
		"streaming": "~92.1 TPS · 18.5K (7%) · TTFT 0.8s · tools 12s",
		"tool":      "~92.1 TPS · 18.5K (7%) · TTFT 0.8s · tool Bash · tools 12s",
		"finished":  "88.0 TPS · 18.5K (7%) · TTFT 0.8s · tools 12s",
	}
	for name, d := range meterPhases() {
		for _, w := range []int{80, 120, 160} {
			if got := renderMeter(d, w, "auto"); got != short[name] {
				t.Errorf("%s short at %d: got %q want %q", name, w, got, short[name])
			}
			if got := renderMeter(d, w, "full"); got != detailed[name] {
				t.Errorf("%s detailed at %d: got %q want %q", name, w, got, detailed[name])
			}
			line := ansi.Strip(renderFooterLine(d, w, "auto"))
			if ansi.StringWidth(line) > w {
				t.Errorf("%s footer at %d columns is %d wide", name, w, ansi.StringWidth(line))
			}
			if !strings.Contains(line, short[name]) {
				t.Errorf("%s footer at %d lost its figures: %q", name, w, line)
			}
			// Hint on the left while the model works, none once it is done.
			if hint := strings.HasPrefix(line, meterHint); hint != (d.Phase != phaseFinished) {
				t.Errorf("%s footer at %d: hint=%v in %q", name, w, hint, line)
			}
		}
	}
	// A narrow window drops whole figures from the end, never characters.
	if got := renderMeter(meterPhases()["streaming"], 12, "auto"); got != "~92.1 TPS" {
		t.Errorf("narrow: %q", got)
	}
	if renderMeter(meterData{}, 80, "auto") != "" {
		t.Error("idle meter must be empty")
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
	if got := renderMeter(d, 80, "auto"); !strings.HasPrefix(got, "~") || !strings.HasSuffix(got, "18.5K (19%)") {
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
	// Before any turn: nothing. A new request clears the old values.
	var fresh meterBar
	if d := fresh.Update(t0, false, "", 0, provider.Progress{}, 0, 0); renderMeter(d, 80, "auto") != "" {
		t.Error("idle meter must be empty")
	}
	d = b.Update(t0.Add(11*time.Minute), true, "", 0, provider.Progress{}, 0, 0)
	if d.Phase != phaseReading || d.TPS != 0 {
		t.Errorf("new turn: %+v", d)
	}
}
