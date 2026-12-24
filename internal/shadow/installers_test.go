package shadow

import (
	"os"
	"strings"
	"testing"
)

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// Every installer carries the move-aside step (owner rule 2026-12-17). Runs on every OS in CI.
func TestEveryInstallerMovesOlderCopiesAside(t *testing.T) {
	snippet := read(t, "../../packaging/no-shadow.sh")
	if !strings.Contains(snippet, "${GORILLA_EXTRA_DIRS-/usr/local/bin}") {
		t.Error("no-shadow.sh does not look in /usr/local/bin, which apt leaves out of PATH")
	}
	for _, f := range []string{"../../packaging/gorilla-opencode.install", "../../packaging/macos/postinstall", "../../packaging/macos/Install Gorilla OpenCode.command"} {
		if !strings.Contains(read(t, f), snippet) {
			t.Errorf("%s does not carry packaging/no-shadow.sh unchanged", f)
		}
	}
	for f, want := range map[string][]string{
		"../../scripts/build-deb.sh":                             {"no-shadow.sh", "gorilla_no_shadow"},
		"../../scripts/build-rpm.sh":                             {"no-shadow.sh", "gorilla_no_shadow"},
		"../../scripts/build-packages-nfpm.py":                   {"no-shadow.sh", "gorilla_no_shadow"},
		"../../packaging/PKGBUILD":                               {"install=gorilla-opencode.install"},
		"../../packaging/gorilla-opencode.install":               {"post_install", "post_upgrade"},
		"../../packaging/macos/postinstall":                      {"gorilla_no_shadow"},
		"../../packaging/macos/Install Gorilla OpenCode.command": {"gorilla_no_shadow"},
	} {
		c := read(t, f)
		for _, w := range want {
			if !strings.Contains(c, w) {
				t.Errorf("%s lacks %q", f, w)
			}
		}
	}
}

func TestWindowsInstallerMovesAside(t *testing.T) {
	c := read(t, "../../packaging/windows/gorilla-opencode.iss")
	for _, w := range []string{"ssInstall", "MoveAsideOlderCopies", ".replaced-by-{#AppVersion}", "RenameFile", "Log('moved older copy aside", "'Environment', 'Path'"} {
		if !strings.Contains(c, w) {
			t.Errorf("setup script lacks %q", w)
		}
	}
	if strings.Contains(c, "DeleteFile(Exe)") {
		t.Error("an older copy is moved aside, never deleted")
	}
}
