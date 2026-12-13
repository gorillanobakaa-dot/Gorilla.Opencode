package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/message"
)

func TestRenderMarkdownTableSizesToContentAndKeepsHeaders(t *testing.T) {
	md := "| Name | Role | Age | Weight | Favorite activity |\n" +
		"| --- | --- | ---: | ---: | --- |\n" +
		"| Boma | Silverback | 28 | 180 kg | Watching the forest |\n" +
		"| Nia | Adult | 19 | 95 kg | Gathering fruit |"

	got, ok := renderMarkdownTable(md, 200)
	if !ok {
		t.Fatal("expected markdown table to be recognized")
	}
	plain := ansi.Strip(got)
	for _, want := range []string{"Name", "Role", "Age", "Weight", "Favorite activity", "180 kg"} {
		if !strings.Contains(plain, want) {
			t.Errorf("table missing %q:\n%s", want, plain)
		}
	}
	// Owner 2026-12-13: the columns spread over the whole width, with vertical
	// rules between them and one rule under the header.
	lines := strings.Split(plain, "\n")
	if w := lipgloss.Width(lines[0]); w != 200 {
		t.Errorf("table is %d cols wide, want 200:\n%s", w, plain)
	}
	// The rules stay ASCII: box-drawing characters are ambiguous-width and
	// banned in anything that draws (internal/tui/styles/ascii_test.go).
	if strings.ContainsAny(plain, "│─┼") {
		t.Errorf("table uses box-drawing characters:\n%s", plain)
	}
	if !strings.Contains(lines[0], " | ") || !strings.Contains(lines[1], "-+-") || rulesUnderHeader(lines) != 1 {
		t.Errorf("want vertical rules and one rule under the header:\n%s", plain)
	}
	// The same at a narrow width, at any size.
	for _, w := range []int{60, 40} {
		narrow, _ := renderMarkdownTable(md, w)
		for _, l := range strings.Split(ansi.Strip(narrow), "\n") {
			if lipgloss.Width(l) > w {
				t.Errorf("width %d: row is %d cols: %q", w, lipgloss.Width(l), l)
			}
		}
	}
}

func TestStepMarkerCirclesInColorAndASCIIInPlain(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)

	lipgloss.SetColorProfile(termenv.TrueColor)
	if got := stepMarker("ok"); got != "●" {
		t.Errorf("ok marker in TrueColor = %q, want ●", got)
	}
	if got := stepMarker("fail"); got != "●" {
		t.Errorf("fail marker in TrueColor = %q, want ●", got)
	}
	if got := stepMarker("thought"); got != "○" {
		t.Errorf("thought marker in TrueColor = %q, want ○", got)
	}

	lipgloss.SetColorProfile(termenv.Ascii)
	if got := stepMarker("ok"); got != "*" {
		t.Errorf("ok marker in Ascii = %q, want *", got)
	}
	if got := stepMarker("fail"); got != "x" {
		t.Errorf("fail marker in Ascii = %q, want x", got)
	}
	if got := stepMarker("thought"); got != "o" {
		t.Errorf("thought marker in Ascii = %q, want o", got)
	}
}

func TestFormatLiveGorillaLineThreePartsAndTruncation(t *testing.T) {
	got := formatLiveGorillaLine("Waiting for tool response", "running: go test ./...", 21*time.Second, 120)
	for _, want := range []string{"🦍", "Gorilla is analyzing this... with science...", "running: go test ./...", "21s"} {
		if !strings.Contains(got, want) {
			t.Errorf("live line missing %q: %q", want, got)
		}
	}

	think := formatLiveGorillaLine("Thinking...", "", 8*time.Second, 120)
	if !strings.Contains(think, "🦍 Gorilla is thinking... (hard job)") || !strings.Contains(think, "8s") {
		t.Errorf("thinking live line = %q", think)
	}

	// Narrow width: time must stay visible and total width <= maxWidth.
	narrow := formatLiveGorillaLine("Waiting for tool response", "running: very long command that will not fit", 42*time.Second, 40)
	if !strings.Contains(narrow, "42s") {
		t.Errorf("narrow live line dropped time: %q", narrow)
	}
	if w := lipgloss.Width(narrow); w > 40 {
		t.Errorf("narrow live line width %d > 40: %q", w, narrow)
	}
}

func TestRenderThoughtStepNormalViewIncludesGorillaAndHardJob(t *testing.T) {
	msg := message.Message{
		Role:      message.Assistant,
		CreatedAt: 1000,
		Parts: []message.ContentPart{
			message.ReasoningContent{Thinking: "Checking the layout tests"},
			message.Finish{Reason: message.FinishReasonEndTurn, Time: 1019},
		},
	}
	got := ansi.Strip(renderThoughtStep(msg, 120))
	for _, want := range []string{"🦍", "Thought", "19s", "hard job...", "💪"} {
		if !strings.Contains(got, want) {
			t.Errorf("thought step missing %q: %q", want, got)
		}
	}
}

func TestIsFirstToolTurnInQuestion(t *testing.T) {
	msgs := []message.Message{
		{Role: message.User},
		{Role: message.Assistant, Parts: []message.ContentPart{message.ToolCall{ID: "1", Name: "view"}}},
		{Role: message.Assistant, Parts: []message.ContentPart{message.ToolCall{ID: "2", Name: "view"}}},
	}
	if !isFirstToolTurnInQuestion(1, msgs) {
		t.Error("index 1 should be the first tool turn in question")
	}
	if isFirstToolTurnInQuestion(2, msgs) {
		t.Error("index 2 should NOT be the first tool turn in question")
	}
}

// rulesUnderHeader counts the lines that are a header rule ("---+---"): one per
// table, however many columns it has.
func rulesUnderHeader(lines []string) int {
	n := 0
	for _, l := range lines {
		if strings.Contains(l, "-+-") && strings.Trim(strings.TrimSpace(l), "-+") == "" {
			n++
		}
	}
	return n
}
