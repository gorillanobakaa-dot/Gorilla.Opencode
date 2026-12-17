package tools

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/osutil"
	"github.com/opencode-ai/opencode/internal/pathutil"
	"github.com/opencode-ai/opencode/internal/toolbox"
)

// GORILLA OVERRIDE: this tool did not exist upstream. It replaces the separate
// ls, glob and grep tools with one call backed by pfind
// (Scripts.For.Work/pfind), and it exists for two measured reasons.
//
// (1) Description cost. Those three tools carried 1,162 tokens of prose plus
// their schemas — ~1,485 tokens on EVERY turn, whether or not the agent
// searched anything. Three descriptions repeating WHEN TO USE / HOW TO USE /
// LIMITATIONS / TIPS is three times the boilerplate for one job: "where is
// this thing".
//
// (2) The round trip, which is the larger cost by an order of magnitude. grep
// returned PATHS ONLY, so it could never answer a question — only say where to
// look. The agent then had to call view, and view returns the whole file.
// Measured on internal/llm/tools: grep's answer was 16 tokens, the view that
// had to follow was 1,829. This tool returns the matching lines with context
// (132 tokens for the same question) and the second turn does not happen at
// all. At ~9,935 tokens of standing context per turn, a turn avoided is worth
// far more than any description saving.
//
// The three old tools remain in the tree as *.go.retired files — renamed so
// they no longer compile, not deleted. Reverting is renaming them back and
// re-registering (see internal/llm/agent/tools.go).

type FindParams struct {
	Query        string `json:"query"`
	Path         string `json:"path"`
	Glob         string `json:"glob"`
	Type         string `json:"type"`
	Regex        bool   `json:"regex"`
	Fuzzy        bool   `json:"fuzzy"`
	Recent       bool   `json:"recent"`
	ModifiedOnly bool   `json:"modified_only"`
	View         string `json:"view"`
	FilesOnly    bool   `json:"files_only"`
}

type FindResponseMetadata struct {
	Engine    string `json:"engine"`
	Truncated bool   `json:"truncated"`
	Bytes     int    `json:"bytes"`
	DurationS string `json:"duration_s"`
}

type findTool struct{}

const (
	FindToolName = "find"

	// findMaxFiles bounds how many files pfind may report.
	findMaxFiles = 15

	// findMaxPerFile bounds how many MATCHES are shown per file, with their
	// context. Without it one kernel file with 36 hits emitted every one of
	// them: the same query returned 35 KB before this cap and 10.5 KB after.
	// pfind prints "... N more match(es) in this file" when it bites, so the
	// agent can tell a capped result from a complete one.
	findMaxPerFile = 3

	// findMaxBytes bounds the RESULT, in bytes, which is the unit of the
	// resource actually at risk.
	//
	// This is deliberately far tighter than the 400 KB backstop in
	// NewTextResponse. That backstop exists to stop a catastrophe; this exists
	// to stop a slow bleed. Every tool result is appended to the message
	// history and re-sent on every later turn, so a 200 KB search result is not
	// a one-off — it is 200 KB added to the bill for the rest of the
	// conversation. The old grep tool capped MATCHES at 100 and returned
	// 2.4 MB by matching inside minified JSON; counting items is a proxy that
	// fails exactly when items are unusual. 32 KB is roughly 8,000 tokens: big
	// enough for a real answer with context, small enough that a pathological
	// match cannot quietly double a conversation.
	findMaxBytes = 32 * 1024

	// findMaxLineChars truncates individual output lines. 500 characters is
	// several code lines' worth; anything longer is minified/generated data
	// whose tail carries no information the head did not.
	findMaxLineChars = 500

	// findTimeout caps a single search. pfind searched a 354 MB tree in 131 ms
	// on the reference hardware; 30 s is a hang guard, not a budget — though a
	// no-path search of an entire home directory measured 27.8 s, so it is a
	// guard that real calls can approach.
	findTimeout = 30 * time.Second

	findDescription = `Search code and find files. This tool replaces grep, glob, ls, rg, ripgrep, list_dir, search_files and file_search — there are no separate tools for those here. Any time you want to search text, find a file, or see what is in a folder, call find. It works on very large trees (a 3.4 GB, 120,000-file kernel checkout searches in about 1.6 seconds).

WHAT IT RETURNS
By default it returns each matching line with 2 lines of context either side, grouped under the file path, usually enough to answer without reading the whole file.

Search results are ranked, best first: matches on the file's NAME, matches in its CONTENT, and how recently it changed are combined, so the likeliest file comes first even when you do not know the filename. The query text itself matches exactly: query="media decoder" finds that exact phrase, not the two words separately. Directory listings and glob-only file finds are plain lists, not ranked.

HOW TO USE IT
- Search inside files:      query="ath9k_hw_init"
- Search a specific tree:   query="rate control", path="/home/me/linux-7.1.2"
- Narrow by language:       query="kmalloc", type="c"
- Narrow by filename:       query="init", glob="*.h"
- Find files by name only:  glob="*.rs"        (no query needed)
- List what is in a folder:  path="src/audio"  (no query, no glob)
- Just the file paths:      query="TODO", files_only=true
- Regular expression:       query="ath9k_.*_init", regex=true
- Misremembered a name:     query="buldparser", fuzzy=true   (typo-tolerant name matching)
- Freshest results first:   query="decoder", recent=true     (recently-modified files rank first)
- Only work in progress:    query="TODO", modified_only=true (files with uncommitted git changes)

EXPLORING (the view argument)
- view="tree"  directory structure as a tree — the fastest way to understand a project's layout
- view="long"  files with permissions, size, modified time and git status badges (M=modified, ?=untracked); add recent=true to sort newest first
- view="code"  lines-of-code summary by language for a whole tree — instantly answers "what is this project written in and how big is it" (query is ignored in this view)
All views work with a path alone; tree and long also work with a query, showing the matches inside that view.

CHOOSING GOOD ARGUMENTS ON A BIG TREE
A kernel or browser checkout holds hundreds of thousands of files. An unnarrowed query there returns a truncated, low-value result. Narrow it:
- type is the strongest filter and the easiest to get right. Valid values include: c, cpp, rust, python, js, ts, go, java, sh, html, css, json, yaml, toml, md, sql, asm, make, cmake.
- path is the next strongest. If you know the subsystem, point at it.
- glob accepts *.ext, src/**/*.ts, and !*.min.js to EXCLUDE.

Notes
- query is a literal string unless you set regex=true. Search for "foo(bar)" or "a.b" directly; you do not need to escape anything.
- Skipped automatically: hidden files, anything .gitignore excludes, and common build/dependency junk (node_modules, build, dist, minified/compiled files). Search those explicitly by path if you really need them.
- Output is capped. If the result says TRUNCATED, "more matches in this file", or "only N shown", it is incomplete — narrow it with type, path or glob and search again. Do not draw conclusions from a cut-off result.
- "No matches found" means the search ran and nothing matched — try a shorter or less specific query before concluding the code is absent. A failed search says FAILED instead, which is not absence.`
)

