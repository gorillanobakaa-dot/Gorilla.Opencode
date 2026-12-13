package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/peers"
	"github.com/opencode-ai/opencode/internal/session"
)

// ContextUsagePart is one drill-down item inside a category (e.g. a single
// tool, an MCP server or tool, a rules file with its path, or a message).
type ContextUsagePart struct {
	Name   string
	Detail string
	Tokens int
}

// ContextUsageCategory is one row in the /context Usage breakdown.
type ContextUsageCategory struct {
	ID       string
	Name     string
	ColorKey string // semantic color key: primary, secondary, accent, info, warning, error, success, muted, free
	Tokens   int
	Percent  float64
	Parts    []ContextUsagePart
}

// TopContextItem is one entry in "Who spends the most" (top 10 largest items).
type TopContextItem struct {
	Label       string
	Kind        string // "tool result", "tool call", "your message", "answer"
	Tokens      int
	QuestionNum int
}

// RepeatedFileRead tracks a file read more than once in the active history.
type RepeatedFileRead struct {
	Path         string
	Count        int
	RepeatTokens int
}

// HelperUsagePart reports tokens/cost spent by a helper (sub-agent) apart from
// the main conversation window.
type HelperUsagePart struct {
	Name           string
	Model          string
	Tokens         int
	CostUSD        float64
	IsSubscription bool
}

// SessionSpendSummary aggregates the session's cumulative token/cost totals.
type SessionSpendSummary struct {
	Requests       int
	NewInput       int64
	CacheRead      int64
	CacheWrite     int64
	Thinking       int64
	CostUSD        float64
	IsSubscription bool
	UsageReported  bool
	// A count of 0 is a real zero only when the server reports the figure.
	CacheReadReported  bool
	CacheWriteReported bool

	OnMachine     bool // the model runs on this computer
	ResentPercent int  // share of this session's input that was sent again
}

// NotReported is printed instead of 0 for a figure the server never sends.
const NotReported = "not reported"

// CacheFigure words one cache count: a number when the server reported it,
// else NotReported (never a false 0).
func CacheFigure(n int64, reported bool, format func(int64) string) string {
	if n == 0 && !reported {
		return NotReported
	}
	return format(n)
}

// ContextUsageReport is the complete, single-source breakdown shown by
// `/context` (Usage view) and `--plain /context`.
type ContextUsageReport struct {
	ModelName            string
	Window               int
	WindowKnown          bool
	UsedTokens           int // sum of non-free categories (estimated or measured)
	UsedPercent          float64
	MeasuredInputTokens  int64 // server's own count of last request (0 if unreported)
	EstimatedInputTokens int   // sum of estimated input parts before output reserve
	AutoCompactEnabled   bool
	AutoCompactAt        int64
	AutoCompactMaxTokens int64
	LastSummary          *SummaryRecord
	Now                  time.Time

	// Categories contains only applicable rows. When WindowKnown is true, the
	// sum of all Categories' Tokens equals Window.
	Categories []ContextUsageCategory

	// Deferred tools (not loaded yet) — shown apart and NOT in the sum.
	DeferredBuiltIn []ContextUsagePart
	DeferredMCP     []ContextUsagePart
	DeferredTokens  int

	// P54: the cost of the tool list in one line for the owner: how many tools
	// exist, how many send a schema now, and what those schemas cost.
	ToolsAvailable    int
	ToolsLoaded       int
	ToolsLoadedTokens int

	// "Who spends the most"
	TopItems      []TopContextItem
	RepeatedReads []RepeatedFileRead
	SessionSpend  SessionSpendSummary
	Helpers       []HelperUsagePart
	Advice        []string
}

// ContextFilePart is one loaded rules/memory file with its path and content.
type ContextFilePart struct {
	Path    string
	Content string
}

// ContextUsageInput gathers the exact same prompt, history, and tools that the
// next request will use (Order 16 Part 3.6). Opening /context never contacts
// any model and costs nothing.
type ContextUsageInput struct {
	Model           models.Model
	Session         session.Session
	Messages        []message.Message
	AllTools        []tools.BaseTool
	SystemPrompt    string
	EnvAndToolTable string
	RulesFiles      []ContextFilePart
	McpInstructions []ContextUsagePart
	LastUsage       provider.TokenUsage
	SessionRequests int
	LastSummary     *SummaryRecord
	Helpers         []HelperUsagePart
	Now             time.Time
}

