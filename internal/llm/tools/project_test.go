package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeProgram puts an empty program on PATH, and nothing else.
func fakeProgram(t *testing.T, names ...string) {
	t.Helper()
	bin := t.TempDir()
	for _, n := range names {
		if runtime.GOOS == "windows" {
			n += ".exe"
		}
		if err := os.WriteFile(filepath.Join(bin, n), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
}

func projectCall(t *testing.T, dir, command string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"command": command, "workdir": dir, "timeout": 5000})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The replay cases: each job runs with no command chosen by the model.
func TestTheProgramPicksTheCommand(t *testing.T) {
	fakeProgram(t, "cargo", "go", "npm", "python", "cmake")
	for _, c := range []struct{ marker, job, want string }{
		{"Cargo.toml", "build", "cargo build"},
		{"Cargo.toml", "test", "cargo test"},
		{"Cargo.toml", "deps", "cargo tree --depth 1"},
		{"go.mod", "build", "go build ./..."},
		{"go.mod", "test", "go test ./..."},
		{"package.json", "build", "npm run build"},
		{"pyproject.toml", "test", "python -m pytest"},
		{"CMakeLists.txt", "build", "cmake --build build"},
		{"README.md", "git", "git status --short --branch"},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, c.marker), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		out, ran, answer := ExpandProject(projectCall(t, dir, "project "+c.job))
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if ran != c.want || got["command"] != c.want || answer != "" {
			t.Errorf("%s, project %s: ran %q, call %s, answer %q", c.marker, c.job, ran, out, answer)
		}
		if got["workdir"] != dir || got["timeout"] != float64(5000) {
			t.Errorf("the other arguments changed: %s", out)
		}
	}
}

func TestNothingRunsWhenThereIsNothingToRun(t *testing.T) {
	fakeProgram(t)
	empty, rust := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(rust, "Cargo.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ dir, command, want string }{
		{empty, "project build", "no project file"},
		{rust, "project build", "not installed"},
		{rust, "project", "Use one of"},
		{rust, "project deploy", "Use one of"},
		{rust, "project info", "cargo: NOT INSTALLED"},
	} {
		in := projectCall(t, c.dir, c.command)
		out, ran, answer := ExpandProject(in)
		if out != in || ran != "" || !strings.Contains(answer, c.want) {
			t.Errorf("%q: ran %q, answer %q", c.command, ran, answer)
		}
	}
}

func TestOtherCommandsAreLeftAlone(t *testing.T) {
	for _, command := range []string{"git status", "project build; del x", "project build --release", "projects build", "echo project build", ""} {
		in := projectCall(t, t.TempDir(), command)
		if out, ran, answer := ExpandProject(in); out != in || ran != "" || answer != "" {
			t.Errorf("%q was changed: %q %q %q", command, out, ran, answer)
		}
	}
}
