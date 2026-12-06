package tools

import "testing"

func TestLiveQuestionsGoToTheWebNotTheScholarlyIndex(t *testing.T) {
	for q, want := range map[string]string{
		"London temperature right now":   "web",
		"weather in Bucharest tomorrow":  "web",
		"EUR USD exchange rate":          "web",
		"latest news about the election": "web",
		"CRISPR off-target effects":      "scholar",
		"graph neural networks survey":   "scholar",
		"":                               "scholar",
	} {
		if got := defaultSearchSource(q, true); got != want {
			t.Errorf("%q: got %s, want %s", q, got, want)
		}
		if got := defaultSearchSource(q, false); got != "scholar" {
			t.Errorf("%q with no web route: got %s, want scholar", q, got)
		}
	}
}
