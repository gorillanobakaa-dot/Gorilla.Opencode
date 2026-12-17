package dialog

import (
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
)

// P54 golden tests: the model-change dialog with the owner's real model names
// (screenshot 13:49). A name with its provider is one unit; the provider is
// said once; the whole dialog fits without scrolling.

func goldenMoves(t *testing.T) []config.AgentModelMove {
	t.Helper()
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	from := models.ModelID("local.test/gpt-63-astra")
	to := models.ModelID("local.test/gpt-62-astra")
	registerAt(t, from, "GPT-6.3-Astra (ChatGPT sign-in)", models.ProviderLocal, 15, 75)
	registerAt(t, to, "GPT-6.2-Astra (ChatGPT sign-in)", models.ProviderLocal, 5, 25)
	return []config.AgentModelMove{
		{Agent: config.AgentTitle, From: from, To: to},
		{Agent: config.AgentSummarizer, From: from, To: to},
		{Agent: config.AgentTask, From: from, To: to},
		{Agent: config.AgentResearch, From: from, To: to},
	}
}

var loneHyphen = regexp.MustCompile(`(^|\s)-(\s|$)`)

// brokenLines reports every line that splits a name or a provider.
func brokenLines(view string) []string {
	var bad []string
	for _, l := range strings.Split(ansi.Strip(view), "\n") {
		in := strings.Trim(strings.TrimSpace(l), "│╭╮╰╯─ ")
		if strings.HasSuffix(in, "sign") || strings.HasSuffix(in, "sign-") ||
			strings.HasPrefix(in, "in)") || strings.HasPrefix(in, "-in)") ||
			(loneHyphen.MatchString(in) && !strings.Contains(in, " - ")) {
			bad = append(bad, l)
		}
		if strings.HasSuffix(in, "GPT-") || strings.HasSuffix(in, "Astra") && strings.Contains(in, "->") && strings.HasSuffix(in, "->") {
			bad = append(bad, l)
		}
	}
	return bad
}

func TestGoldenModelChangeDialogNeverBreaksANameAndFits(t *testing.T) {
	moves := goldenMoves(t)
	for _, sz := range [][2]int{{100, 30}, {80, 24}, {240, 60}} {
		d, _ := NewModelFollowDialogCmp(moves).Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		view := d.(ModelFollowDialogCmp).View()
		plain := ansi.Strip(view)
		if bad := brokenLines(view); len(bad) > 0 {
			t.Errorf("%dx%d: a name is broken: %q\n%s", sz[0], sz[1], bad, plain)
		}
		if !strings.Contains(plain, "GPT-6.3-Astra -> GPT-6.2-Astra") {
			t.Errorf("%dx%d: the move is not one line:\n%s", sz[0], sz[1], plain)
		}
		if strings.Count(plain, "ChatGPT sign-in") != 1 || !strings.Contains(plain, "all on ChatGPT sign-in") {
			t.Errorf("%dx%d: the provider must be said once, as 'all on ChatGPT sign-in':\n%s", sz[0], sz[1], plain)
		}
		if h := len(strings.Split(plain, "\n")); h > sz[1]-reservedRows {
			t.Errorf("%dx%d: box is %d rows, only %d fit", sz[0], sz[1], h, sz[1]-reservedRows)
		}
		if !strings.Contains(plain, "times") || !strings.Contains(plain, "put it back") {
			t.Errorf("%dx%d: verdict or keys missing:\n%s", sz[0], sz[1], plain)
		}
	}
}

// The check must be able to fail: a name cut at the hyphen is reported.
func TestGoldenBrokenNameDetectorCanFail(t *testing.T) {
	for _, bad := range []string{"  all on ChatGPT sign\n  -\n  in)", "x (ChatGPT sign", "in) GPT"} {
		if len(brokenLines(bad)) == 0 {
			t.Errorf("detector accepted %q", bad)
		}
	}
	if len(brokenLines("all on ChatGPT sign-in\nGPT-6.3-Astra -> GPT-6.2-Astra")) != 0 {
		t.Error("detector rejected a fine screen")
	}
}

func TestUnitNamesNeverWrap(t *testing.T) {
	text := "all 4 jobs: " + unit("GPT-6.3-Astra") + " -> " + unit("GPT-6.2-Astra (ChatGPT sign-in)")
	for _, w := range []int{20, 30, 44} {
		for _, l := range wrapWords(text, w) {
			if strings.Count(l, "-") > 0 && !strings.Contains(l, "GPT-6.") && !strings.Contains(l, "->") {
				t.Errorf("width %d: name split in %q", w, l)
			}
		}
	}
}
