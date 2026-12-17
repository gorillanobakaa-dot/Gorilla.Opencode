package tools

import (
	"os"
	"path/filepath"
	"testing"
)

// Plan G2.6: a recursive listing of a drive root, the profile folder or the
// folder above it is refused; one level and ordinary folders are not.
func TestRecursiveListOfARootIsRefused(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder")
	}
	drive := filepath.VolumeName(home) + string(filepath.Separator)
	for _, root := range []string{home, filepath.Dir(home), drive} {
		if refuseRootWalk(filesParams{Path: root, Recurse: true}) == "" {
			t.Errorf("recursive listing of %s was allowed", root)
		}
		if why := refuseRootWalk(filesParams{Path: root}); why != "" {
			t.Errorf("one level of %s was refused: %s", root, why)
		}
	}
	if why := refuseRootWalk(filesParams{Path: t.TempDir(), Recurse: true}); why != "" {
		t.Errorf("an ordinary folder was refused: %s", why)
	}
}
