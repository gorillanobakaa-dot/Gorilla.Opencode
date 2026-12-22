package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/opencode-ai/opencode/internal/checkpoint"
	"github.com/opencode-ai/opencode/internal/streamjson"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/db"
	"github.com/opencode-ai/opencode/internal/format"
	"github.com/opencode-ai/opencode/internal/history"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools/bgjob"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/lsp"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/session"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

type App struct {
	Sessions    session.Service
	Messages    message.Service
	History     history.Service
	Permissions permission.Service

	CoderAgent agent.Service

	LSPClients map[string]*lsp.Client

	clientsMutex sync.RWMutex

	watcherCancelFuncs []context.CancelFunc
	cancelFuncsMutex   sync.Mutex
	watcherWG          sync.WaitGroup
}

func New(ctx context.Context, conn *sql.DB) (*App, error) {
	q := db.New(conn)
	if cs, err := checkpoint.New(conn); err != nil {
		logging.Warn("rewind is off: checkpoint table not ready", "error", err)
	} else {
		checkpoint.SetDefault(cs)
	}
	scrubStoredSecretsAtStart(ctx, conn)
	sessions := session.NewService(q)
	messages := message.NewService(q)
	files := history.NewService(q, conn)

	app := &App{
		Sessions:    sessions,
		Messages:    messages,
		History:     files,
		Permissions: permission.NewPermissionService(),
		LSPClients:  make(map[string]*lsp.Client),
	}

	// Initialize theme based on configuration
	app.initTheme()

	// GORILLA OVERRIDE: measure the real per-turn token cost of every
	// tool and the base prompt so the /context loadout reports truth.
	// GORILLA OVERRIDE: register a /context row per prompt section BEFORE
	// calibration, so the measured token cost lands on rows that already exist.
	prompt.RegisterSectionComponents()

	agent.CalibrateLoadout(app.Permissions, app.Sessions, app.Messages, app.History, app.LSPClients)

	// Initialize LSP clients in the background
	go app.initLSPClients(ctx)

	var err error
	app.CoderAgent, err = agent.NewAgent(
		config.AgentCoder,
		app.Sessions,
		app.Messages,
		agent.CoderAgentTools(
			app.Permissions,
			app.Sessions,
			app.Messages,
			app.History,
			app.LSPClients,
		),
	)
	if err != nil {
		logging.Error("Failed to create coder agent", err)
		return nil, err
	}

	// P148: background commands. State and logs live in the data folder, so a
	// command that was running when the app closed is found again; its end
	// reaches the conversation as a notice.
	bgjob.SetDir(filepath.Join(config.DataBase(), "background"))
	bgjob.OnEnd = func(e bgjob.Event) {
		agent.DeliverNotice(context.Background(), app.CoderAgent, e.Job.SessionID, bgjob.NoticePrefix+e.Notice())
	}
	bgjob.Recover()

	return app, nil
}

// initTheme sets the application theme based on the configuration
func (app *App) initTheme() {
	cfg := config.Get()
	if cfg == nil || cfg.TUI.Theme == "" {
		return // Use default theme
	}

	// Try to set the theme from config
	err := theme.SetTheme(cfg.TUI.Theme)
	if err != nil {
		logging.Warn("Failed to set theme from config, using default theme", "theme", cfg.TUI.Theme, "error", err)
	} else {
		logging.Debug("Set theme from config", "theme", cfg.TUI.Theme)
	}
}

