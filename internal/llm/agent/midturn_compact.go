package agent

// GORILLA OVERRIDE (2026-12-08, Stage B2.1-B2.5):
// Long work continues in the same window:
//   - B2.1: check size after each tool step; when over limit, summarize between
//     two steps and continue the same request, leaving no tool call without its
//     result.
//   - B2.2: carry verbatim the request, plan path, folder, branch, changed
//     files, done, and next across repeated summaries without paraphrasing.
//   - B2.3: threshold is min(85% of usable window, autoCompactMaxTokens).
//   - B2.4: a failed summary loses nothing and is never retried in a loop.
//   - B2.5: emit one visible line ("summarized from X to Y tokens, same
//     session, work continues") for both TUI and --plain.

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/osutil"
	"github.com/opencode-ai/opencode/internal/pubsub"
)

const (
	carryBlockStart = "--- CARRIED VERBATIM (do not alter) ---"
	carryBlockEnd   = "--- END CARRIED VERBATIM ---"
)

var rePlanPath = regexp.MustCompile(`(?i)\b(?:docs|state|plans)/[a-z0-9._/\-]+\.md\b`)

// VerbatimCarry holds the fields preserved word for word across summaries.
type VerbatimCarry struct {
	Request      string
	Plan         string
	Folder       string
	Branch       string
	ChangedFiles []string
	Done         string
	Next         string
}

// parseCarriedBlock extracts a previously-carried verbatim block from text, if present.
func parseCarriedBlock(text string) (VerbatimCarry, bool) {
	s := strings.Index(text, carryBlockStart)
	if s < 0 {
		return VerbatimCarry{}, false
	}
	rest := text[s+len(carryBlockStart):]
	e := strings.Index(rest, carryBlockEnd)
	if e >= 0 {
		rest = rest[:e]
	}
	var vc VerbatimCarry
	inRequest := false
	var reqLines []string
	for _, rawLine := range strings.Split(rest, "\n") {
		line := strings.TrimSpace(rawLine)
		if inRequest {
			// Continuation lines of a multiline Request are always serialized
			// with a two-space indent ("  "). Only an unindented field header
			// ends the Request (Order 16d).
			if !strings.HasPrefix(rawLine, "  ") &&
				(strings.HasPrefix(rawLine, "Plan: ") ||
					strings.HasPrefix(rawLine, "Folder: ") ||
					strings.HasPrefix(rawLine, "Branch: ") ||
					strings.HasPrefix(rawLine, "Changed files: ") ||
					strings.HasPrefix(rawLine, "Done: ") ||
					strings.HasPrefix(rawLine, "Next: ")) {
				vc.Request = strings.TrimSpace(strings.Join(reqLines, "\n"))
				inRequest = false
			} else {
				// Strip the two-space continuation indent added when serializing.
				reqLines = append(reqLines, strings.TrimPrefix(rawLine, "  "))
				continue
			}
		}
		switch {
		case strings.HasPrefix(line, "Request: "):
			first := strings.TrimPrefix(line, "Request: ")
			reqLines = []string{first}
			inRequest = true
		case strings.HasPrefix(line, "Plan: "):
			vc.Plan = strings.TrimPrefix(line, "Plan: ")
		case strings.HasPrefix(line, "Folder: "):
			vc.Folder = strings.TrimPrefix(line, "Folder: ")
		case strings.HasPrefix(line, "Branch: "):
			vc.Branch = strings.TrimPrefix(line, "Branch: ")
		case strings.HasPrefix(line, "Changed files: "):
			raw := strings.TrimPrefix(line, "Changed files: ")
			if raw != "(none)" && raw != "" {
				for _, f := range strings.Split(raw, ", ") {
					f = strings.TrimSpace(f)
					if f != "" {
						vc.ChangedFiles = append(vc.ChangedFiles, f)
					}
				}
			}
		case strings.HasPrefix(line, "Done: "):
			vc.Done = strings.TrimPrefix(line, "Done: ")
		case strings.HasPrefix(line, "Next: "):
			vc.Next = strings.TrimPrefix(line, "Next: ")
		}
	}
	if inRequest {
		vc.Request = strings.TrimSpace(strings.Join(reqLines, "\n"))
	}
	return vc, true
}

