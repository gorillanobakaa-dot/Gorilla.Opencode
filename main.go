package main

import (
	"fmt"
	"os"

	"github.com/opencode-ai/opencode/cmd"
	"github.com/opencode-ai/opencode/internal/bootstrap"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/osutil"
	"github.com/opencode-ai/opencode/internal/shadow"
	"github.com/opencode-ai/opencode/internal/version"
	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/dataroot"
)

func main() {
	defer logging.RecoverPanic("main", func() {
		logging.ErrorPersist("Application terminated due to unhandled panic")
	})

	cobra.MousetrapHelpText = ""
	// GORILLA OVERRIDE (2026-09-01): name the window before anything paints.
	//
	// Launched through conhost — which the Windows shortcut does so the app owns
	// its own window, and therefore its own taskbar icon — the title bar
	// otherwise reads "C:\Windows\System32\conhost.exe". That is the host's
	// path, not the program's name, and it is the first thing anyone sees.
	osutil.SetWindowTitle("Gorilla OpenCode")
	// Row 28: move an older installation into ~/.gorilla-opencode before
	// anything reads a path. Only here: never from a library or a test.
	moveToSingleRoot()
	bootstrap.EnsureWindowsDependencies()
	warnShadowCopy()
	cmd.Execute()
}

// moveToSingleRoot reports on stderr, so output on stdout stays clean. A failed
// move is not fatal: the old folders stay in use and the next start tries again.
func moveToSingleRoot() {
	switch outcome, err := dataroot.Migrate(); {
	case err != nil:
		fmt.Fprintf(os.Stderr, "note: could not move your settings and conversations to %s (%v).\n"+
			"They are still used where they are.\n", dataroot.Root(), err)
	case outcome == dataroot.Moved:
		fmt.Fprintf(os.Stderr, "note: your settings, sign-ins and conversations were copied to %s.\n"+
			"The old folders were left as they were.\n", dataroot.Root())
	}
}

// warnShadowCopy prints one line on stderr when an older gorilla-opencode comes
// first on PATH (owner rule 2026-12-17). The child run of `--version` that the
// check itself makes sets GORILLA_NO_SHADOW_CHECK, so it cannot recurse.
func warnShadowCopy() {
	if os.Getenv("GORILLA_NO_SHADOW_CHECK") != "" {
		return
	}
	if w := shadow.DefaultEnv().Warning(version.Version); w != "" {
		fmt.Fprintln(os.Stderr, w)
	}
}