// RunNonInteractive handles the execution flow when a prompt is provided via CLI flag.
func (a *App) RunNonInteractive(ctx context.Context, prompt string, outputFormat string, quiet bool) error {
	logging.Info("Running in non-interactive mode")

	// GORILLA OVERRIDE (2026-08-18): a wall-clock deadline, because there is
	// nobody here to press ESC.
	//
	// provider/httpclient.go deliberately sets no client Timeout and no
	// ResponseHeaderTimeout, so a big model over a satellite link is never
	// killed mid-answer. That is right — and it assumes a human is watching,
	// able to cancel. Measured on a link that went silent (socket held open,
	// nothing forwarded, which is what a real dropout looks like): the
	// interactive path can be escaped, and this one hung for as long as it was
	// left, with no error and no output. A cron job or a script would hang
	// forever.
	//
	// So the deadline exists only on this path, generous enough that a slow
	// model on a slow link finishes comfortably, and it says what happened.
	if d := config.NonInteractiveDeadline(); d > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d)
		defer cancel()
	}

	// P149: stream-json writes one line per event; no spinner, no final dump.
	streaming := false
	if f, _ := format.Parse(outputFormat); f == format.StreamJSON {
		streaming = true
		quiet = true
		streamjson.SetActive(streamjson.New(os.Stdout))
		defer streamjson.SetActive(nil)
	}

	// Start spinner if not in quiet mode
	var spinner *format.Spinner
	if !quiet {
		spinner = format.NewSpinner("Thinking...")
		spinner.Start()
		defer spinner.Stop()
	}

	const maxPromptLengthForTitle = 100
	titlePrefix := "Non-interactive: "
	var titleSuffix string

	if len(prompt) > maxPromptLengthForTitle {
		titleSuffix = prompt[:maxPromptLengthForTitle] + "..."
	} else {
		titleSuffix = prompt
	}
	title := titlePrefix + titleSuffix

	sess, err := a.Sessions.Create(ctx, title)
	if err != nil {
		return fmt.Errorf("failed to create session for non-interactive mode: %w", err)
	}
	logging.Info("Created session for non-interactive run", "session_id", sess.ID)

	// Automatically approve all permission requests for this non-interactive session
	a.Permissions.AutoApproveSession(sess.ID)
	// GORILLA FIX (2026-08-19): and say that nobody is watching, so the
	// auto-approve carve-outs log instead of publishing a question no
	// subscriber exists to answer. Without this a headless fetch would block
	// for the full ten-minute PermissionWait and then be denied.
	a.Permissions.SetUnattended(true)

	stopText := func() {}
	if streaming {
		stopText = a.streamAssistantText(ctx, sess.ID)
		defer stopText()
	}

	done, err := a.CoderAgent.Run(ctx, sess.ID, prompt)
	if err != nil {
		if streaming {
			streamjson.Emit("done", map[string]any{"ok": false, "session_id": sess.ID, "error": err.Error()})
		}
		return fmt.Errorf("failed to start agent processing stream: %w", err)
	}

	result := <-done
	if streaming {
		stopText()
		return a.finishStream(sess.ID, result)
	}

	// GORILLA OVERRIDE (2026-08-18): a deadline is a FAILURE, not a cancellation.
	//
	// The branch below returns nil — exit code 0 — for a cancelled run, which is
	// right when a human pressed ESC. But the headless deadline added above
	// surfaces through the same path, and measured against a link that went
	// silent this printed "No content available" and exited 0. A script or a
	// cron job reads that as success with a strange answer, which is worse than
	// the hang it replaced: the hang at least never claimed to have worked.
	//
	// So the deadline is checked FIRST and separately, and it fails loudly.
	if ctx.Err() == context.DeadlineExceeded || errors.Is(result.Error, context.DeadlineExceeded) {
		// GORILLA FIX (2026-10-05): this said "Nothing was written", whatever
		// had been edited before the deadline, and printed no receipt. The
		// receipt is the program's own record; on the one path where the model
		// gives no account at all it is the only account there is.
		a.printReceipt(os.Stderr, sess.ID)
		return fmt.Errorf(
			"gave up after %s: no answer arrived. The connection may have gone silent — "+
				"on a satellite or mobile link that is common, and there is nobody here to "+
				"cancel by hand. Anything done before the limit is listed above. Raise or remove the limit with "+
				"GORILLA_OPENCODE_HEADLESS_TIMEOUT (a duration such as 45m, or 0 to wait "+
				"indefinitely)", config.NonInteractiveDeadline())
	}

	if result.Error != nil {
		if errors.Is(result.Error, context.Canceled) || errors.Is(result.Error, agent.ErrRequestCancelled) {
			logging.Info("Agent processing cancelled", "session_id", sess.ID)
			return nil
		}
		// GORILLA FIX (2026-10-04): a deliberate stop is not a failure of
		// "agent processing". Measured with a real model: the loop detector
		// ended a turn, and the run printed "Error: agent processing failed:"
		// in front of a sentence written for a person. The sentence stands on
		// its own; the exit code still says the task was not finished.
		// The receipt goes out on every ending that did work, not only the
		// successful one: a run that was stopped is the run whose record a
		// person most needs. On stderr here, beside the error it explains.
		a.printReceipt(os.Stderr, sess.ID)
		var stuck *agent.StuckError
		if errors.As(result.Error, &stuck) {
			if stuck.Report != "" {
				fmt.Fprintf(os.Stderr, "--- report at the stop (from the record, not written by the AI) ---\n%s\n\n", stuck.Report)
			}
			return errors.New(stuck.Reason)
		}
		return fmt.Errorf("agent processing failed: %w", result.Error)
	}

	// Stop spinner before printing output
	if !quiet && spinner != nil {
		spinner.Stop()
	}

	// GORILLA FIX (2026-10-04): a refused action must say so, and must not exit 0.
	//
	// Measured with a real model: an unattended `git reset --hard` was refused,
	// as designed. The assistant message then had no text, so this printed
	// "No content available" and returned success. A script reads that as "done,
	// with a strange answer"; a person reads nothing at all. The reason is in
	// the tool result the permission service wrote, so it is read from there.
	if result.Message.FinishReason() == message.FinishReasonPermissionDenied {
		why := "an action needed a person's approval and nobody was here to give it"
		if msgs, err := a.Messages.List(context.Background(), sess.ID); err == nil {
			for i := len(msgs) - 1; i >= 0; i-- {
				for _, tr := range msgs[i].ToolResults() {
					if tr.IsError && strings.HasPrefix(strings.ToLower(tr.Content), "permission denied") {
						why = tr.Content
						i = -1
						break
					}
				}
			}
		}
		a.printReceipt(os.Stderr, sess.ID)
		return fmt.Errorf("stopped without finishing: %s", why)
	}

	// Get the text content from the response
	content := "No content available"
	if result.Message.Content().String() != "" {
		content = result.Message.Content().String()
	}

	// GORILLA OVERRIDE (2026-10-04): the answer, then the receipt. See
	// receipt.go. Set GORILLA_OPENCODE_NO_RECEIPT=1 for the answer alone, for a
	// script that parses this output and cannot be changed.
	receipt, haveReceipt := a.receipt(sess.ID)
	// GORILLA OVERRIDE (2026-10-25): an answer that claims an action nothing
	// ran gets one warning line before the receipt. See claimguard.go. With the
	// receipt switched off it goes to stderr, so stdout stays the answer alone.
	warning := a.ClaimWarningFor(sess.ID)
	if !haveReceipt || os.Getenv("GORILLA_OPENCODE_NO_RECEIPT") == "1" {
		fmt.Println(format.FormatOutput(content, outputFormat))
		printClaimWarning(os.Stderr, warning)
	} else if f, _ := format.Parse(outputFormat); f == format.JSON {
		out, err := json.MarshalIndent(struct {
			Response     string  `json:"response"`
			ClaimWarning string  `json:"claim_warning,omitempty"`
			Receipt      Receipt `json:"receipt"`
		}{content, warning, receipt}, "", "  ")
		if err != nil {
			fmt.Println(format.FormatOutput(content, outputFormat))
			printClaimWarning(os.Stderr, warning)
		} else {
			fmt.Println(string(out))
		}
	} else {
		fmt.Println(content)
		fmt.Println()
		printClaimWarning(os.Stdout, warning)
		fmt.Print(receipt.Text())
	}

	logging.Info("Non-interactive run completed", "session_id", sess.ID)

	return nil
}

