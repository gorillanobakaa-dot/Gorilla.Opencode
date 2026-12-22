package cmd

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Guard (owner order 2026-12-17): a shortcut must never start Windows Terminal,
// and must carry the exe icon and the AppUserModelID, or the taskbar shows
// Windows Terminal's icon instead of the gorilla. Runs on every OS in CI.
func TestInstallerShortcutsKeepTheGorillaOnTheTaskbar(t *testing.T) {
	b, err := os.ReadFile("../packaging/windows/gorilla-opencode.iss")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	i := strings.Index(src, "[Icons]")
	if i < 0 {
		t.Fatal("no [Icons] section")
	}
	rest := src[i+len("[Icons]"):]
	if j := strings.Index(rest, "\n["); j >= 0 {
		rest = rest[:j]
	}
	n := 0
	for _, line := range strings.Split(rest, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		n++
		if strings.Contains(strings.ToLower(line), "wt.exe") {
			t.Errorf("shortcut launches wt.exe: %s", line)
		}
		for _, want := range []string{`Filename: "{sys}\conhost.exe"`, `IconFilename: "{app}\gorilla-opencode.exe"`, `AppUserModelID: "` + appUserModelID + `"`} {
			if !strings.Contains(line, want) {
				t.Errorf("shortcut lacks %s: %s", want, line)
			}
		}
	}
	if n < 2 {
		t.Errorf("want Start menu and Desktop shortcuts, found %d", n)
	}
}

func TestInstallWindowsNeverLaunchesWindowsTerminal(t *testing.T) {
	b, err := os.ReadFile("install_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	// shortcutLauncher must be a plain conhost return.
	m := regexp.MustCompile(`(?s)func shortcutLauncher\(.*?\n}\n`).FindString(string(b))
	if m == "" || strings.Contains(m, "windowsTerminal") || strings.Contains(m, "wt") {
		t.Fatalf("shortcutLauncher must only return conhostLauncher: %q", m)
	}
	if !strings.Contains(string(b), `"$s.IconLocation = "`) || !strings.Contains(string(b), "aumidScript(lnkPath)") {
		t.Fatal("createShortcut must set IconLocation and the AppUserModelID")
	}
}
