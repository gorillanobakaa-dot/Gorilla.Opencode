package cost

import (
	"testing"
	"time"
)

// P148 (#7): a Gemini 4 Hydrogen call through Antigravity is priced, not "$0.00".
func TestHydrogenIsPriced(t *testing.T) {
	p, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	for _, model := range []string{"gemini-4-hydrogen", "gemini-4-hydrogen-medium", "gemini-4-hydrogen-xhigh"} {
		table := TableFor("antigravity", model)
		r := p.Price(Call{Table: table, Model: model, Time: now, Input: 1_000_000, Output: 1_000_000})
		if !r.Priced || r.USD <= 0 {
			t.Errorf("%s via antigravity is unpriced (%s): the footer would say $0.00", model, r.Reason)
		}
	}
}
