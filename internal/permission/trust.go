package permission

// F22: "Trust this folder: read, write, edit and run in it without asking, for
// this session."
//
// A trusted folder is a grant the PERSON gives, once, for one conversation:
//
//   - It lives in memory only, so it ends with the program, and it is keyed by
//     the conversation, so /clear and /new start without it.
//   - It can be revoked at any moment, including while a turn runs: every
//     request asks again, it is not cached in a dialog.
//   - A model can never grant it. TrustFolder is called only from the TUI's key
//     handlers; no tool, no tool argument and no model text reaches it, and
//     TestNoToolCanTrustAFolder keeps that so.
//
// What it does NOT cover, however it is combined (the same refusals a family
// grant makes, plus the ones the owner named):
//
//   - an action that cannot be undone, or a hard stop (sudo, machine-wide
//     installs): redLine
//   - anything that leaves the machine: Egress
//   - a credential file or folder: credentialLike
//   - anything outside the folder
//   - plan mode (decided before this is looked at), a job mandate, and the
//     Fieldkit hard lines, which are enforced by hooks outside this program.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/opencode-ai/opencode/internal/config"
)

var trusted = struct {
	mu   sync.RWMutex
	dirs map[string][]string
}{dirs: map[string][]string{}}

// credentialTokens are fragments of names that hold secrets. A request that
// names one is asked about even inside a trusted folder. Deliberately broad:
// a false match costs one prompt, a miss leaks a key.
var credentialTokens = []string{
	".env", "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa", ".ssh", ".aws", ".gnupg", ".netrc",
	".npmrc", ".pypirc", ".git-credentials", "credential", "secret", "token", "password",
	"passwd", ".pem", ".key", ".pfx", ".p12", "keystore", "kubeconfig", ".kube", "oauth",
}

func credentialLike(parts ...string) bool {
	for _, p := range parts {
		low := strings.ToLower(p)
		for _, tok := range credentialTokens {
			if strings.Contains(low, tok) {
				return true
			}
		}
	}
	return false
}

// TrustFolder trusts dir (or the folder holding it, when it names a file) for
// the conversation. It refuses a folder that is too wide to mean "this
// project": a drive root or the home folder itself.
func TrustFolder(sessionID, dir string) (string, error) {
	if sessionID == "" {
		return "", fmt.Errorf("no conversation to trust a folder in")
	}
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("type the folder to trust")
	}
	abs := dir
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(config.WorkingDirectory(), abs)
	}
	clean := grantScopeDir(filepath.Clean(abs))
	fi, err := os.Stat(clean)
	if err != nil || !fi.IsDir() {
		return "", fmt.Errorf("%s is not a folder that exists", clean)
	}
	if clean == filepath.VolumeName(clean)+string(filepath.Separator) || clean == "/" {
		return "", fmt.Errorf("%s is a whole drive; trust one project folder instead", clean)
	}
	if home, _ := os.UserHomeDir(); home != "" && samePath(clean, home) {
		return "", fmt.Errorf("%s is your home folder; trust one project folder instead", clean)
	}
	trusted.mu.Lock()
	defer trusted.mu.Unlock()
	for _, d := range trusted.dirs[sessionID] {
		if samePath(d, clean) {
			return clean, nil
		}
	}
	trusted.dirs[sessionID] = append(trusted.dirs[sessionID], clean)
	return clean, nil
}

// UntrustFolder revokes the trust for dir. It reports whether there was any.
func UntrustFolder(sessionID, dir string) bool {
	trusted.mu.Lock()
	defer trusted.mu.Unlock()
	list := trusted.dirs[sessionID]
	n := len(list)
	list = slices.DeleteFunc(list, func(d string) bool { return samePath(d, filepath.Clean(dir)) })
	if len(list) == 0 {
		delete(trusted.dirs, sessionID)
	} else {
		trusted.dirs[sessionID] = list
	}
	return len(list) != n
}

// TrustedFolders is the visible list for the conversation.
func TrustedFolders(sessionID string) []string {
	trusted.mu.RLock()
	defer trusted.mu.RUnlock()
	return slices.Clone(trusted.dirs[sessionID])
}

// ForgetTrust drops every trusted folder of a conversation that is ending.
func ForgetTrust(sessionID string) {
	trusted.mu.Lock()
	delete(trusted.dirs, sessionID)
	trusted.mu.Unlock()
	forgetDenials(sessionID)
}

// CanOfferTrust is whether the permission dialog may show the trust choice for
// this request: it must name a folder, and must not be one of the things trust
// never covers.
func (p PermissionRequest) CanOfferTrust() bool {
	return p.Path != "" && p.Path != "." && p.Irreversible == "" && p.HardStop == "" && !p.Egress &&
		!credentialLike(p.Path, p.GrantKey)
}

// trustCovers reports whether a trusted folder answers this request.
func trustCovers(root string, opts CreatePermissionRequest) bool {
	if redLine(opts) != "" || opts.Egress || credentialLike(opts.Path, opts.GrantKey) {
		return false
	}
	dirs := TrustedFolders(root)
	if len(dirs) == 0 {
		return false
	}
	p := opts.Path
	if p == "" || p == "." {
		p = config.WorkingDirectory()
	} else if !filepath.IsAbs(p) {
		p = filepath.Join(config.WorkingDirectory(), p)
	}
	for _, d := range dirs {
		if pathWithin(p, d) {
			return true
		}
	}
	return false
}