// countSummary parses pfind's --count stderr line:
// "--- 27 file(s) matched, showing 15 ---". The "showing" clause only appears
// when the cap actually cut something.
var countSummary = regexp.MustCompile(`--- (\d+) file\(s\) matched(?:, showing (\d+))? ---`)

// normaliseGlob makes slash-containing globs behave the way every example in
// the description promises. pfind (like ripgrep overrides) matches a glob with
// a "/" in it against the full path of each candidate — which here is always
// absolute, so "src/**/*.ts" could never match anything. Anchoring it as
// "**/src/**/*.ts" matches that subtree at any depth, which is what the
// pattern means to the person typing it. Globs that already start with "**",
// "/" or "~" are left alone; a leading "!" (exclude) is preserved.
func normaliseGlob(g string) string {
	neg := ""
	if strings.HasPrefix(g, "!") {
		neg, g = "!", g[1:]
	}
	if strings.Contains(g, "/") && !strings.HasPrefix(g, "**") &&
		!strings.HasPrefix(g, "/") && !strings.HasPrefix(g, "~") {
		g = "**/" + g
	}
	return neg + g
}

func NewFindTool() BaseTool {
	return &findTool{}
}

func (f *findTool) Info() ToolInfo {
	return ToolInfo{
		Name:        FindToolName,
		Description: findDescription,
		Parameters: map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "Text or regex to find inside files. Omit to list files instead of searching them.",
			},
			"path": map[string]any{
				"type":        "string",
				"description": "Directory or file to search (defaults to the working directory).",
			},
			"glob": map[string]any{
				"type":        "string",
				"description": "Only consider files matching this glob, e.g. '*.go' or 'src/**/*.ts'. Capitals do not matter: 'readme.md' finds README.md. Prefix with ! to exclude. With type as well, a file must match BOTH.",
			},
			"type": map[string]any{
				"type":        "string",
				"description": "Restrict to one language: c, cpp, rust, python, js, ts, go, java, sh, html, css, json, yaml, toml, md, sql, asm, make, cmake. The best way to narrow a search on a large tree.",
			},
			"regex": map[string]any{
				"type":        "boolean",
				"description": "Treat query as a regular expression. Default false, meaning query is matched literally.",
			},
			"fuzzy": map[string]any{
				"type":        "boolean",
				"description": "Typo-tolerant filename matching: query='buldparser' still finds build_parser.py. Use when unsure of exact spelling.",
			},
			"recent": map[string]any{
				"type":        "boolean",
				"description": "Rank or sort recently-modified files first. Best for 'where did I just change X'.",
			},
			"modified_only": map[string]any{
				"type":        "boolean",
				"description": "Only files with uncommitted git changes (listings); in a search, rank them first. 'My work in progress'.",
			},
			"view": map[string]any{
				"type":        "string",
				"description": "Presentation: 'tree' = directory tree, 'long' = permissions/size/date/git-status table, 'code' = lines-of-code per language. Empty = normal search output.",
			},
			"files_only": map[string]any{
				"type":        "boolean",
				"description": "Return matching paths only, without the matching lines. Ignored when view is set.",
			},
		},
		Required: []string{},
	}
}

