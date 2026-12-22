package lint

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Two of the audit checks of master plan G7.4, kept as gates. What existed when
// they were added is listed in the *_baseline.txt files; a NEW one is refused.
var (
	goFunc    = regexp.MustCompile(`^(\s*)go func\b`)
	recovers  = regexp.MustCompile(`recover\(\)|[Rr]ecover\w*\(`)
	driveRoot = regexp.MustCompile("[\"`][^\"`]*\\b[A-Z]:(\\\\|/)+(Users|Windows|Program)")
)

// unrecovered counts the `go func` literals whose body never recovers. The body
// ends at the first `}` with the indentation of the `go` line (gofmt).
func unrecovered(lines []string) int {
	n := 0
	for i, l := range lines {
		m := goFunc.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		found := recovers.MatchString(l)
		if !strings.HasSuffix(strings.TrimSpace(l), "}()") {
			for _, b := range lines[i+1:] {
				if strings.HasPrefix(b, m[1]+"}") {
					break
				}
				found = found || recovers.MatchString(b)
			}
		}
		if !found {
			n++
		}
	}
	return n
}

// hardPaths returns the code lines that name a drive-letter system or user path.
func hardPaths(lines []string) []string {
	var out []string
	for _, l := range lines {
		s := strings.TrimSpace(l)
		if !strings.HasPrefix(s, "//") && driveRoot.MatchString(s) {
			out = append(out, s)
		}
	}
	return out
}

func eachSource(t *testing.T, fn func(rel string, lines []string)) {
	for _, root := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join("..", "..", root), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			data, rerr := os.ReadFile(p)
			if rerr != nil {
				return rerr
			}
			fn(strings.TrimPrefix(filepath.ToSlash(p), "../../"), strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func baseline(t *testing.T, name string) []string {
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(strings.ReplaceAll(string(raw), "\r\n", "\n")), "\n")
}

func TestNoNewGoroutineWithoutRecover(t *testing.T) {
	allowed := map[string]int{}
	for _, l := range baseline(t, "goroutines_baseline.txt") {
		file, count, _ := strings.Cut(l, "\t")
		n, err := strconv.Atoi(count)
		if err != nil {
			t.Fatalf("bad baseline line %q", l)
		}
		allowed[file] = n
	}
	eachSource(t, func(rel string, lines []string) {
		if n := unrecovered(lines); n > allowed[rel] {
			t.Errorf("%s: %d goroutine(s) without recover, %d allowed: add `defer logging.RecoverPanic(name, nil)` as the first line, or a panic ends the program", rel, n, allowed[rel])
		}
	})
}

func TestNoNewHardCodedWindowsPath(t *testing.T) {
	allowed := map[string]int{}
	for _, l := range baseline(t, "windows_paths_baseline.txt") {
		allowed[l]++
	}
	eachSource(t, func(rel string, lines []string) {
		for _, s := range hardPaths(lines) {
			key := rel + "\t" + s
			if allowed[key] > 0 {
				allowed[key]--
				continue
			}
			t.Errorf("%s: hard-coded Windows path, use an environment variable or os.UserHomeDir (%s)", rel, s)
		}
	})
}

func TestAuditGatesCanFail(t *testing.T) {
	bad := []string{"\tgo func() {", "\t\twork()", "\t}()"}
	if n := unrecovered(bad); n != 1 {
		t.Fatalf("unrecovered = %d, want 1", n)
	}
	good := []string{"\tgo func() {", "\t\tdefer logging.RecoverPanic(\"x\", nil)", "\t}()"}
	if n := unrecovered(good); n != 0 {
		t.Fatalf("unrecovered = %d, want 0", n)
	}
	if got := hardPaths([]string{"p := `C:\\Users\\me\\x`", "// C:\\Users\\comment"}); len(got) != 1 { // privacy-scan: allow
		t.Fatalf("hardPaths = %v, want one", got)
	}
}
