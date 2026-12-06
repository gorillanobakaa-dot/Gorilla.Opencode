package tools

// GORILLA OVERRIDE (2026-12-06): `project info|git|deps|build|test`.
//
// A 24B local model asked to build a Rust project tried `which cargo`, `ls -la`,
// `cd /tmp && ...` and a misspelt `Cargo.toml -v` before one cargo command. What
// to run is not a question for a model: the files in the folder answer it. The
// model names the job and the program picks the command.
//
// The command is put in the call BEFORE the hooks, the permission question and the
// shell see it, so each of them judges the real command, exactly as if the model
// had typed it. `project info` runs nothing.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/hostprobe"
)

// projectKind is one build system: the file that shows it and its commands.
type projectKind struct {
	marker, program   string
	deps, build, test string
}

// The order decides when a folder has several.
var projectKinds = []projectKind{
	{"Cargo.toml", "cargo", "cargo tree --depth 1", "cargo build", "cargo test"},
	{"go.mod", "go", "go list -m all", "go build ./...", "go test ./..."},
	{"package.json", "npm", "npm ls --depth=0", "npm run build", "npm test"},
	{"pyproject.toml", "python", "python -m pip list", "", "python -m pytest"},
	{"requirements.txt", "python", "python -m pip list", "", "python -m pytest"},
	{"CMakeLists.txt", "cmake", "", "cmake --build build", "ctest --test-dir build"},
}

const projectUsage = "Use one of: project info, project git, project deps, project build, project test."

func projectKindsIn(dir string) []projectKind {
	var out []projectKind
	for _, k := range projectKinds {
		if st, err := os.Stat(filepath.Join(dir, k.marker)); err == nil && !st.IsDir() {
			out = append(out, k)
		}
	}
	return out
}

// ExpandProject looks at a shell call. When its command is `project JOB` it
// returns the call with the real command in place, or, when there is nothing to
// run, the answer itself. Any other call comes back unchanged.
func ExpandProject(input string) (expanded, ran, answer string) {
	var args map[string]any
	if json.Unmarshal([]byte(input), &args) != nil {
		return input, "", ""
	}
	command, _ := args["command"].(string)
	words := strings.Fields(command)
	if len(words) == 0 || len(words) > 2 || words[0] != "project" {
		return input, "", ""
	}
	dir, _ := args["workdir"].(string)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(config.WorkingDirectory(), dir)
	}
	job := ""
	if len(words) == 2 {
		job = words[1]
	}
	kinds := projectKindsIn(dir)
	switch job {
	case "info":
		return input, "", projectInfo(dir, kinds)
	case "git":
		ran = "git status --short --branch"
	case "deps", "build", "test":
		if len(kinds) == 0 {
			return input, "", "Nothing was run: no project file in " + dir + ". Set workdir to the project's folder. " + projectUsage
		}
		ran = map[string]string{"deps": kinds[0].deps, "build": kinds[0].build, "test": kinds[0].test}[job]
		if ran == "" {
			return input, "", fmt.Sprintf("Nothing was run: a %s project has no %s command.", kinds[0].marker, job)
		}
		if _, err := exec.LookPath(kinds[0].program); err != nil {
			return input, "", fmt.Sprintf("Nothing was run: %s needs %s, and it is not installed. Tell the person.", kinds[0].marker, kinds[0].program)
		}
	default:
		return input, "", "Nothing was run. " + projectUsage
	}
	args["command"] = ran
	b, err := json.Marshal(args)
	if err != nil {
		return input, "", ""
	}
	return string(b), ran, ""
}

// projectInfo says what is here, from the files and the probe. No command runs.
func projectInfo(dir string, kinds []projectKind) string {
	var b strings.Builder
	fmt.Fprintf(&b, "folder: %s\n", dir)
	if len(kinds) == 0 {
		b.WriteString("project files: none known here\n")
	}
	for _, k := range kinds {
		where := "NOT INSTALLED"
		if p, err := exec.LookPath(k.program); err == nil {
			where = p
		}
		fmt.Fprintf(&b, "project file: %s (%s: %s)\n", k.marker, k.program, where)
	}
	git := "no"
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			git = "yes, root " + d
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	f := hostprobe.Get()
	fmt.Fprintf(&b, "git repository: %s\ncomputer: %s, %s, %d processors\nshell: %s", git, f.OSName, f.Arch, f.CPUs, f.Shell)
	return b.String()
}
