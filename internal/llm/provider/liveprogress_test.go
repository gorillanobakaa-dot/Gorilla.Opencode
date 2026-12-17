package provider

import (
	"testing"
	"time"
)

func TestProgressReadsLlamaCppPromptProgressAndTimings(t *testing.T) {
	progressBegin(900) // a guess from the body size
	if p := CurrentProgress(); !p.Active || p.PromptTotal != 900 || p.PromptExact || p.PromptDone != -1 {
		t.Fatalf("start: %+v", p)
	}
	progressChunk(`{"choices":[],"prompt_progress":{"total":3000,"cache":1000,"processed":1500,"time_ms":900}}`)
	if p := CurrentProgress(); p.PromptTotal != 3000 || p.PromptDone != 1500 || !p.PromptExact {
		t.Fatalf("prompt progress: %+v", p)
	}
	t0 := time.Now()
	for i := 0; i < 20; i++ {
		progressDelta(t0.Add(time.Duration(i) * 200 * time.Millisecond))
	}
	if p := CurrentProgress(); p.Generated != 20 || p.GenExact || p.TokPerSec <= 0 {
		t.Fatalf("counted deltas are an estimate with a speed: %+v", p)
	}
	progressChunk(`{"choices":[],"timings":{"predicted_n":37,"predicted_per_second":8.5}}`)
	progressDelta(t0.Add(10 * time.Second))
	if p := CurrentProgress(); p.Generated != 37 || !p.GenExact || p.TokPerSec != 8.5 {
		t.Fatalf("timings are exact and stop the counting: %+v", p)
	}
	progressEnd()
	if CurrentProgress().Active {
		t.Error("still active after the stream ended")
	}
}

func TestProgressIgnoresChunksWithoutProgressFields(t *testing.T) {
	progressBegin(0)
	progressChunk(`{"choices":[{"delta":{"content":"hi"}}]}`)
	progressChunk(`not json "timings"`)
	if p := CurrentProgress(); p.PromptExact || p.GenExact {
		t.Fatalf("%+v", p)
	}
	progressUsage(12)
	if p := CurrentProgress(); p.Generated != 12 || !p.GenExact {
		t.Fatalf("usage: %+v", p)
	}
	progressEnd()
}