// BuildContextUsage is the SINGLE function that computes the /context Usage
// breakdown from the exact same prompt, post-summary history, and visibleTools
// that the next request uses.
func BuildContextUsage(in ContextUsageInput) ContextUsageReport {
	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}

	window := int(in.Model.ContextWindow)
	if window <= 0 {
		window = UsableWindow(in.Model)
	}
	windowKnown := window > 0

	modelName := in.Model.Name
	if modelName == "" {
		modelName = string(in.Model.ID)
	}
	if modelName == "" {
		modelName = "(no model selected)"
	}

	cfg := config.Get()
	autoEnabled := true
	autoMax := int64(config.DefaultAutoCompactMaxTokens)
	if cfg != nil {
		autoEnabled = cfg.AutoCompact
		if cfg.AutoCompactMaxTokens > 0 {
			autoMax = cfg.AutoCompactMaxTokens
		}
	}
	autoAt := int64(0)
	if windowKnown {
		autoAt = config.AutoCompactLimit(int64(window))
	}

	// 1. Slice history the EXACT same way agent.go sends it (post-summary).
	sentMsgs := sliceFromSummary(in.Messages, in.Session.SummaryMessageID)

	// 2. Partition tools via the EXACT same VisibleTools filter used on the wire.
	deferring := config.LoadoutEnabled(config.ToolSearchComponentID)
	visible := tools.VisibleTools(in.AllTools, in.Session.ID, deferring)
	visibleSet := map[string]bool{}
	for _, tl := range visible {
		visibleSet[tl.Info().Name] = true
	}

	var builtinParts, mcpParts []ContextUsagePart
	var deferredBuiltIn, deferredMCP []ContextUsagePart
	mcpServerTokens := map[string]int{}
	mcpServerTools := map[string][]string{}

	for _, tl := range in.AllTools {
		name := tl.Info().Name
		tok := toolTokens(tl)
		mt, isMcp := tl.(*mcpTool)
		if visibleSet[name] {
			if isMcp {
				mcpParts = append(mcpParts, ContextUsagePart{
					Name:   name,
					Detail: "MCP server: " + mt.mcpName,
					Tokens: tok,
				})
				mcpServerTokens[mt.mcpName] += tok
				mcpServerTools[mt.mcpName] = append(mcpServerTools[mt.mcpName], name)
			} else {
				builtinParts = append(builtinParts, ContextUsagePart{
					Name:   name,
					Tokens: tok,
				})
			}
		} else {
			if isMcp {
				deferredMCP = append(deferredMCP, ContextUsagePart{
					Name:   name,
					Detail: "MCP server: " + mt.mcpName,
					Tokens: tok,
				})
			} else {
				deferredBuiltIn = append(deferredBuiltIn, ContextUsagePart{
					Name:   name,
					Tokens: tok,
				})
			}
		}
	}
	sortPartsDesc(builtinParts)
	sortPartsDesc(mcpParts)
	sortPartsDesc(deferredBuiltIn)
	sortPartsDesc(deferredMCP)

	// 3. System prompt sections, rules/memory files, env + tool table.
	var sysPromptParts []ContextUsagePart
	sysPromptTok := 0
	if in.SystemPrompt != "" {
		sysPromptTok = len(in.SystemPrompt) / 4
		for _, s := range prompt.CoderSections() {
			if config.LoadoutEnabled(s.ID) && !config.ProfileOmitsComponent(string(in.Model.ID), s.ID) && s.Tokens > 0 {
				label := s.Header
				if label == "" {
					label = "preamble (identity)"
				}
				sysPromptParts = append(sysPromptParts, ContextUsagePart{
					Name:   label,
					Tokens: s.Tokens,
				})
			}
		}
		sortPartsDesc(sysPromptParts)
	}

	var rulesParts []ContextUsagePart
	rulesTok := 0
	for _, rf := range in.RulesFiles {
		t := len(rf.Content) / 4
		if t <= 0 && len(rf.Content) > 0 {
			t = 1
		}
		rulesTok += t
		rulesParts = append(rulesParts, ContextUsagePart{
			Name:   filepath.Base(rf.Path),
			Detail: rf.Path,
			Tokens: t,
		})
	}
	sortPartsDesc(rulesParts)

	envTok := len(in.EnvAndToolTable) / 4
	mcpInstTok := sumParts(in.McpInstructions)
	mcpInstParts := append([]ContextUsagePart(nil), in.McpInstructions...)
	sortPartsDesc(mcpInstParts)

	// 4. Walk post-summary history (NO old reasoning!), tracking categories,
	//    top 10 items, repeated file reads, and which MCP tools were actually used.
	var (
		userTok, assistantTok, toolCallTok, toolResultTok, summaryTok, programTok int
		userParts, assistantParts, toolCallParts, toolResultParts                 []ContextUsagePart
		summaryParts, programParts                                                []ContextUsagePart
		topItems                                                                  []TopContextItem
		usedToolNames                                                             = map[string]bool{}
		callMetaByID                                                              = map[string]struct{ name, label, filePath string; qNum int }{}
		fileReadTokens                                                            = map[string][]int{}
		questionNum                                                               = 0
	)

	for i, m := range sentMsgs {
		isSummaryMsg := (in.Session.SummaryMessageID != "" && m.ID == in.Session.SummaryMessageID) ||
			(i == 0 && strings.Contains(m.Content().String(), carryBlockStart))

		switch m.Role {
		case message.User:
			txt := m.Content().String()
			tok := len(txt) / 4
			if tok == 0 && len(txt) > 0 {
				tok = 1
			}
			redacted, _ := tools.MaskSecrets("user", txt)
			preview := shortPreview(redacted, previewMax)
			if isSummaryMsg {
				summaryTok += tok
				summaryParts = append(summaryParts, ContextUsagePart{
					Name:   "Conversation summary",
					Detail: preview,
					Tokens: tok,
				})
			} else if strings.HasPrefix(txt, SteerPrefix) || peers.IsFence(txt) {
				programTok += tok
				programParts = append(programParts, ContextUsagePart{
					Name:   "Program / hook message",
					Detail: preview,
					Tokens: tok,
				})
			} else {
				questionNum++
				userTok += tok
				userParts = append(userParts, ContextUsagePart{
					Name:   fmt.Sprintf("Question #%d", questionNum),
					Detail: preview,
					Tokens: tok,
				})
				topItems = append(topItems, TopContextItem{
					Label:       preview,
					Kind:        "your message",
					Tokens:      tok,
					QuestionNum: questionNum,
				})
			}

		case message.Assistant:
			if isSummaryMsg {
				txt := m.Content().String()
				tok := len(txt) / 4
				summaryTok += tok
				summaryParts = append(summaryParts, ContextUsagePart{
					Name:   "Conversation summary",
					Detail: shortPreview(plainMarkdown(txt), previewMax),
					Tokens: tok,
				})
				continue
			}
			// Text answers only — old reasoning is NOT resent to the model (3.6).
			if txt := m.Content().String(); txt != "" {
				tok := len(txt) / 4
				if tok == 0 {
					tok = 1
				}
				assistantTok += tok
				redacted, _ := tools.MaskSecrets("assistant", txt)
				preview := shortPreview(plainMarkdown(redacted), previewMax)
				assistantParts = append(assistantParts, ContextUsagePart{
					Name:   fmt.Sprintf("Answer (Q#%d)", max(1, questionNum)),
					Detail: preview,
					Tokens: tok,
				})
				topItems = append(topItems, TopContextItem{
					Label:       preview,
					Kind:        "answer",
					Tokens:      tok,
					QuestionNum: max(1, questionNum),
				})
			}
			for _, tc := range m.ToolCalls() {
				usedToolNames[tc.Name] = true
				tok := (len(tc.Name) + len(tc.Input)) / 4
				if tok == 0 {
					tok = 1
				}
				label, fp := describeToolCallRedacted(tc)
				callMetaByID[tc.ID] = struct{ name, label, filePath string; qNum int }{
					name: tc.Name, label: label, filePath: fp, qNum: max(1, questionNum),
				}
				toolCallTok += tok
				toolCallParts = append(toolCallParts, ContextUsagePart{
					Name:   tc.Name,
					Detail: label,
					Tokens: tok,
				})
				topItems = append(topItems, TopContextItem{
					Label:       label,
					Kind:        "tool call",
					Tokens:      tok,
					QuestionNum: max(1, questionNum),
				})
			}

		case message.Tool:
			for _, tr := range m.ToolResults() {
				tok := len(tr.Content) / 4
				if tok == 0 && len(tr.Content) > 0 {
					tok = 1
				}
				meta := callMetaByID[tr.ToolCallID]
				label := meta.label
				if label == "" {
					label = tr.Name
				}
				if label == "" {
					label = "tool result"
				}
				toolResultTok += tok
				toolResultParts = append(toolResultParts, ContextUsagePart{
					Name:   label,
					Detail: fmt.Sprintf("Q#%d", max(1, meta.qNum)),
					Tokens: tok,
				})
				topItems = append(topItems, TopContextItem{
					Label:       label,
					Kind:        "tool result",
					Tokens:      tok,
					QuestionNum: max(1, meta.qNum),
				})
				if meta.name == tools.ViewToolName && meta.filePath != "" {
					fileReadTokens[meta.filePath] = append(fileReadTokens[meta.filePath], tok)
				}
			}
		}
	}

	sortPartsDesc(userParts)
	sortPartsDesc(assistantParts)
	sortPartsDesc(toolCallParts)
	sortPartsDesc(toolResultParts)
	sortPartsDesc(summaryParts)
	sortPartsDesc(programParts)

	// Top 10 largest items in the conversation.
	sort.Slice(topItems, func(i, j int) bool {
		if topItems[i].Tokens != topItems[j].Tokens {
			return topItems[i].Tokens > topItems[j].Tokens
		}
		return topItems[i].Label < topItems[j].Label
	})
	if len(topItems) > 10 {
		topItems = topItems[:10]
	}

	// Files read more than once and what the repeats cost.
	var repeated []RepeatedFileRead
	for fp, reads := range fileReadTokens {
		if len(reads) < 2 {
			continue
		}
		repeatTok := 0
		for _, r := range reads[1:] {
			repeatTok += r
		}
		repeated = append(repeated, RepeatedFileRead{
			Path:         fp,
			Count:        len(reads),
			RepeatTokens: repeatTok,
		})
	}
	sort.Slice(repeated, func(i, j int) bool {
		if repeated[i].RepeatTokens != repeated[j].RepeatTokens {
			return repeated[i].RepeatTokens > repeated[j].RepeatTokens
		}
		return repeated[i].Path < repeated[j].Path
	})

	// 5. Build category list (only applicable / non-zero categories).
	var cats []ContextUsageCategory
	addCat := func(id, name, color string, tok int, parts []ContextUsagePart) {
		if tok <= 0 {
			return
		}
		cats = append(cats, ContextUsageCategory{
			ID:       id,
			Name:     name,
			ColorKey: color,
			Tokens:   tok,
			Parts:    parts,
		})
	}

	addCat("system_prompt", "System prompt", "primary", sysPromptTok, sysPromptParts)
	addCat("rules_memory", "Rules and memory files", "accent", rulesTok, rulesParts)
	addCat("env_tool_table", "Environment and tool table", "secondary", envTok, nil)
	addCat("builtin_tools", "Built-in tools", "info", sumParts(builtinParts), builtinParts)
	addCat("mcp_tools", "MCP tools", "warning", sumParts(mcpParts), mcpParts)
	addCat("mcp_instructions", "MCP server instructions", "warning", mcpInstTok, mcpInstParts)
	addCat("summary", "Conversation summary", "accent", summaryTok, summaryParts)
	addCat("program_hooks", "Program and hook messages", "muted", programTok, programParts)
	addCat("user", "Your messages", "success", userTok, userParts)
	addCat("assistant", "Model answers", "primary", assistantTok, assistantParts)
	addCat("tool_calls", "Tool calls", "info", toolCallTok, toolCallParts)
	addCat("tool_results", "Tool results", "error", toolResultTok, toolResultParts)

	estInput := 0
	for _, c := range cats {
		estInput += c.Tokens
	}

	measuredInput := in.LastUsage.InputTokens + in.LastUsage.CacheReadTokens + in.LastUsage.CacheCreationTokens
	if measuredInput > int64(estInput) {
		diff := int(measuredInput) - estInput
		addCat("not_explained", "Not explained (measured - estimate)", "muted", diff, nil)
	}

	usedInput := estInput
	if measuredInput > int64(usedInput) {
		usedInput = int(measuredInput)
	}

	// Space kept for the answer (output reserve).
	reserve := int(in.Model.DefaultMaxTokens)
	if windowKnown && reserve > 0 {
		reserve = int(AnswerReserve(int64(window), int64(reserve)))
		if usedInput+reserve > window {
			reserve = max(0, window-usedInput)
		}
		if reserve > 0 {
			addCat("output_reserve", "Space kept for the answer", "muted", reserve, nil)
		}
	}

	usedTotal := 0
	for _, c := range cats {
		usedTotal += c.Tokens
	}

	// Free space so parts + free_space == Window (Order 16 Part 3.6).
	if windowKnown {
		free := window - usedTotal
		if free < 0 {
			free = 0
		}
		cats = append(cats, ContextUsageCategory{
			ID:       "free_space",
			Name:     "Free space",
			ColorKey: "free",
			Tokens:   free,
		})
	}

	// Compute percentages against Window (when known).
	if windowKnown {
		for i := range cats {
			cats[i].Percent = float64(cats[i].Tokens) / float64(window) * 100
		}
	}
	usedPct := 0.0
	if windowKnown {
		usedPct = float64(usedTotal) / float64(window) * 100
	}

	// 6. Session spend summary (subscription -> "quota", never false $0.00).
	isSub := in.Model.CostPer1MIn == 0 && in.Model.CostPer1MOut == 0
	usageReported := in.LastUsage.InputTokens > 0 || in.LastUsage.OutputTokens > 0 ||
		in.LastUsage.CacheReadTokens > 0 || in.LastUsage.CacheCreationTokens > 0 ||
		in.Session.PromptTokens > 0 || in.Session.CompletionTokens > 0
	spend := SessionSpendSummary{
		Requests:       in.SessionRequests,
		NewInput:       in.LastUsage.InputTokens,
		CacheRead:      in.LastUsage.CacheReadTokens,
		CacheWrite:     in.LastUsage.CacheCreationTokens,
		Thinking:       in.LastUsage.ReasoningTokens,
		CostUSD:        in.Session.Cost,
		IsSubscription: isSub,
		UsageReported:  usageReported,

		CacheReadReported: in.LastUsage.CacheReported,
		// Only Anthropic bills and reports cache writes; an OpenAI-compatible
		// "cached_tokens" field says nothing about writes.
		CacheWriteReported: in.LastUsage.CacheReported && in.Model.Provider == models.ProviderAnthropic,

		OnMachine:     models.IsOnMachine(in.Model.ID),
		ResentPercent: int(100*in.Session.ResentShare() + 0.5),
	}

	// 7. Advice (1-2 lines with real numbers; advice only, never auto-switches).
	var advice []string
	var unusedServers []string
	for srv, tok := range mcpServerTokens {
		if tok <= 0 {
			continue
		}
		used := false
		for _, tn := range mcpServerTools[srv] {
			if usedToolNames[tn] {
				used = true
				break
			}
		}
		if !used {
			unusedServers = append(unusedServers, srv)
		}
	}
	sort.Slice(unusedServers, func(i, j int) bool {
		return mcpServerTokens[unusedServers[i]] > mcpServerTokens[unusedServers[j]]
	})
	if len(unusedServers) > 0 {
		srv := unusedServers[0]
		advice = append(advice, fmt.Sprintf(
			"MCP: %s costs ~%d tokens per request and was not used in this session: turn it off in Loadout (Tab).",
			srv, mcpServerTokens[srv],
		))
	}
	if len(repeated) > 0 && repeated[0].RepeatTokens >= 200 {
		advice = append(advice, fmt.Sprintf(
			"%s was read %d times (~%d repeat tokens).",
			filepath.Base(repeated[0].Path), repeated[0].Count, repeated[0].RepeatTokens,
		))
	}
	if len(advice) > 2 {
		advice = advice[:2]
	}

	return ContextUsageReport{
		ModelName:            modelName,
		Window:               window,
		WindowKnown:          windowKnown,
		UsedTokens:           usedTotal,
		UsedPercent:          usedPct,
		MeasuredInputTokens:  measuredInput,
		EstimatedInputTokens: estInput,
		AutoCompactEnabled:   autoEnabled,
		AutoCompactAt:        autoAt,
		AutoCompactMaxTokens: autoMax,
		LastSummary:          in.LastSummary,
		Now:                  now,
		Categories:           cats,
		DeferredBuiltIn:      deferredBuiltIn,
		DeferredMCP:          deferredMCP,
		DeferredTokens:       sumParts(deferredBuiltIn) + sumParts(deferredMCP),
		ToolsAvailable:       len(in.AllTools),
		ToolsLoaded:          len(builtinParts) + len(mcpParts),
		ToolsLoadedTokens:    sumParts(builtinParts) + sumParts(mcpParts),
		TopItems:             topItems,
		RepeatedReads:        repeated,
		SessionSpend:         spend,
		Helpers:              in.Helpers,
		Advice:               advice,
	}
}

