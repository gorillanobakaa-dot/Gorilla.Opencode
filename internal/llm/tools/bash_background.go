package tools

// P148: commands that run for hours or days.
//
// `background: true` starts the command detached, in its own process group
// (its own console on Windows), with its output in a log file, and returns at
// once with an id. Nothing here stops a command because of the clock: a time
// limit only lets the WAITER give up. The command ends when it ends, or when
// the model or the person asks (bash_stop).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/tools/bgjob"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
	"github.com/opencode-ai/opencode/internal/logging"
)

// startBackground starts command detached and returns its job. dir may be "".
// The returned job is already registered; its end is reported through
// bgjob.OnEnd.
func startBackground(sessionID, command, dir string) (*bgjob.Job, error) {
	id := bgjob.NextID()
	log := bgjob.LogPath(id)
	exitFile := bgjob.ExitPath(id)
	_ = os.Remove(exitFile)

	ps := shell.IsWindowsPowerShell()
	shellPath := shell.ShellPath()
	var script, scriptPath string
	var args []string
	if ps {
		scriptPath = filepath.Join(bgjob.Dir(), fmt.Sprintf("job-%d.ps1", id))
		script = "$ErrorActionPreference = 'Continue'\r\n& {\r\n" + command + "\r\n}\r\n" +
			"$__ok = $?\r\n$__c = $LASTEXITCODE\r\n" +
			"if ($null -eq $__c) { if ($__ok) { $__c = 0 } else { $__c = 1 } }\r\n" +
			"[IO.File]::WriteAllText('" + strings.ReplaceAll(exitFile, "'", "''") + "', [string]$__c)\r\n"
		// A BOM lets Windows PowerShell 5.1 read non-ASCII text in the script.
		script = "\ufeff" + script
		args = shell.PowerShellArgs("-File", scriptPath)
	} else {
		scriptPath = filepath.Join(bgjob.Dir(), fmt.Sprintf("job-%d.sh", id))
		script = "{\n" + command + "\n}\n__c=$?\necho $__c > " + shellQuoteSh(exitFile) + "\n"
		args = []string{scriptPath}
	}
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		return nil, fmt.Errorf("cannot write the command's script: %w", err)
	}
	logf, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, fmt.Errorf("cannot open the log file: %w", err)
	}
	cmd := exec.Command(shellPath, args...)
	cmd.Dir = dir
	cmd.Env = shell.AgentEnv()
	cmd.Stdin = nil
	cmd.Stdout = logf
	cmd.Stderr = logf
	detach(cmd)
	if err := cmd.Start(); err != nil {
		logf.Close()
		return nil, fmt.Errorf("cannot start the command: %w", err)
	}
	job := &bgjob.Job{ID: id, SessionID: sessionID, Command: command, Log: log, ExitFile: exitFile, PID: cmd.Process.Pid}
	bgjob.Register(job, func() { _ = bgjob.KillTree(cmd.Process.Pid) })
	go func() {
		defer logging.RecoverPanic("bash.background", nil)
		werr := cmd.Wait()
		logf.Close()
		// The wrapper wrote the code; fall back to the process state.
		time.Sleep(50 * time.Millisecond)
		if code, ok := bgjob.ReadExit(exitFile); ok {
			bgjob.Finish(id, code, false, "")
			return
		}
		code := 1
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		} else if werr == nil {
			code = 0
		}
		bgjob.Finish(id, code, false, "")
	}()
	return job, nil
}