// The engine itself rides inside the binary, so a bare `curl`-installed
// gorilla-opencode can search on any machine with python3 — no package, no
// config, no path that only exists on the developer's computer. The vendored
// copy is kept hash-identical to its upstream (see TestVendoredPfindMatchesDevCopy);
// both are the same author's work, shipped under this repo's terms with the
// embedded copy's AGPL header intact.
//
//go:embed pfind.py
var embeddedPfind []byte

// findPfindPath locates the pfind engine, most-explicit first:
//
//  1. GORILLA_PFIND — an explicit override. If it is set but unusable that is
//     an error, not a fall-through: silently ignoring a typo'd override would
//     run a different engine than the one the user pointed at.
//  2. The native pfind.exe embedded in a `-tags toolbox` build (internal/toolbox:
//     extracted to the private cache, its sha256 checked before every run).
//     A plain build embeds none and this step is skipped.
//  3. `pfind` on PATH — a system install (the .deb ships /usr/bin/pfind).
//  4. The embedded pfind.py, extracted once into the user cache, run by python3.
//
// pfindEngine names which of these ran; the find result carries it.
//
// GORILLA OVERRIDE: when python3 is missing this REFUSES rather than falling
// back to a degraded search. An agent told "no matches" cannot tell that apart
// from "the search never ran", and will conclude the code does not exist.
// findPythonExe returns a Python 3 interpreter, and any arguments that must
// precede the script.
//
// GORILLA OVERRIDE (2026-09-01): Windows makes "is python installed" a harder
// question than it looks, in two ways this handles explicitly.
//
// The App Execution Alias: a fresh Windows install ships a zero-byte
// %LOCALAPPDATA%\Microsoft\WindowsApps\python3.exe that exists purely to open
// the Microsoft Store. exec.LookPath finds it, every "does python exist" check
// says yes, and then running it prints "Python was not found; run without
// arguments to install from the Microsoft Store" to stdout and exits non-zero.
// The session database has six search failures that are precisely this. The stub
// is detected by running it, not by trusting the path.
//
// The py launcher: py.exe is how a Windows Python is reachable without touching
// PATH, but bare `py` runs the DEFAULT interpreter, which is Python 2 if one is
// installed alongside. It is therefore always invoked as `py -3`. Rev 1 verified
// py.exe with -3 and then ran it without, proving something about an interpreter
// it did not go on to use.
func findPythonExe() (string, []string, error) {
	type candidate struct {
		name string
		args []string
	}
	candidates := []candidate{{"python3", nil}, {"python", nil}}
	if runtime.GOOS == "windows" {
		// py -3 is the most reliable way to reach a real Python 3 on Windows,
		// but it comes last: an explicit python3/python on PATH is what the
		// user chose, and choosing for them is how you end up in a different
		// virtualenv than the one they activated.
		candidates = append(candidates, candidate{"py", []string{"-3"}})
	}

	for _, c := range candidates {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		if !isWorkingPython3(path, c.args) {
			continue
		}
		return path, c.args, nil
	}
	return "", nil, fmt.Errorf("no working python 3 interpreter found")
}

// isWorkingPython3 runs the candidate and checks it really is a Python 3.
//
// Running it is the only reliable test on Windows: the Store stub is a real file
// at a real path that fails only when executed.
func isWorkingPython3(path string, preArgs []string) bool {
	args := append(append([]string{}, preArgs...), "--version")
	out, err := osutil.HideWindow(exec.Command(path, args...)).CombinedOutput()
	if err != nil {
		return false
	}
	text := string(out)
	// The stub answers successfully in some shells; its giveaway is the text.
	if strings.Contains(text, "was not found") || strings.Contains(text, "Microsoft Store") {
		return false
	}
	return strings.Contains(text, "Python 3")
}

var pathPfindCurrent sync.Map // path -> bool, so --help runs once per binary