// BuildSessionContextUsage builds a live ContextUsageReport for the active
// coder session without making any model call or spending any tokens (3.7).
func BuildSessionContextUsage(a Service, sess session.Session, msgs []message.Message, allTools []tools.BaseTool) ContextUsageReport {
	var mdl models.Model
	var lastU provider.TokenUsage
	if a != nil {
		mdl = a.Model()
		lastU = a.LastUsage()
	} else if cfg := config.Get(); cfg != nil {
		if ac, ok := cfg.Agents[config.AgentCoder]; ok {
			if m, ok := models.SupportedModels[ac.Model]; ok {
				mdl = m
			}
		}
	}

	var sysPrompt, envTable string
	if mdl.Provider != "" {
		sysPrompt = prompt.BaseCoderPrompt(mdl.Provider)
	} else {
		sysPrompt = prompt.BaseCoderPrompt(models.ProviderLocal)
	}
	if config.LoadoutEnabled("prompt.env") {
		envTable = prompt.EnvironmentInfoBlock()
		if tbl := prompt.ToolTable(); tbl != "" && config.ProfileKeeps(string(mdl.ID), "tooltable") {
			envTable += "\n\n" + tbl
		}
	}
	if cat := prompt.DeferredCatalogue(); cat != "" && config.LoadoutEnabled(config.ToolSearchComponentID) {
		envTable += "\n\n" + cat
	}

	// Collect loaded rules/memory files from workspace roots.
	rulesFiles := collectLoadedContextFiles()

	// Collect any MCP server instructions.
	var mcpInst []ContextUsagePart
	mcpServerInfo.Range(func(k, v any) bool {
		srv, _ := k.(string)
		desc, _ := v.(mcpDescriptor)
		if strings.TrimSpace(desc.Instructions) != "" {
			mcpInst = append(mcpInst, ContextUsagePart{
				Name:   srv,
				Detail: shortPreview(desc.Instructions, previewMax),
				Tokens: len(desc.Instructions) / 4,
			})
		}
		return true
	})

	var lastSum *SummaryRecord
	if r, ok := LastSummary(sess.ID); ok {
		cp := r
		lastSum = &cp
	}

	reqs := 0
	for _, m := range msgs {
		if m.Role == message.Assistant {
			reqs++
		}
	}

	return BuildContextUsage(ContextUsageInput{
		Model:           mdl,
		Session:         sess,
		Messages:        msgs,
		AllTools:        allTools,
		SystemPrompt:    sysPrompt,
		EnvAndToolTable: envTable,
		RulesFiles:      rulesFiles,
		McpInstructions: mcpInst,
		LastUsage:       lastU,
		SessionRequests: reqs,
		LastSummary:     lastSum,
		Now:             time.Now(),
	})
}

