//go:build windows

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShortcutLauncherUsesWindowsTerminalWhenPresent(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	wt := filepath.Join(local, "Microsoft", "WindowsApps", "wt.exe")
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wt, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}

	target, args := shortcutLauncher(`C:\a b\gorilla-opencode.exe`, `C:\Users\x;y`)
	if target != wt {
		t.Fatalf("target = %q, want %q", target, wt)
	}
	if !strings.HasSuffix(args, ` "C:\a b\gorilla-opencode.exe"`) {
		t.Fatalf("the exe is not the last, quoted argument: %q", args)
	}
	if !strings.Contains(args, `-p "Gorilla OpenCode"`) {
		t.Fatalf("profile not selected: %q", args)
	}
	if !strings.Contains(args, `-d "C:\Users\x\;y"`) {
		t.Fatalf("working directory missing or ; not escaped: %q", args)
	}
}

func TestShortcutLauncherFallsBackToConhost(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	exe := `C:\a b\gorilla-opencode.exe`

	target, args := shortcutLauncher(exe, `C:\Users\x`)
	wantTarget, wantArgs := conhostLauncher(exe)
	if target != wantTarget || args != wantArgs {
		t.Fatalf("got %q %q, want %q %q", target, args, wantTarget, wantArgs)
	}
}
