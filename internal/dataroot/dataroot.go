// Package dataroot decides where this program keeps what it owns, and moves an
// older installation there.
//
// GORILLA OVERRIDE (2026-11-29, row 28, Contract 13): one folder,
// ~/.gorilla-opencode, on Linux, Windows and macOS: settings, keys and sign-in
// files at the top, the conversation database beside them, cache/ and state/
// below. It replaces ~/.config, ~/.local/share, ~/.cache and ~/.local/state.
//
// Two rules keep that safe:
//
//   - Resolving a path never writes anything. Only Migrate does, and only main
//     calls it, so no test binary can move a developer's real data.
//   - The switch is one file, the marker, written last. Without it an older
//     installation keeps being used exactly where it is.
//
// An XDG_*_HOME that points somewhere other than its default is a deliberate
// redirect: it is honored for its own kind. One that only spells out the
// default counts as unset.
//
// This is a leaf package: config, auth and logging all import it.
package dataroot

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	appDir  = "gorilla-opencode"
	rootDir = ".gorilla-opencode"
	// MarkerName is the file whose presence says the single root is in use.
	MarkerName = ".migrated"
)

type kind struct {
	env   string
	def   []string // the XDG default, relative to the home folder
	below string   // where it goes inside the single root
}

var (
	configKind = kind{"XDG_CONFIG_HOME", []string{".config"}, ""}
	dataKind   = kind{"XDG_DATA_HOME", []string{".local", "share"}, ""}
	cacheKind  = kind{"XDG_CACHE_HOME", []string{".cache"}, "cache"}
	stateKind  = kind{"XDG_STATE_HOME", []string{".local", "state"}, "state"}
)

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

// Root is ~/.gorilla-opencode.
func Root() string { return filepath.Join(home(), rootDir) }

// Config holds settings, keys, sign-in files, prompts and commands.
func Config() string { return resolve(configKind) }

// Data holds the conversation database.
func Data() string { return resolve(dataKind) }

// Cache holds what can be rebuilt.
func Cache() string { return resolve(cacheKind) }

// State holds logs and saved tool output.
func State() string { return resolve(stateKind) }

// LegacyData is where the database lived before the single root.
func LegacyData() string { return legacy(dataKind) }

// Migrated reports whether the single root is the one in use.
func Migrated() bool {
	_, err := os.Stat(filepath.Join(Root(), MarkerName))
	return err == nil
}

func xdgDefault(k kind) string {
	return filepath.Join(append([]string{home()}, k.def...)...)
}

func legacy(k kind) string { return filepath.Join(xdgDefault(k), appDir) }

// redirected returns the folder an XDG variable deliberately points at.
func redirected(k kind) (string, bool) {
	v := os.Getenv(k.env)
	if v == "" || SamePath(v, xdgDefault(k)) {
		return "", false
	}
	return filepath.Join(v, appDir), true
}

// SamePath compares two spellings of a path, ignoring case on Windows.
func SamePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func resolve(k kind) string {
	if dir, ok := redirected(k); ok {
		return dir
	}
	if !Migrated() && hasLegacy() {
		return legacy(k)
	}
	return filepath.Join(Root(), k.below)
}

// hasLegacy reports whether an older installation left settings or data.
func hasLegacy() bool {
	return hasFiles(legacy(configKind)) || hasFiles(legacy(dataKind))
}

func hasFiles(dir string) bool {
	// The folder itself may be a link (settings kept in a dotfiles checkout).
	target, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	found := false
	_ = filepath.WalkDir(target, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}
