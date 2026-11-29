package provider

import "testing"

func TestTuneStateRetriesAfterFailureAndStopsOnceApplied(t *testing.T) {
	s := &tuneState{}
	if !s.begin() || s.begin() {
		t.Fatal("exactly one attempt may run at a time")
	}
	s.end(false)
	if !s.begin() {
		t.Fatal("a failed tune must be retried")
	}
	s.end(true)
	if s.begin() {
		t.Fatal("an applied tune is final")
	}
	f := &tuneState{}
	for i := 0; i < tuneAttempts; i++ {
		if !f.begin() {
			t.Fatalf("attempt %d refused", i+1)
		}
		f.end(false)
	}
	if f.begin() {
		t.Fatal("attempts must be bounded")
	}
}

func TestOffEffortAvoidsNoneForInkling(t *testing.T) {
	if got := offEffort("thinkingmachines/Inkling-2-mini"); got != "low" {
		t.Errorf("inkling: %q", got)
	}
	if got := offEffort("google/gemma-4-12b-qat"); got != "none" {
		t.Errorf("gemma: %q", got)
	}
}
