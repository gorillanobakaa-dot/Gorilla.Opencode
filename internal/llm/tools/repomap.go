package tools

// P149 (4): a map of the code for small models. It lists files with their
// top-level functions and types (Go through go/ast, other languages through a
// small regex table in repomap_langs.yaml), limited to a token budget and
// cached by file modification time, so a small model finds code without
// reading whole files. Read-only; nothing here is tied to one provider.

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/opencode-ai/opencode/internal/config"
)

// RepomapToolName is the tool's wire name.
const RepomapToolName = "repomap"

const (
	repomapDefaultTokens = 2000
	repomapMaxTokens     = 8000
	repomapMaxFile       = 1 << 20 // bigger files are listed without names
)

//go:embed repomap_langs.yaml
var repomapLangsYAML []byte

type repomapLang struct {
	Ext      []string `yaml:"ext"`
	Patterns []struct {
		Kind string `yaml:"kind"`
		Re   string `yaml:"re"`
		re   *regexp.Regexp
	} `yaml:"patterns"`
}

var (
	repomapOnce  sync.Once
	repomapByExt map[string]*repomapLang
)

func repomapLangs() map[string]*repomapLang {
	repomapOnce.Do(func() {
		repomapByExt = map[string]*repomapLang{}
		var langs []*repomapLang
		if err := yaml.Unmarshal(repomapLangsYAML, &langs); err != nil {
			return
		}
		for _, l := range langs {
			ok := true
			for i := range l.Patterns {
				re, err := regexp.Compile(l.Patterns[i].Re)
				if err != nil {
					ok = false
					break
				}
				l.Patterns[i].re = re
			}
			if !ok {
				continue
			}
			for _, e := range l.Ext {
				repomapByExt[e] = l
			}
		}
	})
	return repomapByExt
}

type repomapEntry struct {
	mtime int64
	size  int64
	names []string
}

var repomapCache sync.Map // abs path -> repomapEntry

type repomapTool struct{}

// NewRepomapTool builds the repomap tool.
func NewRepomapTool() BaseTool { return repomapTool{} }

func (repomapTool) Info() ToolInfo {
	return ToolInfo{
		Name: RepomapToolName,
		Description: "A map of the code: every source file with its top-level functions and types, " +
			"cut to a token budget. Use it FIRST to find where something lives, then view only that file. " +
			"Go files are read exactly; Python, JS/TS, Rust, Java, C, Ruby, PHP and shell by simple patterns. " +
			"Read-only.",
		Parameters: map[string]any{
			"path":       map[string]any{"type": "string", "description": "Folder to map (default: the workspace)"},
			"max_tokens": map[string]any{"type": "integer", "description": "Size limit of the answer in tokens (default 2000, at most 8000)"},
		},
	}
}

type repomapParams struct {
	Path      string  `json:"path"`
	MaxTokens FlexInt `json:"max_tokens"`
}

func (repomapTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var p repomapParams
	if strings.TrimSpace(call.Input) != "" {
		if err := json.Unmarshal([]byte(call.Input), &p); err != nil {
			return NewTextErrorResponse(fmt.Sprintf("error parsing parameters: %s", err)), nil
		}
	}
	root := p.Path
	wd := config.WorkingDirectory()
	if root == "" {
		root = wd
	} else if !filepath.IsAbs(root) {
		root = filepath.Join(wd, root)
	}
	budget := int(p.MaxTokens)
	if budget <= 0 {
		budget = repomapDefaultTokens
	}
	if budget > repomapMaxTokens {
		budget = repomapMaxTokens
	}
	text, err := BuildRepomap(ctx, root, budget)
	if err != nil {
		return NewTextErrorResponse(err.Error()), nil
	}
	return NewTextResponse(text), nil
}

// repomapTokens is the rough size of text in tokens (4 characters each).
func repomapTokens(s string) int { return (len(s) + 3) / 4 }

var repomapSkipDir = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "target": true,
	"dist": true, "build": true, "__pycache__": true, "third_party": true,
}

// BuildRepomap maps root within budget tokens.
func BuildRepomap(ctx context.Context, root string, budget int) (string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is a file; give a folder", root)
	}
	var files []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || ctx.Err() != nil {
			return fs.SkipDir
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (repomapSkipDir[name] || strings.HasPrefix(name, ".")) {
				return fs.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".go" || repomapLangs()[ext] != nil {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)

	var b strings.Builder
	used, shown := 0, 0
	for _, f := range files {
		names := repomapNames(f)
		rel, err := filepath.Rel(root, f)
		if err != nil {
			rel = f
		}
		line := filepath.ToSlash(rel)
		if len(names) > 0 {
			line += ": " + strings.Join(names, ", ")
		}
		line += "\n"
		if used+repomapTokens(line) > budget {
			break
		}
		b.WriteString(line)
		used += repomapTokens(line)
		shown++
	}
	if shown < len(files) {
		fmt.Fprintf(&b, "... %d more file(s) not shown: the %d-token limit was reached. Map a subfolder with path=, or raise max_tokens.\n",
			len(files)-shown, budget)
	}
	if len(files) == 0 {
		return "No source files found under " + root, nil
	}
	return b.String(), nil
}

// repomapNames returns the top-level names of one file, cached by mtime+size.
func repomapNames(path string) []string {
	fi, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if v, ok := repomapCache.Load(path); ok {
		e := v.(repomapEntry)
		if e.mtime == fi.ModTime().UnixNano() && e.size == fi.Size() {
			return e.names
		}
	}
	var names []string
	if fi.Size() <= repomapMaxFile {
		if strings.EqualFold(filepath.Ext(path), ".go") {
			names = repomapGoNames(path)
		} else if data, err := os.ReadFile(path); err == nil {
			names = repomapRegexNames(strings.ToLower(filepath.Ext(path)), string(data))
		}
	}
	repomapCache.Store(path, repomapEntry{fi.ModTime().UnixNano(), fi.Size(), names})
	return names
}

func repomapGoNames(path string) []string {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if f == nil {
		_ = err
		return nil
	}
	var names []string
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			n := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) > 0 {
				n = recvName(d.Recv.List[0].Type) + "." + n
			}
			names = append(names, "func "+n)
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, s := range d.Specs {
				if ts, ok := s.(*ast.TypeSpec); ok {
					names = append(names, "type "+ts.Name.Name)
				}
			}
		}
	}
	return names
}

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	}
	return "?"
}

func repomapRegexNames(ext, src string) []string {
	l := repomapLangs()[ext]
	if l == nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimRight(line, "\r")
		for _, p := range l.Patterns {
			if m := p.re.FindStringSubmatch(line); m != nil && len(m) > 1 {
				names = append(names, p.Kind+" "+m[1])
				break
			}
		}
	}
	return names
}