// BuildVerbatimCarryBlock produces the deterministic verbatim block appended to
// every summary. If msgs already contains a prior summary with a carried block,
// its fields are preserved word for word and newly-changed files are merged in.
func BuildVerbatimCarryBlock(msgs []message.Message, workDir, branch string) string {
	var carry VerbatimCarry
	seenFiles := map[string]bool{}
	addFile := func(f string) {
		f = strings.TrimSpace(f)
		if f == "" || seenFiles[f] {
			return
		}
		seenFiles[f] = true
		carry.ChangedFiles = append(carry.ChangedFiles, f)
	}

	// Inherit any previously carried verbatim fields from BOTH Assistant and
	// User messages (summaries reloaded via sliceFromSummary or returned by
	// maybeCompactMidTurn have role User). Earlier Done items are kept and new
	// ones appended below (capped in length, Order 16e).
	var doneItems []string
	seenDone := map[string]bool{}
	addDone := func(item string) {
		item = strings.TrimSpace(item)
		if item == "" || item == "(none yet)" || seenDone[item] {
			return
		}
		seenDone[item] = true
		doneItems = append(doneItems, item)
	}
	for _, m := range msgs {
		if m.Role == message.Assistant || m.Role == message.User {
			if prev, ok := parseCarriedBlock(m.Content().String()); ok {
				if prev.Request != "" {
					carry.Request = prev.Request
				}
				if prev.Plan != "" && prev.Plan != "(none)" {
					carry.Plan = prev.Plan
				}
				if prev.Folder != "" {
					carry.Folder = prev.Folder
				}
				if prev.Branch != "" {
					carry.Branch = prev.Branch
				}
				for _, f := range prev.ChangedFiles {
					addFile(f)
				}
				if prev.Done != "" && prev.Done != "(none yet)" {
					for _, d := range strings.Split(prev.Done, "; ") {
						addDone(d)
					}
				}
			}
		}
	}

	// Index tool results by ToolCallID so Done can report actual outcomes.
	resultsByID := map[string]message.ToolResult{}
	for _, m := range msgs {
		for _, tr := range m.ToolResults() {
			resultsByID[tr.ToolCallID] = tr
		}
	}

	var lastUser string
	for _, m := range msgs {
		if m.Role == message.User {
			txt := strings.TrimSpace(m.Content().String())
			// Never treat a carried summary message as the user's request.
			if txt != "" && !strings.Contains(txt, carryBlockStart) {
				carry.Request = txt
				lastUser = txt
				if carry.Plan == "" {
					if pm := rePlanPath.FindString(txt); pm != "" {
						carry.Plan = pm
					}
				}
			}
		}
		if m.Role == message.Assistant {
			for _, tc := range m.ToolCalls() {
				var args map[string]any
				_ = json.Unmarshal([]byte(tc.Input), &args)
				if tc.Name == tools.EditToolName || tc.Name == tools.WriteToolName || tc.Name == tools.PatchToolName {
					for _, key := range []string{"file_path", "path"} {
						if v, ok := args[key].(string); ok && v != "" {
							addFile(v)
							addDone(fmt.Sprintf("changed %s", v))
							break
						}
					}
				} else if tc.Name == tools.BashToolName {
					cmdStr, _ := args["command"].(string)
					cmdStr = strings.Join(strings.Fields(cmdStr), " ")
					if len(cmdStr) > 60 {
						cmdStr = cmdStr[:57] + "..."
					}
					status := "ok"
					if tr, ok := resultsByID[tc.ID]; ok && tr.IsError {
						status = "failed"
					}
					if cmdStr != "" {
						addDone(fmt.Sprintf("ran `%s` (%s)", cmdStr, status))
					} else {
						addDone(fmt.Sprintf("ran bash (%s)", status))
					}
				}
			}
		}
	}

	if carry.Folder == "" {
		carry.Folder = strings.TrimSpace(workDir)
	}
	if carry.Branch == "" {
		carry.Branch = strings.TrimSpace(branch)
	}
	if carry.Plan == "" {
		carry.Plan = "(none)"
	}
	if len(doneItems) > 0 {
		if len(doneItems) > 10 {
			doneItems = doneItems[len(doneItems)-10:]
		}
		carry.Done = strings.Join(doneItems, "; ")
	} else {
		carry.Done = "(none yet)"
	}
	if lastUser != "" {
		firstLine := strings.Split(lastUser, "\n")[0]
		carry.Next = "Continue: " + firstLine
	} else if carry.Request != "" {
		firstLine := strings.Split(carry.Request, "\n")[0]
		carry.Next = "Continue: " + firstLine
	} else {
		carry.Next = "Continue the current task."
	}
	if carry.Folder == "" {
		carry.Folder = "(unknown)"
	}
	if carry.Branch == "" {
		carry.Branch = "(unknown)"
	}
	if carry.Request == "" {
		carry.Request = "(none)"
	}

	changed := "(none)"
	if len(carry.ChangedFiles) > 0 {
		changed = strings.Join(carry.ChangedFiles, ", ")
	}

	// Preserve multiline Request word-for-word using 2-space continuation indent.
	reqFormatted := strings.ReplaceAll(carry.Request, "\n", "\n  ")

	return "\n\n" + strings.Join([]string{
		carryBlockStart,
		"Request: " + reqFormatted,
		"Plan: " + carry.Plan,
		"Folder: " + carry.Folder,
		"Branch: " + carry.Branch,
		"Changed files: " + changed,
		"Done: " + carry.Done,
		"Next: " + carry.Next,
		carryBlockEnd,
	}, "\n")
}

