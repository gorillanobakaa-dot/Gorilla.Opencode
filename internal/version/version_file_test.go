package version

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// G0.4: VERSION is the one version source; emerge stamps the binary from it.
func TestVersionFileIsOneSemver(t *testing.T) {
	b, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	v := strings.TrimSpace(string(b))
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(v) {
		t.Fatalf("VERSION %q is not MAJOR.MINOR.PATCH; emerge stamps the binary from it", v)
	}
}
