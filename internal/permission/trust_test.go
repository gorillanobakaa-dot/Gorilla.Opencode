package permission

import (
	"io/fs"
	"os"
	"strings"
	"path/filepath"
	"testing"
)

func trustReq(path, key string) CreatePermissionRequest {
	return CreatePermissionRequest{SessionID: "s1", ToolName: "write", Action: "write", Path: path, GrantKey: key}
}

func TestTrustCoversOrdinaryWorkInsideOnly(t *testing.T) {
	dir := t.TempDir()
	if _, err := TrustFolder("s1", dir); err != nil {
		t.Fatal(err)
	}
	defer ForgetTrust("s1")
	inside := filepath.Join(dir, "src", "a.go")
	if !trustCovers("s1", trustReq(inside, inside)) {
		t.Fatal("ordinary work inside the folder must be covered")
	}
	if trustCovers("s1", trustReq(filepath.Dir(dir), "x")) {
		t.Fatal("the parent folder must not be covered")
	}
	if trustCovers("other-session", trustReq(inside, inside)) {
		t.Fatal("trust belongs to one conversation")
	}
}

func TestTrustNeverCoversTheRefusals(t *testing.T) {
	dir := t.TempDir()
	if _, err := TrustFolder("s1", dir); err != nil {
		t.Fatal(err)
	}
	defer ForgetTrust("s1")
	f := filepath.Join(dir, "a.txt")

	irr := trustReq(f, f)
	irr.Irreversible = "deletes a file for good"
	hard := trustReq(f, f)
	hard.HardStop = "sudo"
	egress := trustReq(f, f)
	egress.Egress = true
	for name, r := range map[string]CreatePermissionRequest{"irreversible": irr, "hard stop": hard, "egress": egress} {
		if trustCovers("s1", r) {
			t.Errorf("%s must still be asked", name)
		}
	}
	for _, name := range []string{".env", "id_rsa", ".aws", "secrets.json", "server.pem", ".git-credentials"} {
		p := filepath.Join(dir, name)
		if trustCovers("s1", trustReq(p, p)) {
			t.Errorf("credential file %s must still be asked", name)
		}
	}
}

func TestTrustIsRevocableAndRefusesWideFolders(t *testing.T) {
	dir := t.TempDir()
	if _, err := TrustFolder("s1", dir); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(dir, "a.go")
	if !trustCovers("s1", trustReq(f, f)) {
		t.Fatal("trusted")
	}
	if !UntrustFolder("s1", dir) || trustCovers("s1", trustReq(f, f)) {
		t.Fatal("revoking must take effect on the next request")
	}
	if len(TrustedFolders("s1")) != 0 {
		t.Fatal("the visible list must be empty after revoking")
	}
	if _, err := TrustFolder("s1", filepath.VolumeName(dir)+string(filepath.Separator)); err == nil {
		t.Fatal("a whole drive must be refused")
	}
	if _, err := TrustFolder("s1", filepath.Join(dir, "missing")); err == nil {
		t.Fatal("a folder that does not exist must be refused")
	}
}

func TestTrustChoiceIsNotOfferedForRedLines(t *testing.T) {
	if (PermissionRequest{Path: "C:\\x", Irreversible: "gone"}).CanOfferTrust() {
		t.Fatal("an irreversible request must not offer the choice")
	}
	if !(PermissionRequest{Path: "C:\\x\\y.go", GrantKey: "C:\\x\\y.go"}).CanOfferTrust() {
		t.Fatal("an ordinary request may offer it")
	}
}

// A model must never be able to grant trust: only the TUI's key handlers call
// TrustFolder. No file under internal/llm (the tools and the agent loop) may.
func TestNoToolCanTrustAFolder(t *testing.T) {
	root := filepath.Join("..", "llm")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		body, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		if strings.Contains(string(body), "TrustFolder(") {
			t.Errorf("%s calls TrustFolder: a model-reachable path must never grant trust", path)
		}
		return nil
	})
	if err != nil {
		t.Skipf("cannot walk internal/llm: %v", err)
	}
}
