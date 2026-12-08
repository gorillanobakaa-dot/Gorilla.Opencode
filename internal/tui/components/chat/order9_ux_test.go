package chat

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/message"
)

func TestReadClipboardImageAndSummary(t *testing.T) {
	orig := readClipboardImageFunc
	defer func() { readClipboardImageFunc = orig }()

	readClipboardImageFunc = func(ctx context.Context) ([]byte, error) {
		return []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, nil
	}

	att, err := ReadClipboardImage(context.Background())
	if err != nil {
		t.Fatalf("ReadClipboardImage error: %v", err)
	}
	if att == nil || att.MimeType != "image/png" || len(att.Content) == 0 {
		t.Fatalf("unexpected attachment: %+v", att)
	}

	if got := formatPictureAttachmentSummary([]message.Attachment{*att}); !strings.Contains(got, "1 picture attached") {
		t.Errorf("summary = %q, want 1 picture attached", got)
	}
	if got := formatPictureAttachmentSummary([]message.Attachment{*att, *att}); !strings.Contains(got, "2 pictures attached") {
		t.Errorf("summary = %q, want 2 pictures attached", got)
	}
}

func TestRenderTaskChecklistColorAndASCII(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)

	steps := []TaskStep{
		{Title: "Inspect repos", Status: TaskStepDone},
		{Title: "Implement order 9", Status: TaskStepInProgress},
		{Title: "Ship PR", Status: TaskStepPending},
	}

	lipgloss.SetColorProfile(termenv.TrueColor)
	out := ansi.Strip(RenderTaskChecklist(steps, 80))
	for _, want := range []string{"1/3 steps", "✓ Inspect repos", "● Implement order 9", "○ Ship PR"} {
		if !strings.Contains(out, want) {
			t.Errorf("color checklist missing %q:\n%s", want, out)
		}
	}

	lipgloss.SetColorProfile(termenv.Ascii)
	plain := ansi.Strip(RenderTaskChecklist(steps, 80))
	for _, want := range []string{"1/3 steps", "[x] Inspect repos", "[*] Implement order 9", "[ ] Ship PR"} {
		if !strings.Contains(plain, want) {
			t.Errorf("ascii checklist missing %q:\n%s", want, plain)
		}
	}
}
