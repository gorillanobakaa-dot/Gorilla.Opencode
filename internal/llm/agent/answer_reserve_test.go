package agent

import "testing"

// G5.6: the threshold shown is the one in force, and a small window does not
// give a quarter of itself to the answer.
func TestAnswerReserveAndSummaryLine(t *testing.T) {
	for _, c := range []struct{ window, max, want int64 }{
		{32768, 8192, 4096},
		{65536, 20000, 8192},
		{8192, 8192, 2048},
		{200000, 64000, 50000},
		{32768, 1000, 1000},
		{0, 8192, 8192},
	} {
		if got := AnswerReserve(c.window, c.max); got != c.want {
			t.Errorf("AnswerReserve(%d, %d) = %d, want %d", c.window, c.max, got, c.want)
		}
	}
	rep := ContextUsageReport{AutoCompactEnabled: true, AutoCompactAt: 27852, AutoCompactMaxTokens: 150000}
	if got, want := SummaryLine(rep), "Auto-summary at 27,852 tokens (85% of this window)"; got != want {
		t.Errorf("got %q want %q", got, want)
	}
	rep.AutoCompactAt = 150000
	if got, want := SummaryLine(rep), "Auto-summary at 150,000 tokens (your limit autoCompactMaxTokens in config.json)"; got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
