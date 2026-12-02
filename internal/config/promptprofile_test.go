package config

import "testing"

func TestPromptProfileIsPerModelAndBounded(t *testing.T) {
	const small, other = "profile-test-small", "profile-test-other"
	t.Cleanup(func() { _, _ = StepPromptProfile(small, +2) })
	if got := PromptProfile(small); got != ProfileFull {
		t.Fatalf("default: %q", got)
	}
	for _, want := range []string{ProfileCompact, ProfileMinimal, ProfileMinimal} {
		got, err := StepPromptProfile(small, -1)
		if err != nil || got != want {
			t.Fatalf("step down: %q %v, want %q", got, err, want)
		}
	}
	if PromptProfile(other) != ProfileFull {
		t.Fatal("one model's profile changed another's")
	}
	for _, part := range []string{"preamble", "precedence", "scope", "honesty", "tools"} {
		if !ProfileKeeps(small, part) {
			t.Errorf("minimal must keep %s", part)
		}
	}
	if ProfileKeeps(small, "method") || !ProfileKeeps(other, "method") {
		t.Fatal("method: dropped for the small model only")
	}
}
