package agent

import "testing"

func TestHasSearchIntent(t *testing.T) {
	for request, want := range map[string]bool{
		"":                            false,
		"yes":                         false,
		"ok, go ahead":                false,
		"da, continua":                false,
		"turn off the TV":             true,
		"find my old sessions":        true,
		"read the text in this image": true,
	} {
		if got := hasSearchIntent(request); got != want {
			t.Errorf("hasSearchIntent(%q) = %v, want %v", request, got, want)
		}
	}
}
