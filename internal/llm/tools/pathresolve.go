// One path resolver for view, write, edit and find (and the credential guard).
//
// WHY: on Windows filepath.IsAbs("/tmp/x") is false, so each tool joined it to
// the working folder and produced C:\project\tmp\x. A small model then wrote
// "/tmp/x" with one tool and could not read it back with another. Every tool
// now asks this one function, and a path that starts with "/" and is not a
// known Git Bash mapping is refused with the Windows path to use instead.
package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/opencode-ai/opencode/internal/config"
)

// ResolvePath returns the absolute path a tool should act on. A relative path
// is joined to the working folder. On Windows, "/tmp" maps to the temp folder,
// "/c/dir" maps to "C:\dir", "/dev/null" maps to NUL, and any other path that
// starts with "/" or "\" is refused with the Windows path to use. The second
// result is true when the path was translated, so a tool can echo it.
func ResolvePath(p string) (string, bool, error) {
	return resolvePathFor(runtime.GOOS, config.WorkingDirectory(), os.TempDir(), p)
}

func resolvePathFor(goos, wd, tempDir, p string) (string, bool, error) {
	p = strings.TrimSpace(p)
	if goos != "windows" {
		if filepath.IsAbs(p) {
			return filepath.Clean(p), false, nil
		}
		return filepath.Clean(filepath.Join(wd, p)), false, nil
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p), false, nil
	}
	if !strings.HasPrefix(p, "/") && !strings.HasPrefix(p, `\`) {
		return filepath.Clean(filepath.Join(wd, p)), false, nil
	}
	slash := strings.ReplaceAll(p, `\`, "/")
	if slash == "/dev/null" {
		return "NUL", true, nil
	}
	if slash == "/tmp" || strings.HasPrefix(slash, "/tmp/") {
		rest := strings.TrimPrefix(slash, "/tmp")
		return filepath.Clean(tempDir + filepath.FromSlash(rest)), true, nil
	}
	// /c/Users/x is how Git Bash spells C:\Users\x. // privacy-scan: allow
	if len(slash) >= 3 && slash[0] == '/' && isASCIILetter(slash[1]) && slash[2] == '/' {
		drive := strings.ToUpper(slash[1:2]) + ":"
		return filepath.Clean(drive + filepath.FromSlash(slash[2:])), true, nil
	}
	if len(slash) == 2 && isASCIILetter(slash[1]) {
		return strings.ToUpper(slash[1:2]) + `:\`, true, nil
	}
	if strings.HasPrefix(slash, "//") {
		return filepath.Clean(p), false, nil // UNC path
	}
	vol := filepath.VolumeName(wd)
	if vol == "" {
		vol = "C:"
	}
	return "", false, fmt.Errorf("%s is a Linux-style path and does not exist on Windows. Use the Windows path, for example %s, "+
		"or a path relative to the working folder %s", p, filepath.Clean(vol+filepath.FromSlash(slash)), wd)
}

func isASCIILetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

// resolveNote is the line a tool adds to its answer when the path it was given
// was translated, so the model sees the real location.
func resolveNote(asked, resolved string, translated bool) string {
	if !translated {
		return ""
	}
	return fmt.Sprintf("(path %s resolved to %s)", asked, resolved)
}