// SummaryRecord records when a session was last summarized and its token
// counts before and after, for /context Usage (Order 16 Part 3.2).
type SummaryRecord struct {
	At         time.Time
	FromTokens int
	ToTokens   int
}

var (
	lastSummaryMu sync.RWMutex
	lastSummaries = map[string]SummaryRecord{}
)

func recordLastSummary(sessionID string, fromTokens, toTokens int) {
	if sessionID == "" {
		return
	}
	lastSummaryMu.Lock()
	lastSummaries[sessionID] = SummaryRecord{
		At:         time.Now(),
		FromTokens: fromTokens,
		ToTokens:   toTokens,
	}
	lastSummaryMu.Unlock()
}

// LastSummary returns the most recent summary record for sessionID, if any.
func LastSummary(sessionID string) (SummaryRecord, bool) {
	lastSummaryMu.RLock()
	defer lastSummaryMu.RUnlock()
	r, ok := lastSummaries[sessionID]
	return r, ok
}

// FormatCompactNotice formats the single visible line shown when automatic
// compaction runs (Stage B2.5).
func FormatCompactNotice(fromTokens, toTokens int) string {
	return fmt.Sprintf("summarized from %d to %d tokens, same session, work continues", fromTokens, toTokens)
}

func currentGitBranch(dir string) string {
	if strings.TrimSpace(dir) == "" {
		return ""
	}
	cmd := osutil.HideWindow(exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD"))
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (a *agent) nextRequestTokens(sessionID string, msgs []message.Message, toolMsg message.Message) int {
	if s, ok := LastSpeed(sessionID); ok {
		if n, ok := MeasuredNextRequest(speedUsage(s), toolMsg); ok && n > 0 {
			sent, _ := a.sentSchemas.Load(sessionID)
			before, _ := sent.(int)
			return n + addedSchemaTokens(before, schemaTokens(a.visibleTools(sessionID)))
		}
	}
	return a.estimateRequest(sessionID, msgs)
}

// maybeCompactMidTurn checks the size of msgHistory after a tool step. When
// autoCompact is enabled and the estimated request size reaches the configured
// limit, it summarizes the conversation between steps, persists the summary in
// the same session, emits the one-line notice, and returns the compacted
// history so the same request continues seamlessly.
//
// On any error (provider failure, empty summary, store failure), nothing is
// lost: it returns the original msgHistory untouched and failed=true so the
// caller does not retry in a loop (Stage B2.4).
func (a *agent) maybeCompactMidTurn(
	ctx context.Context,
	sessionID string,
	msgHistory []message.Message,
	toolMsg message.Message,
	alreadyFailed bool,
) ([]message.Message, bool, bool) {
	if alreadyFailed || a.agentName != config.AgentCoder {
		return msgHistory, false, false
	}
	cfg := config.Get()
	if cfg == nil || !cfg.AutoCompact {
		return msgHistory, false, false
	}
	prov := a.prov()
	if prov == nil {
		return msgHistory, false, false
	}
	usable := UsableWindow(prov.Model())
	limit := config.AutoCompactLimit(int64(usable))
	if limit <= 0 {
		return msgHistory, false, false
	}

	est := a.nextRequestTokens(sessionID, msgHistory, toolMsg)
	if int64(est) < limit {
		return msgHistory, false, false
	}

	sumProv := a.summarizeProvider
	if sumProv == nil {
		sumProv = prov
	}
	// Guarantee no tool call is left without its result before summarizing.
	safeMsgs := answerOrphanedToolCalls(msgHistory)
	summarizePrompt := "Provide a detailed but concise summary of our conversation above so we can continue the current task without losing progress. Preserve exact file paths, findings, and next steps."
	msgsWithPrompt := append(append([]message.Message{}, safeMsgs...), message.Message{
		Role:  message.User,
		Parts: []message.ContentPart{message.TextContent{Text: summarizePrompt}},
	})

	usedProv := sumProv
	resp, err := usedProv.SendMessages(ctx, msgsWithPrompt, nil)
	if err != nil && prov != usedProv {
		usedProv = prov
		resp, err = usedProv.SendMessages(ctx, msgsWithPrompt, nil)
	}
	if err != nil {
		logging.WarnPersist("Mid-turn auto-summary failed (keeping current history): " + err.Error())
		return msgHistory, false, true
	}
	summary := strings.TrimSpace(resp.Content)
	if summary == "" {
		logging.WarnPersist("Mid-turn auto-summary returned empty text (keeping current history).")
		return msgHistory, false, true
	}

	workDir := config.WorkingDirectory()
	summary += BuildVerbatimCarryBlock(safeMsgs, workDir, currentGitBranch(workDir))
	summary += readCoverage(safeMsgs)

	// Persist summary into the same session when a store is wired.
	var summaryMsg message.Message
	if a.messages != nil {
		created, cErr := a.messages.Create(ctx, sessionID, message.CreateMessageParams{
			Role: message.Assistant,
			Parts: []message.ContentPart{
				message.TextContent{Text: summary},
				message.Finish{
					Reason: message.FinishReasonEndTurn,
					Time:   time.Now().Unix(),
				},
			},
			Model: usedProv.Model().ID,
		})
		if cErr != nil {
			logging.WarnPersist("Mid-turn auto-summary could not be saved (keeping current history): " + cErr.Error())
			return msgHistory, false, true
		}
		summaryMsg = created
		if a.sessions != nil {
			if sess, sErr := a.sessions.Get(ctx, sessionID); sErr == nil {
				sess.SummaryMessageID = created.ID
				_, _ = a.sessions.Save(ctx, sess)
			}
		}
	} else {
		summaryMsg = message.Message{
			ID:    "midturn-summary",
			Role:  message.Assistant,
			Parts: []message.ContentPart{message.TextContent{Text: summary}},
			Model: usedProv.Model().ID,
		}
	}

	// Send the summary to the provider as a User message (just like
	// sliceFromSummary in agent.go: "so every provider accepts it"), while the
	// stored session message keeps its Assistant role.
	userSummaryMsg := summaryMsg
	userSummaryMsg.Role = message.User
	newHist := []message.Message{userSummaryMsg}
	toTokens := a.estimateRequest(sessionID, newHist)
	recordLastSummary(sessionID, est, toTokens)
	notice := FormatCompactNotice(est, toTokens)
	logging.InfoPersist(notice)
	if a.Broker != nil {
		a.Publish(pubsub.CreatedEvent, AgentEvent{
			Type:     AgentEventTypeSummarize,
			Progress: notice,
		})
	}
	return newHist, true, false
}
