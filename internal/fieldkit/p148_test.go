package fieldkit

import (
	"strings"
	"testing"
)

// P148 (#5): a bare instruction ("Do JOB 1") is not answered with an unrelated tool.
func TestBareInstructionOffersNoUnrelatedTool(t *testing.T) {
	for _, m := range []string{"Do JOB 1", "do job 2", "Do JOB 1."} {
		if got := contentWordCount(m); got >= 2 {
			t.Errorf("%q has %d content words, want fewer than 2", m, got)
		}
		h, err := Hint(m, true, true)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(h, "sessions-nested") {
			t.Errorf("%q was answered with an unrelated tool: %s", m, h)
		}
	}
	if contentWordCount("check my firewall rules before I push") < 2 {
		t.Errorf("a real request must still be matched")
	}
}
