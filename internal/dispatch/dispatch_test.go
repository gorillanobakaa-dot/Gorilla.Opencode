package dispatch

import (
	"strings"
	"testing"
)

func req() Request { return Request{Brief: "b.md", Title: "T", Cwd: "w"} }

func TestFirstProviderWins(t *testing.T) {
	p, err := Choose(req())
	if err != nil || p.Agent != "claude" {
		t.Fatalf("got %+v %v", p, err)
	}
	if strings.Join(p.Argv, " ") != "fieldkit task start b.md --agent claude --title T --cwd w" {
		t.Fatalf("argv %v", p.Argv)
	}
}

func TestCreditsShiftToNextProvider(t *testing.T) {
	r := req()
	r.Exhausted = []string{"Claude", "codex"}
	p, err := Choose(r)
	if err != nil || p.Agent != "kiro" || len(p.Skipped) != 2 {
		t.Fatalf("got %+v %v", p, err)
	}
}

func TestAllExhaustedWaits(t *testing.T) {
	r := req()
	r.Exhausted = DefaultOrder
	if _, err := Choose(r); err == nil {
		t.Fatal("want error")
	}
}

func TestNeedsBriefAndTitle(t *testing.T) {
	if _, err := Choose(Request{Title: "T"}); err == nil {
		t.Fatal("no brief")
	}
	if _, err := Choose(Request{Brief: "b"}); err == nil {
		t.Fatal("no title")
	}
}

func TestHandoff(t *testing.T) {
	h := Handoff("claude", "kiro", "b.md", []string{"x"}, []string{"y"})
	for _, w := range []string{"claude -> kiro", "- x", "- y"} {
		if !strings.Contains(h, w) {
			t.Fatalf("missing %q", w)
		}
	}
}
