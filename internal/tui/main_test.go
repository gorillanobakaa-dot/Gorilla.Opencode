package tui

import (
	"os"
	"testing"
)

// TestMain points every config, data, cache and state folder at a throwaway
// directory BEFORE any test runs. The loadout is read once per process
// (sync.Once), so a t.Setenv inside one test comes too late: on a machine whose
// own loadout had research switched off, the release build failed with "test
// premise broken" (2026-12-17), and tests that save the loadout could have
// written into the real user's settings.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gorilla-tui-test-")
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME",
		"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		os.Setenv(k, dir)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