func shellQuoteSh(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// backgroundStarted is the plain-words result of `background: true`.
func backgroundStarted(j *bgjob.Job) string {
	return fmt.Sprintf("Started in the background as id %d. It runs with no time limit and is NOT stopped by the clock.\n"+
		"You will be told in the conversation when it ends (exit code and the last lines of its output).\n"+
		"Meanwhile: bash_output with id %d shows its output so far; bash_stop with id %d ends it, only if the user asks (load them with tool_search select:bash_output,bash_stop).\n"+
		"Log file: %s", j.ID, j.ID, j.ID, j.Log)
}

// detachedMessage is what a foreground command that reached its time limit
// returns: it was NOT stopped, it moved to the background.
func detachedMessage(id int, limit time.Duration, log string) string {
	return fmt.Sprintf("The command reached the %s wait limit and is STILL RUNNING in the background as id %d. It was NOT stopped.\n"+
		"You will be told in the conversation when it ends. Meanwhile: bash_output with id %d shows its output so far; "+
		"bash_stop with id %d ends it, only if the user asks (load them with tool_search select:bash_output,bash_stop). Do not run it again.\n"+
		"Its shell session was handed over with it: the next command starts a fresh shell in the same folder "+
		"(variables and an activated venv are gone). Log: %s", limit.Round(time.Second), id, id, id, log)
}

func init() {
	// A foreground command that reaches its limit moves here instead of being killed.
	shell.OnDetach = func(d shell.Detached) (int, string) {
		id := bgjob.NextID()
		log := bgjob.LogPath(id)
		sid, _ := GetContextValues(d.Ctx)
		job := &bgjob.Job{ID: id, SessionID: sid, Command: d.Command, Log: d.StdoutFile,
			ExtraLogs: []string{d.StderrFile}, Started: d.Started}
		bgjob.Register(job, d.Kill)
		go func() {
			defer logging.RecoverPanic("bash.detached", nil)
			d.Wait()
			// Merge the two temp files into the job's own log, then free them.
			out := shell.ReadFile(d.StdoutFile)
			er := shell.ReadFile(d.StderrFile)
			_ = os.WriteFile(log, []byte(out+er), 0o644)
			bgjob.SetLog(id, log)
			code, _ := d.ExitCode()
			bgjob.Finish(id, code, false, "")
			d.Cleanup()
		}()
		return id, log
	}
}

// ---- bash_output and bash_stop ----

// BashOutputToolName reads a background command.
const BashOutputToolName = "bash_output"

// BashStopToolName stops one, only on request.
const BashStopToolName = "bash_stop"

type bashOutputTool struct{}
type bashStopTool struct{}

// NewBashOutputTool is the read side of background commands.
func NewBashOutputTool() BaseTool { return &bashOutputTool{} }

// NewBashStopTool is the stop side of background commands.
func NewBashStopTool() BaseTool { return &bashStopTool{} }

func (t *bashOutputTool) Info() ToolInfo {
	return ToolInfo{
		Name: BashOutputToolName,
		Description: "Shows a command started with bash background:true: running or ended, exit code, and its output. " +
			"Leave id out to list every background command. Output is the last lines; full=true gives all of it.",
		Parameters: map[string]any{
			"id":    map[string]any{"type": "number", "description": "The id bash returned; leave out to list all"},
			"lines": map[string]any{"type": "number", "description": "How many last lines (default 40)"},
			"full":  map[string]any{"type": "boolean", "description": "All the output (capped at 30000 characters)"},
		},
	}
}

type bashOutputParams struct {
	ID    FlexInt `json:"id"`
	Lines FlexInt `json:"lines"`
	Full  bool    `json:"full"`
}

func (t *bashOutputTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var p bashOutputParams
	if err := json.Unmarshal([]byte(call.Input), &p); err != nil {
		return NewTextErrorResponse("invalid parameters"), nil
	}
	if p.ID.Int() == 0 {
		all := bgjob.List()
		if len(all) == 0 {
			return NewTextResponse("No background commands."), nil
		}
		var sb strings.Builder
		for _, j := range all {
			fmt.Fprintf(&sb, "%d  %s\n", j.ID, j.Short())
		}
		return NewTextResponse(strings.TrimRight(sb.String(), "\n")), nil
	}
	j, ok := bgjob.Get(p.ID.Int())
	if !ok {
		return NewTextErrorResponse(fmt.Sprintf("no background command with id %d (bash_output without id lists them)", p.ID.Int())), nil
	}
	n := p.Lines.Int()
	if n <= 0 {
		n = 40
	}
	out := bgjob.Tail(j.ID, n)
	if p.Full {
		out = truncateOutput(bgjob.Output(j.ID))
	}
	var head string
	switch {
	case j.Running:
		head = fmt.Sprintf("Command %d is STILL RUNNING (%s so far). Output so far:", j.ID, j.Elapsed().Round(time.Second))
	case j.Lost:
		head = fmt.Sprintf("Command %d ended but its exit code is unknown: %s", j.ID, j.Note)
	case j.ExitCode == 0:
		head = fmt.Sprintf("Command %d finished with exit code 0 (success) after %s. Output:", j.ID, j.Elapsed().Round(time.Second))
	default:
		head = fmt.Sprintf("Command %d FAILED with exit code %d after %s. Output:", j.ID, j.ExitCode, j.Elapsed().Round(time.Second))
	}
	if out == "" {
		out = "(no output yet)"
	}
	return NewTextResponse(head + "\n" + out), nil
}

func (t *bashStopTool) Info() ToolInfo {
	return ToolInfo{
		Name:        BashStopToolName,
		Description: "Ends a background command and everything it started. Use it only when the user asks or the command is clearly wrong; never because it has run for a long time.",
		Parameters: map[string]any{
			"id": map[string]any{"type": "number", "description": "The id bash returned"},
		},
		Required: []string{"id"},
	}
}

func (t *bashStopTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var p bashOutputParams
	if err := json.Unmarshal([]byte(call.Input), &p); err != nil || p.ID.Int() == 0 {
		return NewTextErrorResponse("missing id"), nil
	}
	if err := bgjob.Stop(p.ID.Int()); err != nil {
		return NewTextErrorResponse(err.Error()), nil
	}
	return NewTextResponse(fmt.Sprintf("Stop requested for background command %d; you will be told when it has ended.", p.ID.Int())), nil
}
