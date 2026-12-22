package config

import "testing"

func TestFindRunModelRefusesUnknownNames(t *testing.T) {
	if id, ok := FindRunModel("definitely-not-a-model-p143"); ok {
		t.Fatalf("an unknown name resolved to %q: it must be refused, never swapped", id)
	}
	if _, ok := FindRunModel("   "); ok {
		t.Fatal("blank must not resolve")
	}
}

func TestApplyRunModelUnknownSaysSoAndEmptyDoesNothing(t *testing.T) {
	if err := ApplyRunModel(""); err != nil {
		t.Fatalf("empty request must do nothing: %v", err)
	}
	err := ApplyRunModel("definitely-not-a-model-p143")
	if err == nil {
		t.Fatal("unknown model must be refused")
	}
}

func TestRunModelRequestFlagBeatsEnvironment(t *testing.T) {
	t.Setenv(RunModelEnv, "from-env")
	if got := RunModelRequest("from-flag"); got != "from-flag" {
		t.Errorf("flag lost: %q", got)
	}
	if got := RunModelRequest(""); got != "from-env" {
		t.Errorf("env ignored: %q", got)
	}
}
