package agent

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

func TestSlowLocalText(t *testing.T) {
	s := message.Speed{FirstMS: 312_000, StreamMS: 30_000, OutputTokens: 151}
	if !isSlowLocal(s) {
		t.Fatal("5 tok/s must count as slow")
	}
	if isSlowLocal(message.Speed{FirstMS: 800, StreamMS: 1000, OutputTokens: 60}) {
		t.Fatal("fast model flagged")
	}
	got := slowLocalText("Qwen4 35B", s, 16<<30, 8, "")
	for _, w := range []string{"not stuck", "16 GB", "Qwen3 9B", "Gemma 4", "Nothing was changed"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
	if paramsBillions("Qwen4 35B") != 35 || paramsBillions("gemma-3-270m") != 0 {
		t.Error("paramsBillions")
	}
}
