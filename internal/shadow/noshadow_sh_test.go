package shadow

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The installer snippet really moves aside what hides a new install (Linux and Mac; Windows runs it where sh exists).
func TestInstallerScriptMovesOlderCopiesAside(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on this machine")
	}
	if runtime.GOOS == "windows" {
		t.Skip("the Windows installer has its own test (TestWindowsInstallerMovesAside)")
	}
	home, bin := t.TempDir(), t.TempDir()
	mk := func(p string) { os.MkdirAll(filepath.Dir(p), 0o755); os.WriteFile(p, []byte("old"), 0o755) }
	oldBin := filepath.Join(home, ".local/bin/gorilla-opencode")
	oldDesk := filepath.Join(home, ".local/share/applications/gorilla-opencode.desktop")
	keep := filepath.Join(bin, "gorilla-opencode")
	mk(oldBin)
	mk(oldDesk)
	mk(keep)
	oldExtra := filepath.Join(t.TempDir(), "gorilla-opencode") // a folder that is not on PATH, as /usr/local/bin under apt
	mk(oldExtra)
	// /bin links to /usr/bin on Debian, Fedora and Arch: the new program seen through the link must stay
	link := filepath.Join(t.TempDir(), "bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatal(err)
	}
	script, _ := filepath.Abs("../../packaging/no-shadow.sh")
	log := filepath.Join(t.TempDir(), "install.log")
	cmd := exec.Command(sh, "-c", `. "$1"; gorilla_no_shadow 0.1.174 "$2"`, "sh", script, keep)
	cmd.Env = append(os.Environ(), "GORILLA_HOMES="+home, "GORILLA_EXTRA_DIRS="+filepath.Dir(oldExtra), "GORILLA_INSTALL_LOG="+log, "PATH="+filepath.Join(home, ".local/bin")+":"+link+":"+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, p := range []string{oldBin, oldDesk, oldExtra} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s still there", p)
		}
		if _, err := os.Stat(p + ".replaced-by-0.1.174"); err != nil {
			t.Errorf("%s not kept aside: %v", p, err)
		}
		if !strings.Contains(string(out), p) {
			t.Errorf("install output does not name %s:\n%s", p, out)
		}
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("the new install must stay: %v", err)
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), oldBin) {
		t.Errorf("install log lacks the move: %s", b)
	}
}
