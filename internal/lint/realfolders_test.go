package lint

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Audit check 1 of master plan G7.4: a test that finds the user's real home or
// app-data folder AND writes files, with no redirect to a temporary folder,
// can overwrite the owner's settings (the stale `find-language` class). What
// exists today is listed in real_folders_baseline.txt; a NEW one is refused.
var (
	realFolder = regexp.MustCompile(`os\.UserHomeDir\(|os\.UserConfigDir\(|os\.UserCacheDir\(|os\.Getenv\("(HOME|USERPROFILE|APPDATA|LOCALAPPDATA)"\)`)
	redirected = regexp.MustCompile(`t\.Setenv\("(HOME|USERPROFILE|APPDATA|LOCALAPPDATA|XDG_[A-Z_]+)"|\b(setHome|tempHome|setUserCacheDir|isolateHome)\(`)
	writesDisk = regexp.MustCompile(`os\.(WriteFile|MkdirAll|Mkdir|Create|Remove|RemoveAll|Rename|OpenFile)\(`)
)

// writesRealFolder reports whether a test file reads a real user folder, writes
// to disk, and never redirects the folder.
func writesRealFolder(src string) bool {
	return realFolder.MatchString(src) && writesDisk.MatchString(src) && !redirected.MatchString(src)
}

// eachTestSource walks the *_test.go files of cmd and internal.
func eachTestSource(t *testing.T, fn func(rel string, lines []string)) {
	for _, root := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join("..", "..", root), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, "_test.go") {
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

func TestNoNewTestWritesRealUserFolder(t *testing.T) {
	allowed := map[string]bool{}
	for _, l := range baseline(t, "real_folders_baseline.txt") {
		allowed[l] = true
	}
	eachTestSource(t, func(rel string, lines []string) {
		if !strings.HasPrefix(rel, "internal/lint/") && writesRealFolder(strings.Join(lines, "\n")) && !allowed[rel] {
			t.Errorf("%s: test finds the real home/app-data folder and writes files without t.Setenv or t.TempDir redirect", rel)
		}
	})
}

func TestRealFolderGateCanFail(t *testing.T) {
	bad := "h, _ := os.UserHomeDir()\nos.WriteFile(filepath.Join(h, \"x\"), nil, 0o600)"
	if !writesRealFolder(bad) {
		t.Fatal("unredirected write not detected")
	}
	if writesRealFolder("t.Setenv(\"HOME\", d)\n" + bad) {
		t.Fatal("redirected test wrongly flagged")
	}
	if writesRealFolder("h, _ := os.UserHomeDir()\n_ = filepath.Join(h)") {
		t.Fatal("read-only test wrongly flagged")
	}
	_ = filepath.Separator
}