// pathPfindIsCurrent reports whether the pfind at path accepts the flags the
// find tool passes. Running its --help is the test; the answer is cached.
func pathPfindIsCurrent(path string) bool {
	if v, ok := pathPfindCurrent.Load(path); ok {
		return v.(bool)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := osutil.HideWindow(exec.CommandContext(ctx, path, "--help")).CombinedOutput()
	ok := err == nil && strings.Contains(string(out), "--max-depth") &&
		strings.Contains(string(out), "--max-columns")
	pathPfindCurrent.Store(path, ok)
	return ok
}

func findPfindPath() (string, []string, error) {
	if env := os.Getenv("GORILLA_PFIND"); env != "" {
		st, err := os.Stat(env)
		if err != nil || st.IsDir() {
			return "", nil, fmt.Errorf("GORILLA_PFIND is set to %q but that is not a readable file", env)
		}
		python, preArgs, err := findPythonExe()
		if err != nil {
			return "", nil, fmt.Errorf("GORILLA_PFIND points at %s but python3 is not installed", env)
		}
		return python, append(preArgs, env), nil
	}
	if p, err := toolbox.Path("pfind"); err == nil {
		return p, nil, nil
	}
	// A pfind on PATH may predate the flags this tool passes (--max-depth,
	// --max-columns): then every search fails with "unrecognized arguments".
	// Such a copy is skipped and the embedded engine, which matches this code, runs.
	if p, err := exec.LookPath("pfind"); err == nil && pathPfindIsCurrent(p) {
		return p, nil, nil
	}
	python, preArgs, err := findPythonExe()
	if err != nil {
		// GORILLA OVERRIDE (2026-09-01): this message says "python3" on purpose.
		// It is the name to install on every platform this runs on, it is what
		// the packaging test asserts, and softening it to "python" sent Windows
		// users to the Microsoft Store stub that caused the failure.
		return "", nil, fmt.Errorf(
			"the find tool needs python3 (its search engine is a Python program embedded in this binary). " +
				"Install python3, or install a 'pfind' executable on PATH")
	}
	script, err := extractEmbeddedPfind()
	if err != nil {
		return "", nil, fmt.Errorf("could not extract the embedded search engine: %w", err)
	}
	return python, append(preArgs, script), nil
}

// extractEmbeddedPfind writes the embedded engine to the user cache, once per
// engine version. The filename carries a content hash, so a new binary with a
// new engine never runs a stale extract, and re-running never rewrites.
// cacheDirIsPrivate refuses a cache directory that other local users can write
// to (the file that lands there is about to be EXECUTED). The check, and why
// on Windows it is by location, now lives in internal/toolbox, which the
// embedded helpers share.
func cacheDirIsPrivate(dir string) error {
	return toolbox.CacheDirIsPrivate(dir)
}

// pfindEngine says which engine findPfindPath chose, for the result's metadata.
func pfindEngine(bin string, prefix []string) string {
	switch {
	case len(prefix) > 0:
		return "pfind.py (python)"
	case toolbox.IsToolboxFile(bin):
		return "pfind.exe (embedded)"
	default:
		return "pfind (" + bin + ")"
	}
}

func extractEmbeddedPfind() (string, error) {
	sum := sha256.Sum256(embeddedPfind)
	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		// No HOME/XDG (cron, containers). The world-writable temp dir gets a
		// per-uid subdirectory so another local user cannot pre-plant a file at
		// the predictable path and have this process execute it.
		cacheRoot = filepath.Join(os.TempDir(), fmt.Sprintf("gorilla-opencode-%d", os.Getuid()))
	}
	dir := filepath.Join(cacheRoot, "gorilla-opencode")
	target := filepath.Join(dir, fmt.Sprintf("pfind-%x.py", sum[:8]))
	// An existing file only counts if its BYTES are ours — a name and a size
	// are claims, not proof, and this file is about to be executed.
	if existing, err := os.ReadFile(target); err == nil && sha256.Sum256(existing) == sum {
		return target, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := cacheDirIsPrivate(dir); err != nil {
		return "", err
	}
	// Write-then-rename so a concurrent session never executes a half-written file.
	tmp, err := os.CreateTemp(dir, "pfind-*.tmp")
	if err != nil {
		return "", err
	}
	if _, err := tmp.Write(embeddedPfind); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return target, nil
}

func (f *findTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params FindParams
	if err := UnmarshalToolInput(call.Input, &params); err != nil {
		return NewTextErrorResponse(fmt.Sprintf("error parsing parameters: %s", err)), nil
	}

	searchPath := params.Path
	if searchPath == "" {
		searchPath = config.WorkingDirectory()
	}
	searchPath, _, rerr := ResolvePath(searchPath)
	if rerr != nil {
		return NewTextErrorResponse(rerr.Error()), nil
	}
	if _, err := os.Stat(searchPath); err != nil {
		return NewTextErrorResponse(fmt.Sprintf("path does not exist: %s", searchPath)), nil
	}

	// GORILLA OVERRIDE (2026-08-18): find PRINTS MATCHING LINES, so searching a
	// credential directory puts the key itself into the transcript, the model's
	// context and the session database. Refuse the search root outright; see
	// sensitive.go. A blocklist, deliberately not a sandbox.
	if why := RefuseSensitiveRead(searchPath); why != "" {
		return NewTextErrorResponse(why), nil
	}
	if why := refuseSensitiveGlob(params.Glob, searchPath); why != "" {
		return NewTextErrorResponse(why), nil
	}

	// GORILLA FIX (2026-08-19): refuse a doomed search UP FRONT rather than
	// spending thirty seconds discovering it is doomed.
	//
	// From a real run: asked "what is in my screenshots folder", a model ran a
	// CONTENT search (query) rooted at the home directory. That reads inside
	// every file on the machine — every source file, every PDF, every git
	// object — to look for a folder name. It timed out, and the model then
	// fell back to guessing paths through bash.
	//
	// The wider point, and the owner's: teaching a model where Pictures lives
	// is not a scalable answer, because there is always another convention.
	// Making the WRONG TOOL CALL FAIL FAST AND SAY WHY costs zero tokens,
	// works for every model including ones not yet released, and does not have
	// to be repeated on every turn. A tool that lets you walk into a
	// thirty-second wall and then shrugs is the actual defect.
	if why := doomedContentSearch(params, searchPath); why != "" {
		return NewTextErrorResponse(why), nil
	}
	if why := checkType(params.Type); why != "" {
		return NewTextErrorResponse(why), nil
	}
	// GORILLA FIX (2026-08-19), audit finding: modified_only outside a git
	// repository returned "No matches found" — identical to the answer you get
	// inside a repository with a clean tree.
	//
	// Those are different facts. One says "nothing has been edited"; the other
	// says "this question cannot be asked here". A model told the former will
	// report a clean working tree for a directory that has no version control
	// at all.
	if params.ModifiedOnly && !insideGitRepo(searchPath) {
		return NewTextErrorResponse(fmt.Sprintf(
			"modified_only asks git which files have uncommitted changes, and %s is not inside a "+
				"git repository — so there is no such information here. This is NOT the same as "+
				"'nothing has been modified'. Drop modified_only to search the files normally.",
			searchPath)), nil
	}

	if params.Query == "" && params.Glob == "" {
		// Listing mode still needs a shape; a bare directory listing is what
		// the old ls tool did, so keep that behaviour rather than erroring.
		params.FilesOnly = true
	}

	bin, prefix, err := findPfindPath()
	if err != nil {
		return NewTextErrorResponse(err.Error()), nil
	}

	switch params.View {
	case "", "tree", "long", "code":
	default:
		return NewTextErrorResponse(fmt.Sprintf(
			"invalid view %q — valid values: tree, long, code (or omit it for normal search output)", params.View)), nil
	}
	// view="code" aggregates a whole tree; a query has no meaning there and
	// would be misread as a path by the engine's positional parser.
	if params.View == "code" {
		params.Query = ""
	}

	// Tree rows and long-table rows are short and information-dense, so the
	// views get a higher entry budget than context-mode search output. The
	// byte cap still bounds everything.
	limit := findMaxFiles
	switch params.View {
	case "tree":
		limit = 40
	case "long":
		limit = 20
	}

	// All options go BEFORE the "--" separator; query and path go after it.
	// Without the separator a query like "-v" or "--help" would be parsed as a
	// pfind flag instead of searched for.
	args := append([]string{}, prefix...)
	depthCut := false // a plain listing cut at depth 2 (find_depthnote.go)
	args = append(args,
		"--no-color",
		"--count",
		"--limit", strconv.Itoa(limit),
		"--max", strconv.Itoa(findMaxPerFile),
		// One pathological line must not eat the byte budget. The crocodile
		// test (2026-08-17) matched a spell-checker wordlist: a single
		// multi-thousand-character line consumed space that could have held
		// ten more files' worth of real matches inside the 32 KB cap.
		// --max-columns-preview keeps the line's head with an explicit
		// "[... omitted end of long line]" marker instead of dropping it.
		"--max-columns", strconv.Itoa(findMaxLineChars),
		"--max-columns-preview",
	)
	if params.Glob != "" {
		// Names are matched WITHOUT regard to case. Asked on Windows for
		// "**/gemini.md", the tool answered "No matches found" while fifteen
		// files named GEMINI.md existed; the model found them on its fifth call
		// by guessing the capitals (2026-10-05). Nobody looking for a file by
		// name means "and only if I guessed its capitals".
		args = append(args, "--iglob", normaliseGlob(params.Glob))
	}
	if params.Type != "" {
		args = append(args, "--type", params.Type)
	}
	if params.Regex {
		args = append(args, "--regex")
	}
	if params.Fuzzy {
		args = append(args, "--fuzzy")
	}
	// GORILLA FIX (2026-08-19), from the search-strategy audit: if the caller
	// EXPLICITLY named a hidden or ignored path, show it to them.
	//
	// Measured on this repository: glob=".github/**" returned "No matches
	// found" while .github/workflows/ held build.yml, ci.yml and release.yml.
	// A model asked "does this project have CI?" is told no, and answers no.
	// The skip is correct as a DEFAULT — nobody wants node_modules in every
	// result — and indefensible when the request names the thing being
	// skipped. Typing ".github/**" is not ambiguous.
	if wantsHidden(params) {
		args = append(args, "--hidden", "--no-ignore-vcs")
	}
	if params.ModifiedOnly {
		// Listings FILTER to uncommitted files; searches add the git signal to
		// the ranking fusion (pfind does not filter search results by git
		// state — the boost is what its RRF design provides).
		args = append(args, "--git-dirty")
		if params.Query != "" {
			args = append(args, "--dirty-boost")
		}
	}
	if params.Recent {
		if params.Query != "" {
			args = append(args, "--recency-boost")
		} else {
			args = append(args, "--sortr", "modified")
		}
	}

	switch params.View {
	case "tree":
		args = append(args, "--tree")
	case "long":
		args = append(args, "--long")
	case "code":
		// GORILLA FIX (2026-08-19), audit finding: cap the file size.
		//
		// view=code counts lines by language across a whole tree, and it was
		// doing that to EVERY file — including 1.1 GB of .deb and .tar.zst
		// release artefacts sitting in this repository's build directory.
		// MEASURED: 30-second timeout before, 1.6 seconds after. The answer
		// was not merely slow, it was never arriving.
		//
		// 2 MB is far above any real source file and far below any binary
		// worth mistaking for one. Counting "lines" in a compiled package is
		// not a cheaper version of the right answer, it is a meaningless one.
		args = append(args, "--code", "--max-filesize", "2M")
	default:
		if params.Query == "" {
			if params.Recent || params.ModifiedOnly {
				// Sorted/filtered listings go through pfind's exploratory
				// mode (its --files fast path neither sorts nor consults
				// git); one path per line keeps it compact.
				args = append(args, "--oneline")
			} else {
				// Plain listing: --files lists what would be searched. Depth-
				// limit it like ls would, so a kernel-sized tree does not
				// answer with its first 15 files in traversal order. pfind
				// caps the count and prints "... and N more" when it cuts.
				args = append(args, "--files")
				if params.Glob == "" {
					args = append(args, "--max-depth", "2")
					depthCut = true
				}
			}
		} else if params.FilesOnly {
			args = append(args, "--files-only")
		} else {
			// The whole point of replacing grep: return enough to answer the
			// question so the agent does not need a follow-up view call.
			args = append(args, "-C", "2")
		}
	}
	args = append(args, "--")
	if params.Query != "" {
		args = append(args, params.Query)
	}
	args = append(args, searchPath)

	runCtx, cancel := context.WithTimeout(ctx, findTimeout)
	defer cancel()

	started := time.Now()
	cmd := osutil.HideWindow(exec.CommandContext(runCtx, bin, args...))
	cmd.Dir = config.WorkingDirectory()
	var stdout, stderrBuf strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderrBuf
	runErr := cmd.Run()
	elapsed := time.Since(started)
	stderr := strings.TrimSpace(stderrBuf.String())

	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		// GORILLA FIX (2026-08-19), from a real run: this used to say only
		// "narrow it with path or glob", which is true and useless — the
		// caller has just told us the ONE thing that would let us help, which
		// is where it was looking and for what.
		//
		// Observed: asked for "my screenshots folder", the agent searched the
		// whole home directory, timed out here, and fell back to guessing a
		// path through bash. Two minutes and three tool calls for a directory
		// the operating system can name instantly. An error that says what to
		// do next is worth more than one that says what went wrong.
		hint := "Narrow it: give a more specific path, or a glob that matches fewer files."
		if home, err := os.UserHomeDir(); err == nil && withinHome(params.Path, home) {
			hint = "You searched a whole home directory, which is usually thousands of files across " +
				"unrelated projects. The standard folders are listed in the environment block at the " +
				"top of this conversation — use one of those paths, or ask the user which folder they mean."
		}
		return NewTextErrorResponse(fmt.Sprintf(
			"search timed out after %s. %s", findTimeout, hint)), nil
	}
	// Exit-code contract (grep convention, enforced in pfind.py's own __main__
	// handler): 0 = matches, 1 = no matches, anything else = the search FAILED.
	// The two must never be conflated — an agent told "no matches" when the
	// search never ran concludes the code does not exist. A Traceback on
	// exit 1 means an older engine crashed through Python's default handler
	// (which also exits 1), so that shape is treated as a failure too.
	var exitErr *exec.ExitError
	if runErr != nil && errors.As(runErr, &exitErr) && exitErr.ExitCode() == 1 &&
		!strings.Contains(stderr, "Traceback") {
		empty := "No matches found."
		if note := depthNoteFor(depthCut, searchPath); note != "" {
			empty = "No files within depth 2.\n" + note
		}
		return WithResponseMetadata(
			NewTextResponse(empty),
			FindResponseMetadata{Engine: pfindEngine(bin, prefix), DurationS: elapsed.Round(time.Millisecond).String()},
		), nil
	}
	if runErr != nil {
		if stderr == "" {
			stderr = runErr.Error()
		}
		return NewTextErrorResponse(fmt.Sprintf("search FAILED (it did not run to completion — this is not \"no matches\"): %s", stderr)), nil
	}

	if fi, statErr := os.Stat(searchPath); statErr == nil && !fi.IsDir() {
		recordFileRead(searchPath)
	}
	body := stdout.String()
	if params.View == "tree" && strings.Contains(body, "sit directly in ") && strings.Contains(body, "not listed here") {
		body = appendDirectRootFiles(body, searchPath, limit, wantsHidden(params))
	}
	// pfind's --count summary goes to stderr as "--- N file(s) matched, showing M ---".
	// When more files matched than the cap allowed, say so in the result body;
	// a silently capped list reads as the complete answer.
	if m := countSummary.FindStringSubmatch(stderr); m != nil && m[2] != "" {
		body += fmt.Sprintf("\n[%s files matched; only %s shown — narrow with type, path or glob]", m[1], m[2])
	}
	if note := depthNoteFor(depthCut, searchPath); note != "" {
		body = strings.TrimRight(body, "\n") + "\n" + note
	}
	rawBytes := len(body)
	truncated := false
	if rawBytes > findMaxBytes {
		// Truncation always SAYS so: a model handed a silent fragment reasons
		// about the fragment as though it were the whole answer.
		body = cutAtRune(body, findMaxBytes) + fmt.Sprintf(
			"\n\n[TRUNCATED: %d bytes matched, %d kept. This result is INCOMPLETE — "+
				"narrow the search with path or glob rather than concluding from it.]",
			rawBytes, findMaxBytes)
		truncated = true
	}
	if strings.TrimSpace(body) == "" {
		body = "No matches found."
	}

	return WithResponseMetadata(
		NewTextResponse(body),
		FindResponseMetadata{
			Engine:    pfindEngine(bin, prefix),
			Truncated: truncated,
			Bytes:     rawBytes,
			DurationS: elapsed.Round(time.Millisecond).String(),
		},
	), nil
}

