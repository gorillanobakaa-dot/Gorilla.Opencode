package tui

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
)

// After a ChatGPT sign-in the line must name ChatGPT, never Gemini.
func TestLoginMessageNamesTheProviderSignedInTo(t *testing.T) {
	got := loginDoneMessage(loginResultMsg{Email: "a@b.c", Provider: models.ProviderChatGPT, Plan: "plus", Models: 9})
	if !strings.Contains(got, "ChatGPT") || strings.Contains(got, "Gemini") {
		t.Fatalf("ChatGPT sign-in message names the wrong provider: %q", got)
	}
	if !strings.Contains(got, "plus") || !strings.Contains(got, "9 models") {
		t.Fatalf("plan and model count missing: %q", got)
	}
	if strings.Contains(got, "Free plan") {
		t.Fatalf("paid plan got the free-plan warning: %q", got)
	}
	if g := loginDoneMessage(loginResultMsg{Email: "a@b.c"}); !strings.Contains(g, "Gemini Code Assist") {
		t.Fatalf("Gemini sign-in message lost its provider: %q", g)
	}
}

// A Free account lists fewer models; the message must say why.
func TestLoginMessageExplainsFreePlan(t *testing.T) {
	got := loginDoneMessage(loginResultMsg{Provider: models.ProviderChatGPT, Plan: "free", Models: 2})
	if !strings.Contains(got, "Free plan") || !strings.Contains(got, "different account") {
		t.Fatalf("free-plan explanation missing: %q", got)
	}
}

func TestLoginProviderArg(t *testing.T) {
	for in, want := range map[string]models.ModelProvider{
		"chatgpt": models.ProviderChatGPT, " ChatGPT ": models.ProviderChatGPT,
		"gemini": models.ProviderGeminiCA, "": "", "x": "",
	} {
		if got := loginProviderArg(in); got != want {
			t.Errorf("loginProviderArg(%q) = %q, want %q", in, got, want)
		}
	}
}
