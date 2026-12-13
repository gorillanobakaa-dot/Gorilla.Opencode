package core

import (
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/tui/util"
)

func TestPlainToastTakesOffEmojiFrameAndJoinsLines(t *testing.T) {
	cases := map[string]string{
		"⚠️  Rate limit hit ⚠️": "Rate limit hit",
		"\U0001F680 Done\n\nnext line ✅":       "Done next line",
		"Copied 100% to clipboard":                  "Copied 100% to clipboard",
		"mid ⚠ stays":                          "mid ⚠ stays",
		"⚠️":                              "⚠️",
	}
	for in, want := range cases {
		if got := plainToast(in); got != want {
			t.Errorf("plainToast(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIdenticalFramedToastsMergeWithCount(t *testing.T) {
	var model interface{} = statusCmp{messageTTL: 10 * time.Second}
	for _, msg := range []string{"⚠️ Slow ⚠️", "Slow", "\U0001F680 Slow"} {
		updated, _ := model.(statusCmp).Update(util.InfoMsg{Type: util.InfoTypeInfo, Msg: msg})
		model = updated
	}
	if got := model.(statusCmp).shownMessage(); got != "(x3) Slow" {
		t.Errorf("shown %q, want \"(x3) Slow\"", got)
	}
}