func appendDirectRootFiles(body, root string, limit int, showHidden bool) string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return body
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return body
	}
	sort.Strings(names)
	shown := names
	more := 0
	if limit > 0 && len(shown) > limit {
		more = len(shown) - limit
		shown = shown[:limit]
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(body, "\n"))
	b.WriteString("\nDirect files in ")
	b.WriteString(root)
	b.WriteString(":\n")
	for _, n := range shown {
		b.WriteString("  ")
		b.WriteString(n)
		b.WriteString("\n")
	}
	if more > 0 {
		fmt.Fprintf(&b, "  ... and %d more direct file(s)\n", more)
	}
	return b.String()
}

// withinHome reports a search rooted at the home directory itself — the case
// that reliably times out, because it walks every project on the machine.
func withinHome(path, home string) bool {
	if path == "" {
		return false
	}
	p := path
	if !filepath.IsAbs(p) {
		p = filepath.Join(config.WorkingDirectory(), p)
	}
	// Respelled first: a home folder given in its 8.3 short form is still home.
	return pathutil.Equal(pathutil.Long(p), pathutil.Long(home))
}

// doomedContentSearch catches the one shape that cannot succeed: reading the
// contents of every file under a whole home directory (or higher).
//
// Deliberately narrow. It refuses a search NOBODY wants — nothing useful comes
// from grepping an entire home directory through an agent — and says what to
// use instead. It does not try to guess whether other searches are "too big";
// a guess that blocks a legitimate search is worse than a timeout.
func doomedContentSearch(params FindParams, searchPath string) string {
	if params.Query == "" {
		return "" // a name/glob search is cheap even over a large tree
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	clean := filepath.Clean(searchPath)
	// GORILLA FIX (2026-10-05): the list knew only Unix. On Windows a whole
	// drive (C:\) and the folder holding every user (C:\Users) were searched.
	tooBig := clean == filepath.Clean(home) || clean == "/" ||
		clean == "/home" || clean == "/usr" || clean == "/var" ||
		clean == filepath.Dir(filepath.Clean(home)) ||
		(filepath.VolumeName(clean) != "" && strings.TrimRight(clean, `\/`) == filepath.VolumeName(clean))
	if !tooBig {
		return ""
	}
	return fmt.Sprintf(
		"Refusing this search: `query` looks INSIDE every file, and %s contains every project, "+
			"cache and archive on the machine. It would read millions of lines and time out "+
			"without finding anything.\n\n"+
			"If you are looking for a FILE OR FOLDER BY NAME, drop `query` and use `glob` "+
			"instead — that matches names and is fast even here.\n"+
			"If you really do want to search file CONTENTS, give a `path` inside one project.\n\n"+
			"The standard folders on this machine are listed in the environment block at the top "+
			"of this conversation.", clean)
}

// wantsHidden reports that the caller explicitly asked for something normally
// skipped: a dot-path, or a path/glob naming a directory git ignores.
//
// Intent-driven rather than a blanket flag. Always passing --hidden would put
// .git objects, caches and editor droppings into every ordinary search, which
// is the reason the default exists. This only fires when the request itself
// names the hidden thing.
func wantsHidden(params FindParams) bool {
	for _, v := range []string{params.Glob, params.Path} {
		v = strings.TrimPrefix(v, "!")
		if v == "" {
			continue
		}
		// A leading dot component, or one anywhere in the path: ".github",
		// "src/.config", "**/.github/**".
		if strings.HasPrefix(v, ".") && !strings.HasPrefix(v, "./") && !strings.HasPrefix(v, "..") {
			return true
		}
		if strings.Contains(v, "/.") && !strings.Contains(v, "/./") && !strings.Contains(v, "/../") {
			return true
		}
	}
	return false
}

// knownTypes is the language list, READ FROM THE ENGINE rather than typed out.
//
// GORILLA FIX (2026-08-19): the first version of this was a hand-written list,
// and TestTheTypeListMatchesTheEngine immediately caught six languages in it
// that pfind has never heard of — protobuf, r, rb, rs, svelte, vue. I invented
// them from memory while writing the guard against exactly this: a type we
// accept but the engine does not know returns nothing, which reads as "there
// is none of that language here".
//
// So it is derived, not declared. A hand-maintained mirror of somebody else's
// list rots, and rots silently, in the direction of a false answer. The
// fallback is used only if the engine cannot be asked at all, and is
// deliberately the small set nobody could get wrong.
var (
	typesOnce sync.Once
	typesSet  map[string]bool
)

var fallbackTypes = []string{"c", "cpp", "go", "js", "json", "md", "py", "python",
	"rust", "sh", "ts", "yaml"}

func knownTypes() map[string]bool {
	typesOnce.Do(func() {
		typesSet = map[string]bool{}
		bin, prefix, err := findPfindPath()
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			out, err := osutil.HideWindow(exec.CommandContext(ctx, bin, append(append([]string{}, prefix...), "--type-list")...)).Output()
			if err == nil {
				for _, line := range strings.Split(string(out), "\n") {
					f := strings.Fields(line)
					// Rows are "name   .ext, .ext". Every type name is
					// lowercase, which is what separates them from the
					// header "Language types supported:" — whose first
					// field carries no colon, so a colon check misses it.
					// The drift test caught "language" getting in this way.
					if len(f) >= 2 && f[0] == strings.ToLower(f[0]) &&
						!strings.HasSuffix(f[0], ":") {
						typesSet[f[0]] = true
					}
				}
			}
		}
		if len(typesSet) == 0 {
			for _, t := range fallbackTypes {
				typesSet[t] = true
			}
		}
	})
	return typesSet
}