func collectLoadedContextFiles() []ContextFilePart {
	cfg := config.Get()
	if cfg == nil {
		return nil
	}
	var out []ContextFilePart
	seen := map[string]bool{}
	for _, root := range config.Roots() {
		for _, p := range cfg.ContextPaths {
			full := p
			if !filepath.IsAbs(full) {
				full = filepath.Join(root, p)
			}
			info, err := os.Stat(full)
			if err != nil || info.IsDir() || seen[full] {
				continue
			}
			if b, err := os.ReadFile(full); err == nil && len(b) > 0 {
				seen[full] = true
				out = append(out, ContextFilePart{Path: full, Content: string(b)})
			}
		}
	}
	return out
}

// FormatContextUsagePlain renders the ContextUsageReport as a clean plain-text
// table suitable for `--plain /context` and no-color terminals (Order 16 Part 3.8).
func FormatContextUsagePlain(rep ContextUsageReport, width int) string {
	if width <= 0 {
		width = 80
	}
	var b strings.Builder
	if rep.WindowKnown {
		fmt.Fprintf(&b, "Context usage — %s: ~%d / %d tokens (%.1f%%)\n",
			rep.ModelName, rep.UsedTokens, rep.Window, rep.UsedPercent)
		if rep.MeasuredInputTokens > 0 {
			fmt.Fprintf(&b, "Last request (measured by server): %d input tokens (parts below are ~estimates)\n", rep.MeasuredInputTokens)
		}
		if rep.AutoCompactEnabled && rep.AutoCompactAt > 0 {
			fmt.Fprintf(&b, "%s; /compact runs it now\n", SummaryLine(rep))
		}
	} else {
		fmt.Fprintf(&b, "Context usage — %s: ~%d tokens (window size unknown)\n", rep.ModelName, rep.UsedTokens)
	}

	if rep.LastSummary != nil {
		mins := int(rep.Now.Sub(rep.LastSummary.At).Minutes())
		if mins < 0 {
			mins = 0
		}
		fmt.Fprintf(&b, "Summarized %d minutes ago, from %d to %d tokens\n",
			mins, rep.LastSummary.FromTokens, rep.LastSummary.ToTokens)
	} else {
		fmt.Fprintf(&b, "Last summary: not yet\n")
	}

	b.WriteString("\nCategories (" + TokenHint + "):\n")
	for _, c := range rep.Categories {
		prefix := "~"
		if c.ID == "not_explained" {
			prefix = ""
		}
		if rep.WindowKnown {
			fmt.Fprintf(&b, "  %-34s %s%7d  (%5.1f%%)\n", c.Name, prefix, c.Tokens, c.Percent)
		} else {
			fmt.Fprintf(&b, "  %-34s %s%7d\n", c.Name, prefix, c.Tokens)
		}
		if help := CategoryHelp(c.ID); help != "" {
			fmt.Fprintf(&b, "      %s\n", help)
		}
	}

	if rep.ToolsAvailable > 0 {
		fmt.Fprintf(&b, "\n%s\n", ToolsCostLine(rep))
	}
	if rep.DeferredTokens > 0 {
		fmt.Fprintf(&b, "\nDeferred (not loaded yet, not in sum): ~%d tokens (%d built-in, %d MCP)\n",
			rep.DeferredTokens, len(rep.DeferredBuiltIn), len(rep.DeferredMCP))
	}

	if len(rep.TopItems) > 0 {
		b.WriteString("\nWho spends the most (top items):\n")
		for i, it := range rep.TopItems {
			fmt.Fprintf(&b, "  %2d. [%-11s Q#%d] ~%6d tok  %s\n", i+1, it.Kind, it.QuestionNum, it.Tokens, it.Label)
		}
	}
	if len(rep.RepeatedReads) > 0 {
		b.WriteString("\nRepeated file reads:\n")
		for _, rr := range rep.RepeatedReads {
			fmt.Fprintf(&b, "  %s: read %d times (~%d repeat tokens)\n", rr.Path, rr.Count, rr.RepeatTokens)
		}
	}

	b.WriteString("\n")
	for _, line := range SessionLines(rep.SessionSpend) {
		b.WriteString(line + "\n")
	}

	if len(rep.Helpers) > 0 {
		b.WriteString("\nHelpers (separate from this window):\n")
		for _, h := range rep.Helpers {
			fmt.Fprintf(&b, "  %-20s model=%-24s ~%d tokens\n", h.Name, h.Model, h.Tokens)
		}
	}

	if len(rep.Advice) > 0 {
		b.WriteString("\nAdvice:\n")
		for _, line := range rep.Advice {
			fmt.Fprintf(&b, "  - %s\n", line)
		}
	}
	return b.String()
}

