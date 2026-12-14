package fieldkit

import (
	"errors"
	"strings"
	"testing"
)

func TestManToolPage(t *testing.T) {
	p, err := Man("academic-accessed")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"NAME", "SYNOPSIS", "fieldkit run academic-accessed FOLDER URL", "WHERE TO RUN", "SAFETY", "ERRORS"} {
		if !strings.Contains(p, want) {
			t.Errorf("page lacks %q:\n%s", want, p)
		}
	}
}

func TestManCommandPageAcceptsAlias(t *testing.T) {
	for _, n := range []string{"fieldkit accept list", "fk accept list", "accept list"} {
		p, err := Man(n)
		if err != nil || !strings.Contains(p, "SYNOPSIS\n  fieldkit accept list") {
			t.Fatalf("%q: %v\n%s", n, err, p)
		}
	}
}

func TestManUnknown(t *testing.T) {
	if _, err := Man("no-such-thing-xyz"); !errors.Is(err, ErrNoManPage) {
		t.Fatalf("got %v", err)
	}
}