// sortedTypes is the list as shown to the model.
func sortedTypes() []string {
	m := knownTypes()
	out := make([]string, 0, len(m))
	for t := range m {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// checkType returns an error message for an unknown type, or "".
func checkType(t string) string {
	if t == "" {
		return ""
	}
	lower := strings.ToLower(strings.TrimSpace(t))
	if knownTypes()[lower] {
		return ""
	}
	// Offer the nearest few by prefix, which covers the realistic mistakes
	// ("pyton", "golang", "typescrip").
	var near []string
	for _, v := range sortedTypes() {
		if len(lower) >= 2 && (strings.HasPrefix(v, lower[:2]) || strings.HasPrefix(lower, v)) {
			near = append(near, v)
		}
	}
	msg := fmt.Sprintf("Unknown type %q, so this search was NOT run. "+
		"An unrecognised type would otherwise return nothing, which looks exactly like "+
		"\"there is none of that language here\" — and it is not the same thing.", t)
	if len(near) > 0 {
		msg += fmt.Sprintf(" Did you mean: %s?", strings.Join(near, ", "))
	}
	msg += "\n\nValid types: " + strings.Join(sortedTypes(), ", ")
	return msg
}

// insideGitRepo walks up looking for a .git entry, the way git itself does.
// A worktree or submodule has .git as a FILE rather than a directory, so the
// check is for existence, not for a directory.
func insideGitRepo(path string) bool {
	dir := path
	if st, err := os.Stat(dir); err == nil && !st.IsDir() {
		dir = filepath.Dir(dir)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}
