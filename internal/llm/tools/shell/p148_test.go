package shell

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// P148: a foreground command that reaches its time limit is NOT killed. It is
// handed over (OnDetach), keeps running, and its work is done in the end.
func TestForegroundTimeoutDoesNotKillTheProcess(t *testing.T) {
	s := newTestShell(t)
	marker := filepath.Join(t.TempDir(), "marker.txt")

	ended := make(chan int, 1)
	old := OnDetach
	OnDetach = func(d Detached) (int, string) {
		go func() {
			d.Wait()
			code, _ := d.ExitCode()
			ended <- code
			d.Cleanup()
		}()
		return 42, "log-file"
	}
	t.Cleanup(func() { OnDetach = old })

	cmd := "sleep 3; echo finished > '" + marker + "'"
	if s.isPowerShell {
		cmd = "Start-Sleep 3; Set-Content -Path '" + marker + "' -Value finished"
	}
	_, stderr, _, interrupted, det, err := s.ExecDetach(context.Background(), cmd, 700)
	if err != nil {
		t.Fatal(err)
	}
	if det == nil || det.ID != 42 {
		t.Fatalf("want the command handed over as id 42, got %+v (stderr %q)", det, stderr)
	}
	if interrupted {
		t.Errorf("a command left running must not be reported as interrupted")
	}
	if strings.Contains(stderr, "STOPPED") {
		t.Errorf("the result says STOPPED but nothing was stopped: %q", stderr)
	}
	select {
	case code := <-ended:
		if code != 0 {
			t.Errorf("exit code %d, want 0: it was left alone and finished", code)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the command never ended")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the command was killed before its work was done: %v", err)
	}
	// The next command gets a fresh shell, not the busy one.
	if s.isAlive {
		t.Errorf("the busy shell must be handed over, not reused")
	}
}
