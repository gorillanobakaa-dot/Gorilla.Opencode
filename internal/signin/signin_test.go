package signin

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/agentscan"
)

func prof() agentscan.Profile {
	return agentscan.Profile{Present: []agentscan.Found{
		{Agent: agentscan.Agent{ID: "codex", Name: "Codex", Login: "codex login", Logout: "codex logout"}},
		{Agent: agentscan.Agent{ID: "qwen", Name: "Qwen Code", Login: "qwen"}},
	}}
}

func TestEnglishByDefaultAndFallback(t *testing.T) {
	a, b := Render(prof(), "1"), Render(prof(), "99")
	if a != b || !strings.Contains(a, "Sign out: codex logout") {
		t.Fatalf("english screen wrong:\n%s", a)
	}
}

func TestOtherLanguageByNumber(t *testing.T) {
	if s := Render(prof(), "2"); !strings.Contains(s, "Ieși din cont") {
		t.Fatalf("romanian missing:\n%s", s)
	}
}

func TestNoLogoutCommandExplained(t *testing.T) {
	if s := Render(prof(), "1"); !strings.Contains(s, "no sign-out command") {
		t.Fatalf("missing hint:\n%s", s)
	}
}

func TestEveryLanguageComplete(t *testing.T) {
	l, _ := Languages()
	for k, w := range l {
		if w.Name == "" || w.Title == "" || w.None == "" || w.Step == "" || w.Out == "" || w.In == "" || w.NoLogout == "" || w.Pick == "" {
			t.Errorf("language %s incomplete", k)
		}
	}
	if !strings.HasPrefix(Menu(), "1 English") {
		t.Fatal(Menu())
	}
}

func TestEmptyAndPick(t *testing.T) {
	if !strings.Contains(Render(agentscan.Profile{}, "1"), "No coding agent") {
		t.Fatal("empty message")
	}
	if _, ok := Pick(prof(), 3); ok {
		t.Fatal("out of range")
	}
	if f, ok := Pick(prof(), 2); !ok || f.ID != "qwen" {
		t.Fatal("pick")
	}
}

func TestLocaleFilesHaveAllEightNumberedEntries(t *testing.T) {
	l, err := Languages()
	if err != nil || len(l) < 5 {
		t.Fatalf("locales: %v %d", err, len(l))
	}
	for k, w := range l {
		for i, s := range []string{w.Name, w.Title, w.None, w.Step, w.Out, w.In, w.NoLogout, w.Pick} {
			if s == "" {
				t.Errorf("locale %s entry %d empty", k, i+1)
			}
		}
	}
}
