package shell

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"
)

// P145: a timeout says the limit, that the command was stopped and its exit state.
func TestTimeoutMessageNamesLimitAndStop(t *testing.T) {
	s := newTestShell(t)
	sleep := "sleep 20"
	if s.isPowerShell {
		sleep = "Start-Sleep 20"
	}
	_, stderr, code, interrupted, err := s.Exec(context.Background(), sleep, 700)
	if err != nil {
		t.Fatal(err)
	}
	if !interrupted || code == 0 {
		t.Fatalf("want interrupted and a non-zero exit, got %v/%d", interrupted, code)
	}
	for _, want := range []string{"Timed out", "700 ms", "STOPPED", "exit state"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("timeout message lacks %q: %q", want, stderr)
		}
	}
}

// P145: native stderr with exit code 0 is not an error and is not wrapped.
func TestNativeStderrWithExitZeroIsNotAFailure(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("PowerShell native stderr wrapping is Windows-only")
	}
	s := newTestShell(t)
	if !s.isPowerShell {
		t.Skip("no PowerShell")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, stderr, code, _, err := s.Exec(ctx, `cmd /c "echo progress-line 1>&2"`, 25000)
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Errorf("exit code %d, want 0 (stderr %q)", code, stderr)
	}
	for _, bad := range []string{"NativeCommandError", "FullyQualifiedErrorId", "CategoryInfo"} {
		if strings.Contains(stderr, bad) {
			t.Errorf("native stderr was wrapped (%s): %q", bad, stderr)
		}
	}
	if !strings.Contains(stderr, "progress-line") {
		t.Errorf("stderr text lost: %q", stderr)
	}
}

func TestRealCmdletErrorStillFails(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("PowerShell only")
	}
	s := newTestShell(t)
	if !s.isPowerShell {
		t.Skip("no PowerShell")
	}
	_, _, code, _, err := s.Exec(context.Background(), `Get-Item C:\no\such\path\p145`, 25000)
	if err != nil {
		t.Fatal(err)
	}
	if code == 0 {
		t.Error("a failing cmdlet must not report exit 0")
	}
}
