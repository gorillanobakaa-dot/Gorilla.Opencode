package tools

import (
	"os"
	"testing"
)

// A pfind on PATH that does not list --max-depth and --max-columns in its
// --help is stale: the find tool would pass flags it rejects. It must be
// skipped (the embedded engine runs instead), and the answer is cached.
func TestAStalePathPfindIsNotCurrent(t *testing.T) {
	// The test binary answers --help with its own flag list: no pfind flags.
	self := os.Args[0]
	if pathPfindIsCurrent(self) {
		t.Errorf("%s was judged a current pfind", self)
	}
	if v, ok := pathPfindCurrent.Load(self); !ok || v.(bool) {
		t.Errorf("the answer for %s was not cached as false: %v %v", self, v, ok)
	}
	missing := self + ".does-not-exist"
	if pathPfindIsCurrent(missing) {
		t.Errorf("a missing binary was judged current")
	}
}
