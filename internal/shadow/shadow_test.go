package shadow

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func fake(t *testing.T, dir, version string) (Env, string) {
	t.Helper()
	name := "gorilla-opencode"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	return Env{GOOS: runtime.GOOS}, p
}

func TestOlderCopyFirstOnPathWarns(t *testing.T) {
	oldDir, newDir := t.TempDir(), t.TempDir()
	e, oldP := fake(t, oldDir, "0.1.171")
	_, newP := fake(t, newDir, "0.1.174")
	e.PathDirs = []string{oldDir, newDir}
	e.Self = newP
	e.VersionOf = func(p string) string {
		if p == oldP {
			return "v0.1.171"
		}
		return "v0.1.174"
	}
	w := e.Warning("v0.1.174")
	if w == "" {
		t.Fatal("an older copy first on PATH must warn")
	}
	for _, want := range []string{oldP, newP, "0.1.171", "0.1.174"} {
		if !contains(w, want) {
			t.Errorf("warning lacks %q: %s", want, w)
		}
	}
}

func contains(s, sub string) bool {
	return len(sub) > 0 && (len(s) >= len(sub)) && (indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestNoWarningWhenRunningIsFirstOrSameVersion(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	e, pa := fake(t, a, "")
	_, pb := fake(t, b, "")
	e.PathDirs = []string{a, b}
	e.VersionOf = func(string) string { return "v0.1.174" }
	e.Self = pa
	if w := e.Warning("v0.1.174"); w != "" {
		t.Errorf("running copy is first: %s", w)
	}
	e.Self = pb // another copy first, but the same version: nothing is hidden
	if w := e.Warning("v0.1.174"); w != "" {
		t.Errorf("same version: %s", w)
	}
}

func TestReportListsEveryCopyAndMoveAsideKeepsFile(t *testing.T) {
	a, b, c := t.TempDir(), t.TempDir(), t.TempDir()
	e, pa := fake(t, a, "")
	_, pb := fake(t, b, "")
	e.PathDirs = []string{a, b}
	e.ExtraDirs = []string{c, filepath.Join(c, "none")}
	_, pc := fake(t, c, "")
	e.Self = pb
	e.VersionOf = func(string) string { return "v1" }
	lines := e.Report("v1")
	joined := ""
	for _, l := range lines {
		joined += l + "\n"
	}
	for _, p := range []string{pa, pb, pc} {
		if !contains(joined, p) {
			t.Errorf("doctor lacks %s:\n%s", p, joined)
		}
	}
	to, err := MoveAside(pa, "v0.1.174")
	if err != nil || filepath.Base(to) != filepath.Base(pa)+".replaced-by-0.1.174" {
		t.Fatalf("move aside: %v %s", err, to)
	}
	if _, err := os.Stat(to); err != nil {
		t.Errorf("moved file must still exist: %v", err)
	}
	if _, err := os.Stat(pa); err == nil {
		t.Error("original must be gone from PATH")
	}
}
