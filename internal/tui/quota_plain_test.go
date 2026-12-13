package tui

import (
	"strings"
	"testing"
	"time"
)

// G5.5: one plain sentence under the quota bar.
func TestQuotaPlainSentence(t *testing.T) {
	got := quotaPlainSentence(62, "resets in 16d", time.Unix(0, 0))
	for _, want := range []string{"62% of your allowance is left", "it resets in 16d", "green tip on the bar means plenty"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}
