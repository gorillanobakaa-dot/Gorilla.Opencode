package tools

import "testing"

func TestTranslateForPowerShell(t *testing.T) {
	const stop = " } else { Write-Error 'stopped: an earlier command failed' }"
	for in, want := range map[string]string{
		"cd /tmp/gorilla-web && ls -la": "cd /tmp/gorilla-web; if ($?) { Get-ChildItem -Force" + stop,
		"cd x && cargo check 2>&1":      "cd x; if ($?) { cargo check 2>&1" + stop,
		"ls -la src":                    "Get-ChildItem -Force src",
		"which rustc || echo missing":   "Get-Command rustc; if (-not $?) { echo missing }",
		"which cargo":                   "Get-Command cargo",
		"mkdir -p a/b":                  "New-Item -ItemType Directory -Force -Path a/b | Out-Null",
		"mkdir -p 'my dir'":             "New-Item -ItemType Directory -Force -Path 'my dir' | Out-Null",
		"head -5 f.txt":                 "Get-Content -TotalCount 5 f.txt",
		"head -n 20 f.txt":              "Get-Content -TotalCount 20 f.txt",
		"cargo check 2>&1 | head -30":   "cargo check 2>&1 | Select-Object -First 30",
		"ls -la src | head -5":          "Get-ChildItem -Force src | Select-Object -First 5",
		"cargo build && cargo test":     "cargo build; if ($LASTEXITCODE -eq 0) { cargo test" + stop,
		"cargo build || echo failed":    "cargo build; if ($LASTEXITCODE -ne 0) { echo failed }",
		"mkdir -p x && cd x":            "New-Item -ItemType Directory -Force -Path x | Out-Null; if ($?) { cd x" + stop,
		"mkdir -p":                      "",
		"head -5":                       "",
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

func TestWorkdirPrefixQuotesTheFolderLiterally(t *testing.T) {
	if got, want := workdirPrefix(true, "C:/a b/it's"), "Set-Location -LiteralPath 'C:/a b/it''s'; "; got != want {
		t.Errorf("powershell: got %q want %q", got, want)
	}
	if got, want := workdirPrefix(false, "/a b/it's"), "cd '/a b/it'"+`\''s' && `; got != want {
		t.Errorf("posix: got %q want %q", got, want)
	}
}

func TestWorkdirOutsideTheProjectIsRefused(t *testing.T) {
	if d, why := resolveWorkdir(""); d != "" || why != "" {
		t.Errorf("no workdir must pass quietly: %q %q", d, why)
	}
	dir := t.TempDir()
	if d, why := resolveWorkdir(dir); d != "" || why == "" {
		t.Errorf("a folder outside every root was accepted: %q %q", d, why)
	}
	if d, why := resolveWorkdir(dir + "/missing"); d != "" || why == "" {
		t.Errorf("a missing folder was accepted: %q %q", d, why)
	}
}
