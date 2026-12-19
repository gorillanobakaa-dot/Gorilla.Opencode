//go:build windows

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShortcutLauncherIgnoresWindowsTerminal(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	wt := filepath.Join(local, "Microsoft", "WindowsApps", "wt.exe")
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wt, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	exe := `C:\a b\gorilla-opencode.exe`
	target, args := shortcutLauncher(exe, `C:\Users\x`) // privacy-scan: allow
	wantTarget, wantArgs := conhostLauncher(exe)
	if target != wantTarget || args != wantArgs || strings.Contains(strings.ToLower(target), "wt.exe") {
		t.Fatalf("got %q %q, want conhost %q %q", target, args, wantTarget, wantArgs)
	}
}

func TestShortcutLauncherFallsBackToConhost(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	exe := `C:\a b\gorilla-opencode.exe`

	target, args := shortcutLauncher(exe, `C:\Users\x`) // privacy-scan: allow
	wantTarget, wantArgs := conhostLauncher(exe)
	if target != wantTarget || args != wantArgs {
		t.Fatalf("got %q %q, want %q %q", target, args, wantTarget, wantArgs)
	}
}
