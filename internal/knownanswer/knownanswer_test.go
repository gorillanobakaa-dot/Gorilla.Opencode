package knownanswer

import (
	"strings"
	"testing"
)

func diffOf(files ...string) string {
	var b strings.Builder
	for _, f := range files {
		b.WriteString("diff --git a/" + f + " b/" + f + "\n--- a/" + f + "\n+++ b/" + f + "\n")
	}
	return b.String()
}

func TestJudge(t *testing.T) {
	r := Judge(diffOf(EntryPoints...))
	if r.Verdict != "MATCH" || r.Score != 100 {
		t.Fatalf("full answer: %+v", r)
	}
	r = Judge(diffOf(EntryPoints[0], "browser/app/profile/firefox.js"))
	if r.Verdict != "PARTIAL" || r.Score != 33 || len(r.Missing) != 2 || len(r.Extra) != 1 {
		t.Fatalf("partial: %+v", r)
	}
	r = Judge(diffOf("browser/app/profile/firefox.js"))
	if r.Verdict != "MISS" || !strings.Contains(r.Next, "do not build") {
		t.Fatalf("miss: %+v", r)
	}
	if r := Judge(""); r.Verdict != "MISS" {
		t.Fatalf("empty diff: %+v", r)
	}
}

func TestPromptIsProblemOnly(t *testing.T) {
	for _, e := range EntryPoints {
		parts := strings.Split(e, "/")
		if strings.Contains(Prompt, parts[len(parts)-1]) {
			t.Fatalf("prompt leaks %s", e)
		}
	}
}

func TestFilesDedupe(t *testing.T) {
	if got := Files(diffOf("a", "a", "b")); len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}