func describeToolCallRedacted(tc message.ToolCall) (label string, filePath string) {
	var args map[string]any
	_ = json.Unmarshal([]byte(tc.Input), &args)
	switch tc.Name {
	case tools.BashToolName:
		cmd, _ := args["command"].(string)
		cmd, _ = tools.MaskSecrets(tc.Name, cmd)
		return "bash: " + shortPreview(cmd, previewMax), ""
	case tools.ViewToolName, tools.EditToolName, tools.WriteToolName, tools.PatchToolName:
		for _, k := range []string{"file_path", "path"} {
			if fp, ok := args[k].(string); ok && fp != "" {
				return tc.Name + ": " + fp, fp
			}
		}
	}
	raw, _ := tools.MaskSecrets(tc.Name, tc.Input)
	return tc.Name + " " + shortPreview(raw, previewMax), ""
}

// previewMax bounds one item on the details pages. It only stops a pasted file
// from filling them: the dialog wraps, so it need not cut at the screen width.
const previewMax = 300

func shortPreview(s string, maxLen int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > maxLen && maxLen > 3 {
		return string(r[:maxLen-3]) + "..."
	}
	return string(r)
}

// SessionLines says in plain words what this session sent and what it cost.
// Token figures are those of the newest request: that is what the server
// reports, so it is what the words say.
func SessionLines(s SessionSpendSummary) []string {
	if !s.UsageReported {
		return []string{"This session: no provider usage reported yet."}
	}
	reused := CacheFigure(s.CacheRead, s.CacheReadReported, commas) + " tokens"
	if s.CacheRead == 0 && !s.CacheReadReported {
		reused = "not reported by this server (so this is not zero)"
	}
	saved := ""
	if s.CacheWrite > 0 || s.CacheWriteReported {
		saved = " Saved in the cache for next time: " + commas(s.CacheWrite) + " tokens."
	}
	thinking := NotReported
	if s.Thinking > 0 {
		thinking = commas(s.Thinking)
	}
	cost := fmt.Sprintf("$%.4f so far.", s.CostUSD)
	switch {
	case s.OnMachine:
		cost = "free, the model runs on this computer."
	case s.IsSubscription:
		cost = "covered by your plan (no per-token charge)."
	}
	lines := []string{
		fmt.Sprintf("This session: %d requests. Cost: %s", s.Requests, cost),
		fmt.Sprintf("Last request: new text sent: %s tokens. Earlier text the server re-used from its cache: %s.%s Thinking tokens: %s.",
			commas(s.NewInput), reused, saved, thinking),
	}
	if s.ResentPercent > 0 {
		lines = append(lines, fmt.Sprintf("%d%% of what was sent was the earlier conversation sent again; /compact or /clear cuts that.", s.ResentPercent))
	}
	return lines
}

