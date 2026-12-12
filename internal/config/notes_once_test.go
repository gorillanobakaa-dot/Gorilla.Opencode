package config

import "testing"

func TestNotesAreSaidOnce(t *testing.T) {
	resetNotesSaidForTest()
	if got := NotesNotYetSaid([]string{"a", "b"}); len(got) != 2 {
		t.Fatalf("first: %v", got)
	}
	if got := NotesNotYetSaid([]string{"a", "b", "c"}); len(got) != 1 || got[0] != "c" {
		t.Fatalf("repeat: %v", got)
	}
	if SaidBefore("k") || !SaidBefore("k") {
		t.Fatal("SaidBefore")
	}
}
