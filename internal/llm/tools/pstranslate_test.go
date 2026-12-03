package tools

import "testing"

func TestTranslateForPowerShell(t *testing.T) {
	const stop = " } else { Write-Error 'stopped: an earlier command failed' }"
	for in, want := range map[string]string{
		"cd /tmp/gorilla-web && ls -la": "cd /tmp/gorilla-web; if ($?) { Get-ChildItem -Force" + stop,
		"cd x && cargo check 2>&1":      "cd x; if ($?) { cargo check 2>&1" + stop,
		"ls -la src":                    "Get-ChildItem -Force src",
		"which rustc || echo missing":   "which rustc; if (-not $?) { echo missing }",
		"git status":                    "",
		`echo "a && b"`:                 "",
		"a && b || c":                   "",
		"a; b && c":                     "",
		"if ($x) { a && b }":            "",
		"ls -laR":                       "",
	} {
		got, ok := translateForPowerShell(in)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q, %v; want %q", in, got, ok, want)
		}
	}
}
