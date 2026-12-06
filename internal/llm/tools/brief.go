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

// WithBriefDescriptions returns the tools with the short shell and find
// descriptions, in the same order. The given slice is not changed.
func WithBriefDescriptions(all []BaseTool) []BaseTool {
	out := make([]BaseTool, len(all))
	for i, t := range all {
		switch t.Info().Name {
		case BashToolName:
			t = briefTool{t, bashBrief()}
		case FindToolName:
			t = briefTool{t, findBrief}
		}
		out[i] = t
	}
	return out
}
