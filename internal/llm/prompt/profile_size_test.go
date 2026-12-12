package prompt

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

// A smaller profile must send a much smaller section text and still carry the
// tool and honesty rules. A profile filters prompt text only: tool schemas,
// view (TXT, JSON, images by OCR) included, are the same on every profile.
func TestSmallerProfilesShrinkThePromptAndKeepTheRules(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	invalidateSections()
	const model = "profile-size-test"
	t.Cleanup(func() { _, _ = config.StepPromptProfile(model, +2) })

	sizes := []int{len(assembleCoderPrompt(model))}
	for _, name := range []string{config.ProfileCompact, config.ProfileMinimal} {
		if got, err := config.StepPromptProfile(model, -1); err != nil || got != name {
			t.Fatalf("step down: %q %v, want %q", got, err, name)
		}
		text := assembleCoderPrompt(model)
		sizes = append(sizes, len(text))
		for _, header := range []string{"# precedence", "# scope", "# honesty", "# tools"} {
			if !strings.Contains(text, header) {
				t.Errorf("%s lost %q", name, header)
			}
		}
	}
	t.Logf("section bytes full/compact/minimal: %v", sizes)
	if sizes[1]*10 > sizes[0]*9 { // P54: the full prompt is already tiny, so compact need only be clearly smaller
		t.Errorf("compact %d is not at least a tenth smaller than full %d", sizes[1], sizes[0])
	}
	if sizes[2] >= sizes[1] {
		t.Errorf("minimal %d is not smaller than compact %d", sizes[2], sizes[1])
	}
}
