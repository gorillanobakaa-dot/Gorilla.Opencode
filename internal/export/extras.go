package export

// P146: what the program did around the messages, for the export.
//
// The stored conversation holds the messages only. Extras holds the rest of
// the run (internal/trace): the header, what each call to the model carried,
// what was left out, the hooks, the clock of every tool, the /model switches,
// and the warnings of this run. It is data handed in, so Render stays a pure
// function: with no Extras it writes what it always wrote.

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/trace"
)

// Extras is the run's own record, beside the stored messages.
type Extras struct {
	Header trace.Header
	Events []trace.Event
	Logs   []logging.LogMessage
	// Lost is how many of the oldest events were dropped to stay in the limit.
	Lost int
}

func (x Extras) empty() bool {
	return x.Header == (trace.Header{}) && len(x.Events) == 0 && len(x.Logs) == 0
}

// shellProbe finds the shell and its version. A variable so a test can replace
// it: the real one starts a program.
var shellProbe = probeShell

// LiveExtras is the record of this run for one session. It starts the shell
// once to ask its version (a few hundred milliseconds), so it is for writing an
// export, never for a loop.
func LiveExtras(sessionID string) Extras {
	h := trace.GetHeader()
	if h.ShellVersion == "" {
		name, ver := shellProbe(h.Shell)
		if h.Shell == "" {
			h.Shell = name
		}
		h.ShellVersion = ver
	}
	if h.OS == "" {
		h.OS = runtime.GOOS + "/" + runtime.GOARCH
	}
	return Extras{Header: h, Events: trace.Events(sessionID), Logs: recentLogs(), Lost: trace.Lost()}
}

// probeShell names the shell the shell tool uses and asks it for its version.
// Both come back empty rather than wrong when they cannot be found.
func probeShell(configured string) (name, version string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if runtime.GOOS == "windows" {
		exe := configured
		if exe == "" {
			exe = "powershell.exe"
		}
		out, err := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-Command",
			"$PSVersionTable.PSVersion.ToString()").Output()
		if err != nil {
			return exe, ""
		}
		return "PowerShell (" + exe + ")", strings.TrimSpace(string(out))
	}
	exe := configured
	if exe == "" {
		exe = os.Getenv("SHELL")
	}
	if exe == "" {
		exe = "/bin/sh"
	}
	out, err := exec.CommandContext(ctx, exe, "--version").Output()
	if err != nil {
		return exe, ""
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return exe, first
}

// getters for event data: values are native Go numbers in memory and float64
// after a JSON round trip.
func num(d map[string]any, k string) int64 {
	switch v := d[k].(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	}
	return 0
}

func flt(d map[string]any, k string) float64 {
	switch v := d[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return 0
}

func str(d map[string]any, k string) string {
	s, _ := d[k].(string)
	return s
}

func boolean(d map[string]any, k string) bool {
	b, _ := d[k].(bool)
	return b
}
