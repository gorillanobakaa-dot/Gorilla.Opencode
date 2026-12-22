package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repomapFixture(t *testing.T) string {
	d := t.TempDir()
	w := func(name, body string) {
		p := filepath.Join(d, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("main.go", "package main\n\ntype Server struct{}\n\nfunc (s *Server) Start() {}\n\nfunc main() {}\n")
	w("util/helpers.py", "import os\n\nclass Loader:\n    def load(self):\n        pass\n\ndef parse_args():\n    pass\n")
	w("web/app.ts", "export function render() {}\nexport class View {}\nexport interface Props {}\n")
	w("node_modules/x/skip.js", "function hidden() {}\n")
	return d
}

func TestRepomapListsExpectedNames(t *testing.T) {
	d := repomapFixture(t)
	out, err := BuildRepomap(context.Background(), d, 2000)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"main.go: ", "type Server", "func Server.Start", "func main",
		"util/helpers.py: ", "class Loader", "def parse_args", "web/app.ts: ", "function render", "class View", "interface Props"} {
		if !strings.Contains(out, want) {
			t.Errorf("map lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "hidden") || strings.Contains(out, "node_modules") {
		t.Errorf("node_modules must be skipped:\n%s", out)
	}
}

func TestRepomapStaysUnderTokenLimit(t *testing.T) {
	d := t.TempDir()
	for i := 0; i < 200; i++ {
		os.WriteFile(filepath.Join(d, "f"+string(rune('a'+i%26))+string(rune('a'+i/26))+".go"),
			[]byte("package p\nfunc SomeLongFunctionName() {}\n"), 0o644)
	}
	out, err := BuildRepomap(context.Background(), d, 100)
	if err != nil {
		t.Fatal(err)
	}
	body := out[:strings.Index(out, "... ")]
	if repomapTokens(body) > 100 {
		t.Fatalf("%d tokens, limit 100", repomapTokens(body))
	}
	if !strings.Contains(out, "more file(s) not shown") {
		t.Fatal("must say that files were left out")
	}
}

func TestRepomapCacheFollowsMtime(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "a.go")
	os.WriteFile(f, []byte("package p\nfunc One() {}\n"), 0o644)
	if n := repomapNames(f); len(n) != 1 || n[0] != "func One" {
		t.Fatal(n)
	}
	os.WriteFile(f, []byte("package p\nfunc One() {}\nfunc Two() {}\n"), 0o644)
	if n := repomapNames(f); len(n) != 2 {
		t.Fatalf("cache must refresh when the file changes: %v", n)
	}
}
