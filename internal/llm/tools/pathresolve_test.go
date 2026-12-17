package tools

import (
	"runtime"
	"strings"
	"testing"
)

func TestResolvePathWindowsRules(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows path rules")
	}
	const wd = `C:\proj`
	const tmp = `C:\Users\me\AppData\Local\Temp`
	cases := []struct {
		in, want   string
		translated bool
	}{
		{`src\a.go`, `C:\proj\src\a.go`, false},
		{`C:\x\y.txt`, `C:\x\y.txt`, false},
		{`/tmp/x`, tmp + `\x`, true},
		{`\tmp\x`, tmp + `\x`, true},
		{`/tmp`, tmp, true},
		{`/c/Users/me/f.txt`, `C:\Users\me\f.txt`, true},
		{`/dev/null`, `NUL`, true},
	}
	for _, c := range cases {
		got, translated, err := resolvePathFor("windows", wd, tmp, c.in)
		if err != nil || got != c.want || translated != c.translated {
			t.Errorf("%q: got %q translated=%v err=%v, want %q translated=%v", c.in, got, translated, err, c.want, c.translated)
		}
	}
}

func TestResolvePathWindowsRefusesUnknownRootedPath(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows path rules")
	}
	for _, in := range []string{"/Users/me/notes.txt", "/home/me/x", `\etc\hosts`, "/usr/bin/env"} {
		got, _, err := resolvePathFor("windows", `D:\proj`, `D:\tmp`, in)
		if err == nil {
			t.Fatalf("%q must be refused, got %q", in, got)
		}
		if strings.Contains(err.Error(), `D:\proj\Users`) || !strings.Contains(err.Error(), `D:\`) {
			t.Fatalf("%q: error must name the Windows path, not join the working folder: %v", in, err)
		}
	}
	_, _, err := resolvePathFor("windows", `D:\proj`, `D:\tmp`, "/Users/me/notes.txt")
	if err == nil || !strings.Contains(err.Error(), `D:\Users\me\notes.txt`) {
		t.Fatalf("want the corrected path in the error, got %v", err)
	}
}

func TestResolvePathOtherSystemsKeepOldBehavior(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX paths")
	}
	got, translated, err := resolvePathFor("linux", "/work", "/tmp", "/tmp/x")
	if err != nil || translated || got != "/tmp/x" {
		t.Fatalf("got %q %v %v", got, translated, err)
	}
	got, _, _ = resolvePathFor("linux", "/work", "/tmp", "a/b")
	if got != "/work/a/b" {
		t.Fatalf("got %q", got)
	}
}
