package assets

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// The installer checklist wants hicolor icons at 16, 32, 48, 64, 128 and 256 px. The .deb (goreleaser) and the Arch
// package (PKGBUILD) each list sizes by hand; this keeps both, and the embedded files, in step.
func TestEveryChecklistIconSizeIsShippedEverywhere(t *testing.T) {
	goreleaser, err := os.ReadFile("../../.goreleaser.yml")
	if err != nil {
		t.Fatal(err)
	}
	pkgbuild, err := os.ReadFile("../../packaging/PKGBUILD")
	if err != nil {
		t.Fatal(err)
	}
	for _, sz := range []int{16, 32, 48, 64, 128, 256} {
		if _, err := Icons.ReadFile(fmt.Sprintf("icons/gorilla-opencode-%d.png", sz)); err != nil {
			t.Errorf("%d px icon is not embedded: %v", sz, err)
		}
		if !strings.Contains(string(goreleaser), fmt.Sprintf("hicolor/%dx%d/apps", sz, sz)) {
			t.Errorf(".goreleaser.yml (.deb/.rpm) does not install the %d px icon", sz)
		}
		if !strings.Contains(string(pkgbuild), fmt.Sprintf(" %d ", sz)) {
			t.Errorf("packaging/PKGBUILD does not install the %d px icon", sz)
		}
	}
}
