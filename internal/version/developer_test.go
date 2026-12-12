package version

import "testing"

func TestIsDeveloperBuild(t *testing.T) {
	for v, want := range map[string]bool{
		"v0.1.173-0.20261208165752-e03b56a0d61b+dirty": true,
		"v0.1.173-0.20261208165752-e03b56a0d61b":       false,
		"v0.0.0-20261208-abc+dirty":                    true,
		"unknown":                                      true,
		"v0.1.174":                                     false,
		"v0.1.174-rc1":                                 false,
	} {
		if got := IsDeveloperBuild(v); got != want {
			t.Errorf("%q: got %v want %v", v, got, want)
		}
	}
}
