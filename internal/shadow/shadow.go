// Package shadow finds older copies of gorilla-opencode that hide a new install
// (owner rule 2026-12-17: a new install is never hidden by an old copy). On the
// VAIO the .deb put 0.1.174 in /usr/bin while an old ~/.local/bin copy, earlier on
// PATH, kept starting 0.1.171. Nothing here deletes: installers move copies aside
// (packaging/no-shadow.sh, the Windows setup, the Mac installer); the program only
// reports, once, in one plain line.
package shadow

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Copy is one gorilla-opencode found on disk.
type Copy struct {
	Path    string
	Version string // "" when it did not answer --version
	Running bool   // this is the program that is running now
}

// Env is everything the search reads, so tests use no real machine state.
type Env struct {
	PathDirs  []string // PATH, in order
	ExtraDirs []string // per-user places that may be off PATH
	Self      string   // path of the running program
	GOOS      string
	VersionOf func(path string) string // runs `path --version`
}

// DefaultEnv reads the real machine.
func DefaultEnv() Env {
	self, _ := os.Executable()
	e := Env{PathDirs: filepath.SplitList(os.Getenv("PATH")), Self: self, GOOS: runtime.GOOS, VersionOf: RunVersion}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			e.ExtraDirs = append(e.ExtraDirs, filepath.Join(d, "Programs", "Gorilla OpenCode"))
		}
	default:
		if home != "" {
			e.ExtraDirs = append(e.ExtraDirs, filepath.Join(home, ".local", "bin"), filepath.Join(home, ".gorilla-opencode", "bin"))
		}
	}
	return e
}

// RunVersion runs `path --version` with the check off and returns the last line.
func RunVersion(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, path, "--version")
	c.Env = append(os.Environ(), "GORILLA_NO_SHADOW_CHECK=1")
	out, err := c.Output()
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func (e Env) names() []string {
	if e.GOOS == "windows" {
		return []string{"gorilla-opencode.exe"}
	}
	return []string{"gorilla-opencode"}
}

func (e Env) same(a, b string) bool {
	norm := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		p = filepath.Clean(p)
		if e.GOOS == "windows" {
			p = strings.ToLower(p)
		}
		return p
	}
	return a != "" && b != "" && norm(a) == norm(b)
}

// Find lists every copy, PATH order first, then per-user places not on PATH.
func (e Env) Find() []Copy {
	var out []Copy
	seen := func(p string) bool {
		for _, c := range out {
			if e.same(c.Path, p) {
				return true
			}
		}
		return false
	}
	for _, dir := range append(append([]string{}, e.PathDirs...), e.ExtraDirs...) {
		if dir == "" {
			continue
		}
		for _, n := range e.names() {
			p := filepath.Join(dir, n)
			if st, err := os.Stat(p); err != nil || st.IsDir() || seen(p) {
				continue
			}
			out = append(out, Copy{Path: p, Running: e.same(p, e.Self)})
		}
	}
	for i := range out {
		out[i].Version = e.VersionOf(out[i].Path)
	}
	return out
}

func clean(v string) string { return strings.TrimPrefix(strings.TrimSpace(v), "v") }

// Warning is the one start-up line, or "" when nothing hides the running program.
// Only the copy that comes FIRST on PATH matters: it is the one a person's
// terminal starts. runningVersion is this program's own version.
func (e Env) Warning(runningVersion string) string {
	first := ""
	for _, dir := range e.PathDirs {
		for _, n := range e.names() {
			p := filepath.Join(dir, n)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				first = p
				break
			}
		}
		if first != "" {
			break
		}
	}
	if first == "" || e.same(first, e.Self) {
		return ""
	}
	v := e.VersionOf(first)
	if v == "" || clean(v) == clean(runningVersion) {
		return ""
	}
	return fmt.Sprintf("note: your terminal starts %s (%s), not %s (%s). Fix: move the older one aside, e.g. mv %q %q, or install again (the installer does this for you).",
		first, v, e.Self, runningVersion, first, first+".replaced-by-"+clean(runningVersion))
}

// MoveAside renames path to path.replaced-by-<version>; never deletes.
func MoveAside(path, version string) (string, error) {
	to := path + ".replaced-by-" + clean(version)
	return to, os.Rename(path, to)
}

// Report is the `doctor` section: every copy found.
func (e Env) Report(runningVersion string) []string {
	copies := e.Find()
	if len(copies) == 0 {
		return []string{"no gorilla-opencode found on PATH"}
	}
	var lines []string
	for i, c := range copies {
		v := c.Version
		if v == "" {
			v = "version unknown"
		}
		tag := ""
		if c.Running {
			tag = "  <- running now"
		}
		lines = append(lines, fmt.Sprintf("%d. %s (%s)%s", i+1, c.Path, v, tag))
	}
	if len(copies) > 1 {
		lines = append(lines, "more than one copy: the first one on PATH is the one your terminal starts; move the others aside (name them *.replaced-by-"+clean(runningVersion)+").")
	}
	if w := e.Warning(runningVersion); w != "" {
		lines = append(lines, w)
	}
	return lines
}
