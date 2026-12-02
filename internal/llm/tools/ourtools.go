package tools

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GORILLA OVERRIDE (owner 2026-11-29): models use our tools, not the shell's.
//
// Two measured habits cost turns and tokens: (1) reading a file with
// cat/Get-Content returns it with no line numbers and no size cap, where view
// returns numbered lines within a limit; searching with grep/Select-String
// returns unbounded matches, where find (pfind) returns capped matches with
// context. (2) a PDF or Office file was refused by view as binary, and the
// model then tried strings/xxd. gorilla-audit (`ga md`) already converts
// those to Markdown offline, so view now uses it when it is installed.

// shellReadPrograms are the first words of a shell command that only reads or
// searches files. A command made of ONE such stage, with no pipe, chain or
// redirection, is refused with the tool to use instead. A pipeline
// (`git log | head`) is left alone: that is shaping another program's output.
var shellReadPrograms = map[string]string{
	"cat": "view", "type": "view", "gc": "view", "get-content": "view",
	"head": "view", "tail": "view", "more": "view", "less": "view",
	"grep": "find", "egrep": "find", "fgrep": "find", "rg": "find",
	"select-string": "find", "sls": "find", "findstr": "find",
}

// bashReadRedirect returns a refusal naming view or find, or "" to run cmd.
func bashReadRedirect(cmd string) string {
	c := strings.TrimSpace(cmd)
	if c == "" || strings.ContainsAny(c, "|;&><`$(") {
		return ""
	}
	words := strings.Fields(c)
	tool, ok := shellReadPrograms[strings.ToLower(words[0])]
	if !ok {
		return ""
	}
	if tool == "view" {
		return "Use the view tool to read files, not `" + words[0] + "`: view numbers the lines, " +
			"caps the size, reads offset/limit ranges, and converts PDF and Office files to text. " +
			"The command was not run."
	}
	return "Use the find tool to search files, not `" + words[0] + "`: find (pfind) returns the " +
		"matching lines with context, capped per file, in one call. The command was not run."
}

// gaDocumentExts are the binary documents `ga md` turns into Markdown.
var gaDocumentExts = map[string]bool{
	".pdf": true, ".docx": true, ".xlsx": true, ".pptx": true, ".odt": true,
	".ods": true, ".odp": true, ".epub": true, ".ipynb": true,
}

// gaBinary finds gorilla-audit on PATH (the short name ga first).
var gaBinary = func() string {
	for _, n := range []string{"ga", "gorilla-audit"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// gaConvert returns the Markdown of a PDF/Office file, or ok=false when the
// file is not such a document, ga is not installed, or the conversion failed.
func gaConvert(ctx context.Context, path string) (string, bool) {
	if !gaDocumentExts[strings.ToLower(filepath.Ext(path))] {
		return "", false
	}
	bin := gaBinary()
	if bin == "" {
		return "", false
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "md", path)
	hideConsole(cmd)
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return "", false
	}
	return string(out), true
}