// TokenHint explains the unit once, next to the figures.
const TokenHint = "1 token is about 4 characters."

// categoryHelp is one plain sentence per category (audit R4). Every category id
// that BuildContextUsage adds has one: TestEveryCategoryHasHelp checks it.
var categoryHelp = map[string]string{
	"system_prompt":    "The standing rules sent with every request; you pay for them every time.",
	"rules_memory":     "Your project's rules and memory files, sent with every request.",
	"env_tool_table":   "Facts about this computer and the list of tools.",
	"builtin_tools":    "What each built-in tool is called and how to call it.",
	"mcp_tools":        "Tools from connected servers (for example Fieldkit).",
	"mcp_instructions": "Instructions the connected servers ask the model to follow.",
	"summary":          "A short summary that replaced the older part of the conversation.",
	"program_hooks":    "Text added by Gorilla or your hooks, for example a steering note.",
	"user":             "What you have typed so far; the biggest ones are first.",
	"assistant":        "What the model has answered so far; the biggest ones are first.",
	"tool_calls":       "What the model asked tools to do so far; the biggest ones are first.",
	"tool_results":     "What the tools returned so far; the biggest ones are first.",
	"not_explained":    "The server counted more than the parts above add up to.",
	"output_reserve":   "Room held back so the model can reply.",
	"free_space":       "What is left before the conversation must be summarised.",
}