// Shutdown performs a clean shutdown of the application
func (app *App) Shutdown() {
	// Cancel all watcher goroutines
	app.cancelFuncsMutex.Lock()
	for _, cancel := range app.watcherCancelFuncs {
		cancel()
	}
	app.cancelFuncsMutex.Unlock()
	app.watcherWG.Wait()

	// Perform additional cleanup for LSP clients
	app.clientsMutex.RLock()
	clients := make(map[string]*lsp.Client, len(app.LSPClients))
	maps.Copy(clients, app.LSPClients)
	app.clientsMutex.RUnlock()

	for name, client := range clients {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := client.Shutdown(shutdownCtx); err != nil {
			logging.Error("Failed to shutdown LSP client", "name", name, "error", err)
		}
		cancel()
	}
}

// GORILLA OVERRIDE: rebuild the coder agent's tool set from the current
// context loadout so /context toggles take effect without a restart.
//
// Returns true when the system-prompt rebuild had to be DEFERRED because a turn
// is in flight. The tool set swaps immediately either way (it is read under a
// lock per tool call), but the provider cannot be replaced mid-request. Callers
// must surface a deferred result — reporting a new token count for a change that
// has not taken effect is exactly the silent-failure this returns to prevent.
func (app *App) ReloadCoderTools() (deferred bool) {
	if app.CoderAgent == nil {
		return false
	}
	agent.CalibrateLoadout(
		app.Permissions,
		app.Sessions,
		app.Messages,
		app.History,
		app.LSPClients,
	)
	app.CoderAgent.ReloadTools(agent.CoderAgentTools(
		app.Permissions,
		app.Sessions,
		app.Messages,
		app.History,
		app.LSPClients,
	))
	// GORILLA OVERRIDE: also re-render the system prompt so env/LSP
	// loadout toggles (the env block can be thousands of tokens) take
	// effect immediately, not on restart.
	return app.CoderAgent.RebuildProvider()
}

// receipt builds the program's own account of one session. The second value is
// false when the record could not be read; the caller then prints the answer
// alone rather than a receipt that says nothing ran.
func (a *App) receipt(sessionID string) (Receipt, bool) {
	msgs, err := a.Messages.List(context.Background(), sessionID)
	if err != nil {
		logging.Warn("could not read the session to build the receipt", "session_id", sessionID, "err", err)
		return Receipt{}, false
	}
	helper := func(toolCallID string) []message.Message {
		sub, err := a.Messages.List(context.Background(), toolCallID)
		if err != nil {
			return nil
		}
		return sub
	}
	return BuildReceiptWithHelpers(msgs, helper), true
}

func (a *App) printReceipt(w io.Writer, sessionID string) {
	if os.Getenv("GORILLA_OPENCODE_NO_RECEIPT") == "1" {
		return
	}
	if r, ok := a.receipt(sessionID); ok {
		fmt.Fprint(w, r.Text())
	}
}
