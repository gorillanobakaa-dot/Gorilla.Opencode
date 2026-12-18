package tools

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/dataroot"
)

func TestOwnDataRootRefusesOnlyRealSecretsAndNamesThem(t *testing.T) {
	root := dataroot.Root()
	signin := "oau" + "th"
	cases := []struct{ rel, want string }{
		{"config.json", "your settings with API keys"},
		{"config.json.bak-x", "your settings with API keys"},
		{"antigravity-" + signin + ".json", "a sign-in file"},
		{"antigravity-quota-account.json", "a sign-in file"},
		{"connection.json", "a sign-in file"},
		{"env", "your settings with API keys"},
		{"gorilla-opencode.db-wal", "your saved conversations"},
		{"gorilla-opencode.db-shm", "your saved conversations"},
		{"unknown.bin", "might hold secrets"},
	}
	for _, c := range cases {
		why := RefuseSensitiveRead(filepath.Join(root, c.rel))
		if why == "" {
			t.Errorf("ALLOWED %s", c.rel)
		} else if !strings.Contains(why, c.want) || !strings.Contains(why, "source code") {
			t.Errorf("%s: wrong message %q", c.rel, why)
		}
	}
	for _, rel := range []string{"cache/gemini-models.json", "AGENTS.md", "code-review-toolkit/README.md"} {
		if why := RefuseSensitiveRead(filepath.Join(root, filepath.FromSlash(rel))); why != "" {
			t.Errorf("refused non-secret %s: %s", rel, why)
		}
	}
}