// CategoryHelp is the sentence for one category id, empty for an unknown id.
func CategoryHelp(id string) string { return categoryHelp[id] }

// smallWindow is the size up to which the answer reserve is held down.
const smallWindow = 65536

// AnswerReserve is the most an answer may take from a window: never more than a
// quarter, and on a small window an eighth (at least 4,096), so a 32K window
// does not give a quarter of itself away. The request and /context both use it.
func AnswerReserve(window, maxTokens int64) int64 {
	if window <= 0 || maxTokens <= 0 {
		return maxTokens
	}
	limit := window / 4
	if window <= smallWindow {
		limit = min(limit, max(window/8, 4096))
	}
	return min(maxTokens, limit)
}

// SummaryLine says at what size this conversation really is summarised, and
// which of the two rules decided it.
func SummaryLine(rep ContextUsageReport) string {
	if !rep.AutoCompactEnabled || rep.AutoCompactAt <= 0 {
		return "Auto-summary: off (autoCompact in config.json)"
	}
	why := "85% of this window"
	if rep.AutoCompactAt == rep.AutoCompactMaxTokens {
		why = "your limit autoCompactMaxTokens in config.json"
	}
	return fmt.Sprintf("Auto-summary at %s tokens (%s)", commas(rep.AutoCompactAt), why)
}

// ToolsCostLine is the one line that shows the owner what the tool list costs.
func ToolsCostLine(rep ContextUsageReport) string {
	return fmt.Sprintf("tools: %d available, %d sent, %d deferred, %d tokens",
		rep.ToolsAvailable, rep.ToolsLoaded, len(rep.DeferredBuiltIn)+len(rep.DeferredMCP), rep.ToolsLoadedTokens)
}

func sumParts(parts []ContextUsagePart) int {
	total := 0
	for _, p := range parts {
		total += p.Tokens
	}
	return total
}

func sortPartsDesc(parts []ContextUsagePart) {
	sort.Slice(parts, func(i, j int) bool {
		if parts[i].Tokens != parts[j].Tokens {
			return parts[i].Tokens > parts[j].Tokens
		}
		return parts[i].Name < parts[j].Name
	})
}
