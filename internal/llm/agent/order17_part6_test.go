package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
)

func TestOrder17_Part6_2_SmallProfileSettingAndEnv(t *testing.T) {
	isolateConfigDir(t)
	t.Setenv(smallProfileEnv, "")

	if config.SmallProfileEnabled() {
		t.Fatal("smallProfile must default to OFF")
	}
	if smallProfileOn() {
		t.Fatal("smallProfileOn must be false when both setting and env are off")
	}

	// Setting is visible in the Settings registry with explanation of what is lost.
	found := false
	for _, s := range config.Settings {
		if s.ID == "smallProfile" {
			found = true
			if s.Default != false {
				t.Errorf("smallProfile Setting.Default=%v, want false", s.Default)
			}
			if !strings.Contains(s.Layman, "6 core tools") || !strings.Contains(s.Layman, "drops") {
				t.Errorf("smallProfile Layman should explain what is lost: %q", s.Layman)
			}
			break
		}
	}
	if !found {
		t.Fatal("smallProfile not registered in config.Settings")
	}

	// Turning the setting ON activates smallProfileOn().
	if err := config.SetSmallProfile(true); err != nil {
		t.Fatalf("SetSmallProfile(true): %v", err)
	}
	if !smallProfileOn() {
		t.Fatal("smallProfileOn must be true when setting is ON")
	}

	// Turning it back OFF restores default, while GORILLA_SMALL_PROFILE=1 still works.
	if err := config.SetSmallProfile(false); err != nil {
		t.Fatalf("SetSmallProfile(false): %v", err)
	}
	if smallProfileOn() {
		t.Fatal("smallProfileOn must be false after SetSmallProfile(false)")
	}
	t.Setenv(smallProfileEnv, "1")
	if !smallProfileOn() {
		t.Fatal("GORILLA_SMALL_PROFILE=1 must still switch small profile on")
	}
}

func TestOrder17_Part6_3_GlobalRulesReadOnceBeforeProjectAndSwitchable(t *testing.T) {
	isolateConfigDir(t)
	restoreLoadoutComponents(t)
	config.ResetLoadout()
	prompt.InvalidateContextCache()
	t.Cleanup(prompt.InvalidateContextCache)

	// No global rules file: cost is 0 and nothing is added.
	if tok := prompt.GlobalRulesTokens(); tok != 0 {
		t.Fatalf("GlobalRulesTokens without file = %d, want 0", tok)
	}
	basePrompt := prompt.GetAgentPrompt(config.AgentCoder, "")
	if strings.Contains(basePrompt, "GLOBAL-RULE-SENTINEL") {
		t.Fatal("unexpected global rule content when file is absent")
	}

	// Write global rules file under ConfigBase().
	globalPath := prompt.GlobalRulesPath()
	if globalPath == "" {
		t.Fatal("GlobalRulesPath returned empty string")
	}
	if err := os.MkdirAll(filepath.Dir(globalPath), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	const sentinel = "GLOBAL-RULE-SENTINEL: always run fieldkit privacy scan before push."
	if err := os.WriteFile(globalPath, []byte(sentinel+"\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if tok := prompt.GlobalRulesTokens(); tok <= 0 {
		t.Fatalf("GlobalRulesTokens with file = %d, want > 0", tok)
	}

	prompt.InvalidateContextCache()
	withGlobal := prompt.GetAgentPrompt(config.AgentCoder, "")
	// Lazy (owner, 2026-12-12): one pointer line, never the file's text.
	if strings.Contains(withGlobal, sentinel) {
		t.Fatal("the global rules text must not be in the prompt, only a pointer to the file")
	}
	if count := strings.Count(withGlobal, "Global rules (read when needed): "+globalPath); count != 1 {
		t.Fatalf("expected one pointer to the global rules, got %d", count)
	}

	// Switching prompt.global_rules OFF excludes the global rules file.
	setLoadoutBoolForTest(t, "prompt.global_rules", false)
	prompt.InvalidateContextCache()
	withoutGlobal := prompt.GetAgentPrompt(config.AgentCoder, "")
	if strings.Contains(withoutGlobal, "Global rules (read when needed)") {
		t.Fatal("global rules still present when prompt.global_rules switch is OFF")
	}
}
