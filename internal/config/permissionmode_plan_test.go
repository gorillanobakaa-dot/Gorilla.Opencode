package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

// startWith loads the program's config as a new start would, from a file whose
// permissions block holds mode ("" writes no mode), and returns that file.
func startWith(t *testing.T, mode string) string {
	t.Helper()
	dir := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(k, dir)
	}
	file := GorillaConfigFile()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"permissions":{}}`
	if mode != "" {
		body = `{"permissions":{"mode":"` + mode + `"}}`
	}
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	restart(t)
	if used := viper.ConfigFileUsed(); filepath.Clean(used) != filepath.Clean(file) {
		t.Fatalf("the test would touch %s instead of %s", used, file)
	}
	return file
}

func restart(t *testing.T) {
	t.Helper()
	old := cfg
	cfg = nil
	viper.Reset()
	t.Cleanup(func() {
		cfg = old
		modeBeforePlan = ""
		viper.Reset()
	})
	if _, err := Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
}

func savedMode(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Permissions PermissionsConfig `json:"permissions"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c.Permissions.Mode
}

func TestTheModeAtStart(t *testing.T) {
	for saved, want := range map[string]string{
		"":             PermissionAuto,
		"plan":         PermissionAuto, // written by versions that saved plan mode
		"ask":          PermissionAsk,
		"accept-edits": PermissionAcceptEdits,
		"auto":         PermissionAuto,
		"atuo":         PermissionAsk, // a typo must not widen what runs unasked
	} {
		t.Run("saved "+saved, func(t *testing.T) {
			startWith(t, saved)
			if got := PermissionMode(); got != want {
				t.Errorf("a file with mode %q starts in %q, want %q", saved, got, want)
			}
		})
	}
}

func TestPlanModeIsNotSavedAndGivesTheModeBack(t *testing.T) {
	for _, before := range []string{"", PermissionAsk, PermissionAcceptEdits, PermissionAuto} {
		t.Run("before "+before, func(t *testing.T) {
			file := startWith(t, before)
			want := PermissionMode()
			for range 2 { // entering it twice must not forget the mode before
				if err := SetPermissionMode(PermissionPlan); err != nil {
					t.Fatal(err)
				}
			}
			if PermissionMode() != PermissionPlan {
				t.Fatal("plan mode is not on")
			}
			if got := savedMode(t, file); got != before {
				t.Errorf("plan mode changed the saved mode from %q to %q", before, got)
			}
			if got := LeavePlanMode(); got != want || PermissionMode() != want {
				t.Errorf("after plan mode: %q, want %q", got, want)
			}
			if PermissionModeChosen() != (before != "") {
				t.Error("plan mode turned the default into a choice, or a choice into the default")
			}
			if err := SetPermissionMode(PermissionPlan); err != nil {
				t.Fatal(err)
			}
			restart(t) // closed while in plan mode
			if got := PermissionMode(); got != want {
				t.Errorf("the next start is in %q, want %q", got, want)
			}
		})
	}
}

func TestLeavingPlanModeWhenItIsNotOnChangesNothing(t *testing.T) {
	startWith(t, PermissionAsk)
	if got := LeavePlanMode(); got != PermissionAsk {
		t.Errorf("mode is now %q, want ask", got)
	}
}

func TestLeavingPlanModeFromAnOldFileGoesToAuto(t *testing.T) {
	startWith(t, PermissionPlan)
	if err := SetPermissionMode(PermissionPlan); err != nil {
		t.Fatal(err)
	}
	if got := LeavePlanMode(); got != PermissionAuto {
		t.Errorf("mode is now %q, want auto", got)
	}
}
