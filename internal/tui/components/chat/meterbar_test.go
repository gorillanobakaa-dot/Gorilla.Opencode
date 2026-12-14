package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/provider"
)

func meterPhases() map[string]meterData {
	return map[string]meterData{
		"reading": {Phase: phaseReading, PromptTotal: 3000, PromptDone: 1200, PromptExact: true,
			ReadRate: 400, ReadExact: true, TurnTokens: 3000, SessionTokens: 55000, Elapsed: 3 * time.Second},
		"writing": {Phase: phaseWriting, PromptTotal: 3000, PromptDone: 3000, PromptExact: true,
			ReadRate: 400, ReadExact: true, Generated: 85, WriteRate: 21, TurnTokens: 3085, SessionTokens: 55085,
			FirstWord: 7 * time.Second, Elapsed: 12 * time.Second},
		"tool": {Phase: phaseTool, Tool: "Bash", ToolTime: 30 * time.Second, PromptTotal: 3000, PromptDone: 3000,
			PromptExact: true, ReadRate: 400, ReadExact: true, Generated: 85, GenExact: true, WriteRate: 21,
			TurnTokens: 3085, SessionTokens: 55085, FirstWord: 7 * time.Second, Elapsed: 45 * time.Second},
		"finished": {Phase: phaseFinished, PromptTotal: 3000, PromptDone: 3000, PromptExact: true,
			ReadRate: 400, ReadExact: true, Generated: 120, GenExact: true, WriteRate: 20, TurnTokens: 3120,
			SessionTokens: 55120, FirstWord: 7 * time.Second, Elapsed: 52 * time.Second},
	}
}

// G5.1: golden lines at 80, 120 and 160 columns for each phase.
func TestMeterGolden(t *testing.T) {
	golden := map[string][3]string{
		"reading": {
			"R 1200/3000 400 tok/s | T 3000 | S 55.0k | 3s",
			"reading 1200/3000 tokens, 400 tok/s | turn 3000 tokens | session 55000 tokens | elapsed 3s",
			"reading 1200/3000 tokens, 400 tok/s | turn 3000 tokens | session 55000 tokens | elapsed 3s",
		},
		"writing": {
			"W ~85 ~21.0 tok/s | R 3000 400 tok/s | T 3085 | S 55.1k | 1st 7s | 12s",
			"writing ~85 tokens, ~21.0 tok/s | read 3000 tokens, 400 tok/s | turn 3085 tokens | first word 7s | elapsed 12s",
			"writing ~85 tokens, ~21.0 tok/s | read 3000 tokens, 400 tok/s | turn 3085 tokens | session 55085 tokens | first word 7s | elapsed 12s",
		},
		"tool": {
			"tool Bash 30s | R 3000 400 tok/s | W 85 21.0 tok/s | T 3085 | 1st 7s | 45s",
			"tool Bash 30s | read 3000 tokens, 400 tok/s | wrote 85 tokens, 21.0 tok/s | first word 7s | elapsed 45s",
			"tool Bash 30s | read 3000 tokens, 400 tok/s | wrote 85 tokens, 21.0 tok/s | turn 3085 tokens | session 55085 tokens | first word 7s | elapsed 45s",
		},
		"finished": {
			"R 3000 400 tok/s | W 120 20.0 tok/s | T 3120 | S 55.1k | 1st 7s | 52s",
			"read 3000 tokens, 400 tok/s | wrote 120 tokens, 20.0 tok/s | turn 3120 tokens | first word 7s | elapsed 52s",
			"read 3000 tokens, 400 tok/s | wrote 120 tokens, 20.0 tok/s | turn 3120 tokens | session 55120 tokens | first word 7s | elapsed 52s",
		},
	}
	for name, d := range meterPhases() {
		for i, w := range []int{80, 120, 160} {
			got := renderMeter(d, w, "auto")
			if got != golden[name][i] {
				t.Errorf("%s at %d columns:\n got %q\nwant %q", name, w, got, golden[name][i])
			}
			if ansi.StringWidth(got) > w {
				t.Errorf("%s at %d columns is %d wide", name, w, ansi.StringWidth(got))
			}
		}
	}
}

// Never wider than the window, one line, and every piece is a whole figure.
func TestMeterNeverWrapsOrCutsANumber(t *testing.T) {
	for name, d := range meterPhases() {
		whole := map[string]bool{}
		for _, full := range []bool{true, false} {
			for _, s := range d.segments(full) {
				whole[s.text] = true
			}
		}
		for _, style := range []string{"auto", "compact", "full"} {
			for w := 30; w <= 200; w++ {
				got := renderMeter(d, w, style)
				if strings.Contains(got, "\n") || ansi.StringWidth(got) > w {
					t.Fatalf("%s/%s at %d: %q", name, style, w, got)
				}
				for _, part := range strings.Split(got, meterSep) {
					if !whole[part] && w >= 60 {
						t.Fatalf("%s/%s at %d: %q is not a whole figure", name, style, w, part)
					}
				}
			}
		}
	}
}

// The meter is present while a tool runs and the last values stay after the turn.
func TestMeterBarToolAndFinished(t *testing.T) {
	var b meterBar
	t0 := time.Unix(1000, 0)
	snap := provider.Progress{Active: true, Since: t0, PromptTotal: 3000, PromptDone: 3000, PromptExact: true,
		Generated: 85, GenExact: true, TokPerSec: 21}
	b.Update(t0, true, "", 0, provider.Progress{Active: true, Since: t0, PromptTotal: 3000, PromptDone: -1}, 50000)
	d := b.Update(t0.Add(8*time.Second), true, "", 0, snap, 50000)
	if d.Phase != phaseWriting || d.FirstWord != 8*time.Second {
		t.Fatalf("writing: %+v", d)
	}
	// The request ended and a tool runs: no active stream, the meter is still there.
	snap.Active = false
	d = b.Update(t0.Add(20*time.Second), true, "Bash", 4*time.Second, snap, 50000)
	if d.Phase != phaseTool {
		t.Fatalf("tool: %+v", d)
	}
	line := renderMeter(d, 80, "auto")
	if !strings.Contains(line, "tool Bash 4s") || !strings.Contains(line, "W 85") || !strings.Contains(line, "20s") {
		t.Errorf("meter missing while a tool runs: %q", line)
	}
	if d.TurnTokens != 3085 || d.SessionTokens != 53085 {
		t.Errorf("totals: turn %d session %d", d.TurnTokens, d.SessionTokens)
	}
	// Turn over: values stay, elapsed stops.
	fin := b.Update(t0.Add(30*time.Second), false, "", 0, snap, 53085)
	later := b.Update(t0.Add(10*time.Minute), false, "", 0, snap, 53085)
	if fin.Phase != phaseFinished || later != fin || later.Elapsed != 30*time.Second {
		t.Errorf("finished must keep its values:\n %+v\n %+v", fin, later)
	}
	if renderMeter(later, 80, "auto") == "" {
		t.Error("finished line empty")
	}
	// Before any turn: nothing.
	var fresh meterBar
	if d := fresh.Update(t0, false, "", 0, provider.Progress{}, 0); renderMeter(d, 80, "auto") != "" {
		t.Error("idle meter must be empty")
	}
	// A new request clears the old values.
	d = b.Update(t0.Add(11*time.Minute), true, "", 0, provider.Progress{}, 53085)
	if d.Phase != phaseReading || d.TurnTokens != 0 {
		t.Errorf("new turn: %+v", d)
	}
}
