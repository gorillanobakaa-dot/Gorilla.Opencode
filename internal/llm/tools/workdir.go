package tools

import (
	"fmt"
	"os"
	"strings"

	"github.com/opencode-ai/opencode/internal/config"
)

// resolveWorkdir checks the optional workdir argument of the shell tool (F8).
// It returns the absolute folder, or "" with a sentence for the model. The
// folder must exist and lie inside a workspace root: workdir is a convenience
// for `cd X; ...`, never a way past the folder rules.
func resolveWorkdir(asked string) (dir, problem string) {
	asked = strings.TrimSpace(asked)
	if asked == "" {
		return "", ""
	}
	abs, _, err := ResolvePath(asked)
	if err != nil {
		return "", "workdir " + asked + ": " + err.Error()
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return "", fmt.Sprintf("workdir %s is not an existing folder, so this command was NOT run. Give a folder that exists.", abs)
	}
	if _, ok := config.RootFor(abs); !ok {
		return "", fmt.Sprintf("workdir %s is outside the project folders, so this command was NOT run. Ask the person to add the folder with /add-dir.", abs)
	}
	return abs, ""
}

// workdirPrefix is what runs before the command so it starts in dir: a
// Set-Location for PowerShell, a cd for a POSIX shell. The folder is quoted
// literally, so a name with a quote or a space cannot change the command.
func workdirPrefix(powershell bool, dir string) string {
	if powershell {
		return "Set-Location -LiteralPath '" + strings.ReplaceAll(dir, "'", "''") + "'; "
	}
	return "cd '" + strings.ReplaceAll(dir, "'", `'\''`) + "' && "
}
