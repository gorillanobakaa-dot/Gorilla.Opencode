package agent

import "testing"

// G5.3: the session line is plain words, not "32 req | new 23480 | ...".
func TestSessionLinesPlainWords(t *testing.T) {
	got := SessionLines(SessionSpendSummary{
		Requests: 32, NewInput: 23480, IsSubscription: true, UsageReported: true, ResentPercent: 96,
	})
	want := []string{
		"This session: 32 requests. Cost: covered by your plan (no per-token charge).",
		"Last request: new text sent: 23,480 tokens. Earlier text the server re-used from its cache: not reported by this server (so this is not zero). Thinking tokens: not reported.",
		"96% of what was sent was the earlier conversation sent again; /compact or /clear cuts that.",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines: %q", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i, got[i], want[i])
		}
	}
}
