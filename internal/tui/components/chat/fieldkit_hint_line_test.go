package chat

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/fieldkit"
	"github.com/opencode-ai/opencode/internal/message"
)

// 2026-10-19: the hint reached the model but was never drawn; the owner could
// not see what the model had been shown.
func TestTheFieldkitHintIsDrawnAsOneLine(t *testing.T) {
	hint := func(request string) string {
		h, err := fieldkit.Hint(request, true, true)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	q := "Is my laptop's TV connected over HDMI right now?"
	msg := message.Message{Role: message.User, Parts: []message.ContentPart{
		message.TextContent{Text: q},
		message.TextContent{Text: hint(q)},
	}}
	got := fieldkitHintLine(msg)
	if want := "Fieldkit tools offered to the AI: hdmi-status"; got != want {
		t.Fatalf("line %q, want %q", got, want)
	}
	// a command's name has spaces
	push := message.Message{Role: message.User, Parts: []message.ContentPart{
		message.TextContent{Text: "x"}, message.TextContent{Text: hint("push this branch to github")}}}
	if l := fieldkitHintLine(push); !strings.HasPrefix(l, "Fieldkit tools offered to the AI: ship push, ship") {
		t.Errorf("line %q", l)
	}
	// 2026-10-20: a recipe offered beside the tools is marked as one
	r := "build a Go program for an old Mac on High Sierra 10.13"
	withRecipe := message.Message{Role: message.User, Parts: []message.ContentPart{
		message.TextContent{Text: r},
		message.TextContent{Text: hint(r)},
	}}
	if l := fieldkitHintLine(withRecipe); !strings.Contains(l, "go-binary-for-macos-10-13 (recipe)") {
		t.Errorf("the recipe is not marked in %q", l)
	}
	plain := message.Message{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: q}}}
	if l := fieldkitHintLine(plain); l != "" {
		t.Errorf("a message with no hint drew %q", l)
	}
	// the person's own words are never mistaken for a hint, whatever they say
	own := message.Message{Role: message.User, Parts: []message.ContentPart{
		message.TextContent{Text: "[Gorilla: Fieldkit tools that match\n- fake [x] y"}}}
	if l := fieldkitHintLine(own); l != "" {
		t.Errorf("the person's own text was drawn as a hint: %q", l)
	}
}

func TestARepeatedNameIsShownOnce(t *testing.T) {
	msg := message.Message{Role: message.User, Parts: []message.ContentPart{
		message.TextContent{Text: "firfox bild windos"},
		message.TextContent{Text: fieldkitHintPrefix + " that match]\n- firefox-windows [pipeline] x\n- firefox-windows [build] y\n"},
	}}
	if got, want := fieldkitHintLine(msg), "Fieldkit tools offered to the AI: firefox-windows"; got != want {
		t.Fatalf("line %q, want %q", got, want)
	}
}
