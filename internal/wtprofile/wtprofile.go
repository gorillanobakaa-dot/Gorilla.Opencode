package wtprofile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Windows Terminal ignores the console font API: its font comes from the
// profile. So the program ships a profile fragment, "Gorilla OpenCode", which
// Windows Terminal reads from %LOCALAPPDATA%\Microsoft\Windows Terminal\Fragments.
// The profile carries Cascadia Mono, normal weight, at the same size the
// conhost path uses (GORILLA_FONT_SIZE, default 20). It appears in the
// Terminal's profile list at its next start; nothing in the user's own
// settings.json is edited.

// Name is the profile name: the shortcut passes it to wt.exe -p, so both sides
// read this one constant.
const Name = "Gorilla OpenCode"

// DefaultSize is the profile font size in points (owner decision 2026-12-13).
const DefaultSize = 20

// ProfileGUID is the guid of the Gorilla OpenCode profile.
const ProfileGUID = "{6f1a9c52-3d7e-4b0a-9a55-6f0c6a7e4d21}"

// FragmentJSON builds the fragment text.
func FragmentJSON(exe, face string, size int) []byte {
	frag := map[string]any{
		"profiles": []map[string]any{{
			"name":        Name,
			"guid":        ProfileGUID,
			"icon":        exe, // the tab shows the program's own icon
			"commandline": `"` + exe + `"`,
			// Crisp text: ClearType, and bold drawn bright, not thicker.
			"antialiasingMode": "cleartype",
			"intenseTextStyle": "bright",
			"font": map[string]any{
				"face":   face,
				"size":   size,
				"weight": "normal",
			},
		}},
	}
	b, _ := json.MarshalIndent(frag, "", "  ")
	return append(b, '\n')
}

// Write writes the fragment under base only when it differs, and
// reports whether it wrote. base is the Local AppData folder.
func Write(base, exe, face string, size int) (bool, error) {
	dir := filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "GorillaOpenCode")
	path := filepath.Join(dir, "gorilla-opencode.json")
	want := FragmentJSON(exe, face, size)
	if have, err := os.ReadFile(path); err == nil && string(have) == string(want) {
		return false, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, want, 0o644)
}

// WrongProfileHint returns the one plain line to print at start when the
// program runs in a Windows Terminal tab that uses another profile, or "".
// getenv is os.Getenv in the program. Outside Windows Terminal (no WT_SESSION)
// or when WT_PROFILE_ID is not set, the answer is "": nothing is known.
func WrongProfileHint(getenv func(string) string) string {
	if getenv("WT_SESSION") == "" {
		return ""
	}
	id := strings.TrimSpace(getenv("WT_PROFILE_ID"))
	if id == "" || strings.EqualFold(id, ProfileGUID) {
		return ""
	}
	return `This tab uses another font profile; for the clear 21-point font open Gorilla OpenCode from its icon (or: wt -p "Gorilla OpenCode")`
}
