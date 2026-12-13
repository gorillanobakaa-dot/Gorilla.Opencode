package config

import (
	"strings"
	"testing"
)

// Plan G2.4: economy says what it limits, and the spending limits persist and
// are off until set.
func TestWorkLimitsAndHonestEconomy(t *testing.T) {
	if !strings.Contains(WorkModes[0].Layman, "limits helpers only") {
		t.Errorf("economy does not say it limits helpers only: %q", WorkModes[0].Layman)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := SetWorkLimits(WorkLimits{}); err != nil {
		t.Fatal(err)
	}
	if got := CurrentWorkLimits(); got != (WorkLimits{}) {
		t.Fatalf("limits must start off, got %+v", got)
	}
	want := WorkLimits{TurnTokens: 200_000, SessionUSD: 2.5, CheapReaders: true}
	if err := SetWorkLimits(want); err != nil {
		t.Fatal(err)
	}
	if got := CurrentWorkLimits(); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if ok, _, err := SetWorkLimitFromArgs("budget $4"); !ok || err != nil || CurrentWorkLimits().SessionUSD != 4 {
		t.Fatalf("/work budget $4: %v %v %+v", ok, err, CurrentWorkLimits())
	}
	if ok, _, err := SetWorkLimitFromArgs("tokens many"); !ok || err == nil {
		t.Fatal("/work tokens many must be refused")
	}
	if ok, _, _ := SetWorkLimitFromArgs("economy"); ok {
		t.Fatal("a mode name is not a limit")
	}
}
