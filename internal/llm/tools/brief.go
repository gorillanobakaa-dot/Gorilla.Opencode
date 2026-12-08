package tools

// GORILLA OVERRIDE (2026-12-06): short descriptions for a model on this machine.
//
// A local model reads every tool description before its first word, at 20 to 70
// tokens per second on the owner's ThinkPad. The shell and find descriptions were
// half of the tool text it was sent: 11,744 of 23,489 characters. These say what a
// model must know to make a correct call. The parameters are unchanged, and
// nothing is allowed or refused by a description: the gate does that.

import (
	"strings"

	"github.com/opencode-ai/opencode/internal/hostprobe"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
)

const findBrief = `Search text in files, find files by name, list a folder. Use this tool, never grep, rg, ls, dir or Get-ChildItem.
- Text in files: query="init", path="src", type="go" (query is literal; regex=true for a pattern)
- Files by name: glob="*.rs"
- List a folder: path="src"; as a tree: view="tree"
Matches come with 2 lines of context. Build output, hidden and .gitignore files are skipped unless path names them. TRUNCATED or "more matches" means incomplete: narrow with path, type or glob. "No matches found" means the search ran; FAILED means it did not.`

const editBrief = `Edit a file by replacing ONE exact occurrence of old_string with new_string.
- Read the file with view first. Always use an absolute file_path.
- old_string must match the file EXACTLY (whitespace and indentation) and be unique (include 3-5 lines of context); fails if 0 or >1 matches.
- New file: leave old_string empty. Delete text: leave new_string empty.
- For multiple edits in one file, send multiple edit calls; for full rewrites, use write.`

const viewBrief = `Read a file with line numbers (default 2000 lines, 5MB max; lines >2000 chars truncated). Use offset and limit for sections.
- Also reads text from .png/.jpg/.webp screenshots and scanned PDFs (first 10 pages) via local OCR: try before saying you cannot read an image, and report it as a transcription.`

const writeBrief = `Create or completely overwrite a file (cannot append); creates parent directories automatically.
- Read existing files with view before writing to avoid conflicts (checked for external edits).`

const patchBrief = `Apply an atomic multi-file patch. Read files with view first; use absolute paths; whitespace and context must match uniquely and exactly.
Format:
*** Begin Patch
*** Update File: /abs/path
@@ unique context line
 keep
-remove
+add
*** Add File: /abs/new/path
+line
*** Delete File: /abs/del/path
*** End Patch`

const filesBrief = `Copy, mirror, move, rename, delete, archive (zip/7z/tar.xz, written outside folder), attributes, and list (incl. hidden).
- info and list details=true cover owner, created, ACL, streams and Mark of the Web.
- Windows uses robocopy (up to 128 threads). Changes preview and ask; delete uses Recycle Bin unless permanent=true; mirror/purge/move delete permanently.`

const toolSearchBrief = `Load deferred tools by capability (query="search the web") or exact name (query="select:<name>"), up to max_results (default 5, max 25).
- Use query="help:<name>" to read any tool's full documentation.`

func bashBrief() string {
	var b strings.Builder
	if shell.IsWindowsPowerShell() {
		b.WriteString("Run one " + hostprobe.ShellEdition(shell.ShellPath()) + " command on Windows. Write PowerShell, not bash:\n")
		if hostprobe.IsPowerShell7() {
			b.WriteString(pwsh7Chaining + "\n")
		} else {
			b.WriteString(ps51Chaining + "\n")
		}
		b.WriteString(`- Variables: $env:NAME = 'value'. No export, no /tmp, no /dev/null: use $env:TEMP and 2>$null.
- if (Test-Path x) {...}; foreach ($x in ...) {...}. New folder: New-Item -ItemType Directory -Force x
- No sed, awk, make, jq, head, tail, touch or which. Is a program there: Get-Command name
- A command that asks for input hangs: pass console=true and the answers in input.
`)
	} else {
		b.WriteString("Run one " + hostprobe.ShellEdition(shell.ShellPath()) + " command.\n")
	}
	b.WriteString(`- Read files with view, search and list with find, change files with edit or write; not with the shell.
- For the project in workdir: "project info", "project git", "project deps", "project build", "project test". The right command is chosen for you.
- Set workdir instead of cd. One line. State stays between commands.
- Stopped after 60 s: for a build or a test pass timeout in milliseconds, up to 600000.
- Not allowed here: ` + strings.Join(bannedCommands, ", ") + `. For the web use the web_search and web_fetch tools.
- ` + trashGuidance() + `
- Commit or push only when asked. Never change git config, never use git -i.`)
	return b.String()
}

// briefTool is a tool with a shorter description. Only its Info goes on the wire.
type briefTool struct {
	BaseTool
	text string
}

func (t briefTool) Info() ToolInfo {
	i := t.BaseTool.Info()
	i.Description = t.text
	return i
}

// WithBriefDescriptions returns the tools with short descriptions for all
// always-sent tools, in the same order. Parameter names, types, required
// fields and limits are unchanged. The given slice is not changed.
func WithBriefDescriptions(all []BaseTool) []BaseTool {
	out := make([]BaseTool, len(all))
	for i, t := range all {
		switch t.Info().Name {
		case BashToolName:
			t = briefTool{t, bashBrief()}
		case FindToolName:
			t = briefTool{t, findBrief}
		case EditToolName:
			t = briefTool{t, editBrief}
		case ViewToolName:
			t = briefTool{t, viewBrief}
		case WriteToolName:
			t = briefTool{t, writeBrief}
		case PatchToolName:
			t = briefTool{t, patchBrief}
		case FilesToolName:
			t = briefTool{t, filesBrief}
		case ToolSearchToolName:
			t = briefTool{t, toolSearchBrief}
		}
		out[i] = t
	}
	return out
}
