// GORILLA OVERRIDE: clean two-column conversation layout for terminal scrollback.
//
// Design rules (owner, 2026-12-08):
//  1. Two columns: marker at col 0, space at col 1, all text starts at col 2
//     and wrapped lines stay at col 2 (or under a list item's text).
//  2. Exactly one empty line between blocks of different kinds and between
//     paragraphs. None between consecutive steps. Never two empty lines.
//  3. One line per finished step: marker, bold verb (Ran, Read, Edited,
//     Searched, Thought), muted details shortened to width. Consecutive
//     succeeded steps of the same kind group into one line with a count.
//  4. Succeeded step output is hidden by default; failures always show their
//     last lines; edits keep a shortened diff; warnings/errors/questions are
//     never shortened or grouped.
//  5. /expand shows any step's full output; extras-full-view (/fullview) brings
//     back the full verbose layout.
//  6. Colour is never the only signal: markers (>, o, *, x) and bold verbs
//     distinguish every kind in --plain, NO_COLOR and copied text.
//  7. Prose lines wrap at most ~100 columns even in wide windows; code blocks
//     and tables may use the full width.
package chat

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/diff"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

const (
	gutterCols        = 2
	proseMaxCols      = 100
	maxErrorTailLines = 6
	maxEditDiffLines  = 8
)

// isCompactLayout reports whether the clean two-column layout is active.
// Alternate screen keeps its painted panels; fullView brings back the
// verbose layout on demand.
func isCompactLayout() bool {
	return !config.AlternateScreenEnabled() && !config.FullViewEnabled()
}

func maybeStripColor(s string) string {
	if lipgloss.ColorProfile() == termenv.Ascii {
		return ansi.Strip(s)
	}
	return s
}

func proseWidthFor(totalWidth int) int {
	avail := totalWidth - gutterCols
	if avail > proseMaxCols {
		avail = proseMaxCols
	}
	if avail < 10 {
		avail = max(1, totalWidth-gutterCols)
	}
	return avail
}

// collapseBlankLines guarantees no two empty lines ever appear in a row and
// trims leading/trailing empty lines.
func collapseBlankLines(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	out := make([]string, 0, len(lines))
	prevBlank := true // trim leading blank lines
	for _, l := range lines {
		if strings.TrimSpace(ansi.Strip(l)) == "" {
			if prevBlank {
				continue
			}
			out = append(out, "")
			prevBlank = true
			continue
		}
		out = append(out, strings.TrimRight(l, " \t"))
		prevBlank = false
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

// wrapWithIndent wraps plain text into lines that fit within width-firstIndent
// (first line) and width-contIndent (continuation lines), returning unstyled
// lines with no prefix yet.
func wrapPlainLines(text string, contentWidth int) []string {
	if contentWidth < 1 {
		contentWidth = 1
	}
	wrapped := ansi.Wrap(text, contentWidth, "")
	wrapped = ansi.Hardwrap(wrapped, contentWidth, false)
	return strings.Split(wrapped, "\n")
}

// renderUserCompact renders a user prompt with `>` at col 0 and bold text
// starting at col 2, with all wrapped lines aligned at col 2.
func renderQuestionRule(width int) string {
	ruleW := proseWidthFor(width)
	if ruleW > 60 {
		ruleW = 60
	}
	if ruleW <= 0 {
		return ""
	}
	t := theme.CurrentTheme()
	return maybeStripColor(lipgloss.NewStyle().Foreground(t.TextMuted()).Render(styles.Rule(ruleW)))
}

func renderUserCompact(msg string, width int, info ...string) string {
	if width <= 0 {
		return ""
	}
	t := theme.CurrentTheme()
	style := lipgloss.NewStyle().Foreground(t.Secondary())
	contentW := max(1, width-gutterCols)

	srcLines := strings.Split(strings.TrimRight(msg, "\n"), "\n")
	var out []string
	firstEmitted := false
	for _, raw := range srcLines {
		if strings.TrimSpace(raw) == "" {
			if firstEmitted {
				out = append(out, "")
			}
			continue
		}
		for _, wl := range wrapPlainLines(raw, contentW) {
			if !firstEmitted {
				out = append(out, style.Render("> "+wl))
				firstEmitted = true
			} else {
				out = append(out, "  "+style.Render(wl))
			}
		}
	}
	if !firstEmitted {
		out = append(out, style.Render(">"))
	}
	for _, extra := range info {
		for _, el := range strings.Split(strings.TrimRight(extra, "\n"), "\n") {
			if strings.TrimSpace(ansi.Strip(el)) == "" {
				continue
			}
			trimmed := strings.TrimLeft(el, " ")
			if lipgloss.Width(trimmed) > contentW {
				trimmed = ansi.Hardwrap(trimmed, contentW, false)
				for _, sub := range strings.Split(trimmed, "\n") {
					out = append(out, "  "+sub)
				}
			} else {
				out = append(out, "  "+trimmed)
			}
		}
	}
	return collapseBlankLines(strings.Join(out, "\n"))
}

// stepMarker returns the single-column step marker for compact layout:
// U+25CF (filled circle) for tool steps and U+25CB (empty circle) for thoughts
// in interactive terminals, falling back to ASCII (*, x, o) in --plain / NO_COLOR.
func stepMarker(kind string) string {
	ascii := lipgloss.ColorProfile() == termenv.Ascii
	switch kind {
	case "thought":
		if ascii {
			return "o"
		}
		return "○"
	case "fail":
		if ascii {
			return "x"
		}
		return "●"
	default: // "ok", "run"
		if ascii {
			return "*"
		}
		return "●"
	}
}

// isFirstToolTurnInQuestion reports whether allMessages[msgIndex] is the first
// assistant message with tool calls since the most recent user message.
func isFirstToolTurnInQuestion(msgIndex int, allMessages []message.Message) bool {
	for i := msgIndex - 1; i >= 0; i-- {
		if allMessages[i].Role == message.User {
			return true
		}
		if allMessages[i].Role == message.Assistant && len(allMessages[i].ToolCalls()) > 0 {
			return false
		}
	}
	return true
}

// renderThoughtStep renders a single-line summary of model reasoning:
//
//	○ 🦍 Thought for 19s (one short line) — done thinking (hard job...) 💪
func renderThoughtStep(msg message.Message, width int) string {
	if width <= 0 {
		return ""
	}
	thinking := strings.TrimSpace(msg.ReasoningContent().Thinking)
	if thinking == "" {
		return ""
	}
	t := theme.CurrentTheme()
	muted := lipgloss.NewStyle().Foreground(t.TextMuted())
	boldVerb := lipgloss.NewStyle().Bold(true).Foreground(t.Text())
	marker := muted.Render(stepMarker("thought"))

	if !msg.IsFinished() {
		sec := ""
		if msg.CreatedAt > 0 {
			sec = " (" + formatTimestampDiff(msg.CreatedAt, msg.UpdatedAt) + ")"
		}
		line := marker + " " + boldVerb.Render("🦍🦍🦍 thinking") + muted.Render(sec)
		if lipgloss.Width(line) > width {
			return ansi.Truncate(line, width, "...")
		}
		return line
	}

	dur := ""
	if msg.FinishPart().Time > msg.CreatedAt {
		dur = " for " + formatTimestampDiff(msg.CreatedAt, msg.FinishPart().Time)
	}

	summary := firstThoughtSnippet(thinking)
	prefix := marker + " 🦍 " + boldVerb.Render("Thought")
	hardJob := " - done thinking (hard job...) 💪"
	tail := dur
	if summary != "" {
		tail += " (" + summary + ")"
	}
	tail += hardJob

	prefixW := lipgloss.Width(prefix)
	avail := width - prefixW
	if avail <= 0 {
		return ansi.Truncate(prefix, width, "")
	}
	if lipgloss.Width(tail) > avail {
		// Shorten the summary first so duration and "hard job..." stay visible.
		fixed := dur + hardJob
		remForSummary := avail - lipgloss.Width(fixed) - 3 // " ()"
		if summary != "" && remForSummary > 6 {
			tail = dur + " (" + ansi.Truncate(summary, remForSummary, "...") + ")" + hardJob
		} else if lipgloss.Width(fixed) <= avail {
			tail = fixed
		} else {
			tail = ansi.Truncate(tail, avail, "...")
		}
	}
	return prefix + muted.Render(tail)
}

func firstThoughtSnippet(thinking string) string {
	for _, line := range strings.Split(thinking, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "#>* -")
		line = strings.TrimSpace(line)
		if line != "" {
			return strings.Join(strings.Fields(line), " ")
		}
	}
	return ""
}

type stepSpec struct {
	verb     string
	singular string
	plural   string
}

func toolStepSpec(name string) stepSpec {
	switch name {
	case tools.BashToolName:
		return stepSpec{"Ran", "command", "commands"}
	case tools.ViewToolName:
		return stepSpec{"Read", "file", "files"}
	case tools.EditToolName, tools.WriteToolName, tools.PatchToolName, tools.SparseToolName:
		return stepSpec{"Edited", "file", "files"}
	case tools.FindToolName, tools.WebSearchToolName, tools.FetchToolName, "sourcegraph", "glob", "grep", "ls":
		return stepSpec{"Searched", "query", "queries"}
	case agent.AgentToolName:
		return stepSpec{"Delegated", "task", "tasks"}
	case agent.ResearchToolName:
		return stepSpec{"Researched", "topic", "topics"}
	case tools.DiagnosticsToolName:
		return stepSpec{"Checked", "file", "files"}
	default:
		return stepSpec{"Ran", "tool", "tools"}
	}
}

// stepSpecFor is toolStepSpec, except that the files tool is named after what
// it was asked to do: listing a folder is not an edit (plan G4.7).
func stepSpecFor(tc message.ToolCall) stepSpec {
	if tc.Name != tools.FilesToolName {
		return toolStepSpec(tc.Name)
	}
	var p struct{ Action, Pattern string }
	_ = json.Unmarshal([]byte(tc.Input), &p)
	switch strings.ToLower(strings.TrimSpace(p.Action)) {
	case "list":
		if p.Pattern != "" {
			return stepSpec{"Searched", "folder", "folders"}
		}
		return stepSpec{"Listed", "folder", "folders"}
	case "info", "howto":
		return stepSpec{"Read", "file", "files"}
	case "copy", "mirror":
		return stepSpec{"Copied", "item", "items"}
	case "move", "move_files":
		return stepSpec{"Moved", "item", "items"}
	case "rename":
		return stepSpec{"Renamed", "item", "items"}
	case "delete", "purge":
		return stepSpec{"Deleted", "item", "items"}
	case "archive":
		return stepSpec{"Archived", "item", "items"}
	case "attributes":
		return stepSpec{"Changed", "item", "items"}
	}
	return stepSpec{"Ran", "tool", "tools"}
}

func toolStepDetail(tc message.ToolCall) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(tc.Input), &m); err == nil {
		str := func(keys ...string) string {
			for _, k := range keys {
				if v, ok := m[k]; ok {
					if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
						return strings.Join(strings.Fields(s), " ")
					}
				}
			}
			return ""
		}
		switch tc.Name {
		case tools.BashToolName:
			if c := str("command"); c != "" {
				return c
			}
		case tools.ViewToolName, tools.EditToolName, tools.WriteToolName, tools.PatchToolName:
			if p := str("file_path", "path"); p != "" {
				return filepath.Base(p)
			}
		case tools.FindToolName, "glob", "grep", "ls":
			if pat := str("pattern", "query", "path"); pat != "" {
				return pat
			}
		case tools.FilesToolName:
			// The path as given, never the raw request.
			path, pattern, dest := str("path"), str("pattern"), str("dest")
			if pattern != "" {
				path = strings.TrimSpace(pattern + " in " + path)
			}
			if dest != "" {
				path += " to " + dest
			}
			if path == "" {
				path = str("action")
			}
			return path
		case tools.WebSearchToolName:
			if q := str("query"); q != "" {
				return q
			}
		case tools.FetchToolName:
			if u := str("url"); u != "" {
				return u
			}
		}
	}
	if p := strings.TrimSpace(renderToolParams(60, tc)); p != "" {
		return strings.Trim(p, "()")
	}
	return toolName(tc.Name)
}

type stepEntry struct {
	call message.ToolCall
	resp *message.ToolResult
	spec stepSpec
	det  string
}

func canGroupEntries(a, b stepEntry) bool {
	if !a.call.Finished || !b.call.Finished {
		return false
	}
	if a.resp == nil || b.resp == nil {
		return false
	}
	if a.resp.IsError || b.resp.IsError {
		return false
	}
	if a.call.Name == agent.ResearchToolName || b.call.Name == agent.ResearchToolName {
		return false
	}
	return a.spec.verb == b.spec.verb
}

// standsApart reports whether a step group is its own kind of block, a diff or
// an error, and so gets a blank line before and after (plan G4.4). Plain steps
// stay stacked.
func standsApart(group []stepEntry) bool {
	if toolResultFailed(group[0].resp) {
		return true
	}
	for _, e := range group {
		if e.call.Name == tools.EditToolName && e.resp != nil && editDiff(e.resp.Metadata) != "" {
			return true
		}
	}
	return false
}

func editDiff(metadata string) string {
	var meta tools.EditResponseMetadata
	if json.Unmarshal([]byte(metadata), &meta) != nil {
		return ""
	}
	return strings.TrimSpace(meta.Diff)
}

// spaceBlocks joins lines so there is never more than one blank line in a row
// and none at either end.
func spaceBlocks(lines []string) []string {
	var out []string
	for _, l := range lines {
		if strings.TrimSpace(ansi.Strip(l)) == "" && (len(out) == 0 || out[len(out)-1] == "") {
			continue
		}
		if strings.TrimSpace(ansi.Strip(l)) == "" {
			l = ""
		}
		out = append(out, l)
	}
	if n := len(out); n > 0 && out[n-1] == "" {
		out = out[:n-1]
	}
	return out
}

// renderToolSteps renders a slice of tool calls as compact one-line steps,
// grouping consecutive succeeded steps of the same kind, keeping error tails
// and shortened edit diffs, with NO blank lines between steps.
func renderToolSteps(calls []message.ToolCall, allMessages []message.Message, width int) string {
	if len(calls) == 0 || width <= 0 {
		return ""
	}
	entries := make([]stepEntry, 0, len(calls))
	for _, tc := range calls {
		entries = append(entries, stepEntry{
			call: tc,
			resp: findToolResponse(tc.ID, allMessages),
			spec: stepSpecFor(tc),
			det:  toolStepDetail(tc),
		})
	}

	var lines []string
	for i := 0; i < len(entries); {
		j := i + 1
		for j < len(entries) && canGroupEntries(entries[i], entries[j]) {
			j++
		}
		group := entries[i:j]
		if standsApart(group) {
			lines = append(append(append(lines, ""), renderStepGroup(group, width)...), "")
		} else {
			lines = append(lines, renderStepGroup(group, width)...)
		}
		i = j
	}
	return maybeStripColor(strings.Join(spaceBlocks(lines), "\n"))
}

// toolResultFailed reports whether a tool result represents a failure: either
// IsError is set, or a shell command wrote an unhandled PowerShell / shell
// error (e.g. non-terminating PermissionDenied / UnauthorizedAccessException
// where PowerShell still exited with code 0).
func toolResultFailed(resp *message.ToolResult) bool {
	if resp == nil {
		return false
	}
	if resp.IsError {
		return true
	}
	out := resp.Content
	return strings.Contains(out, "FullyQualifiedErrorId :") ||
		strings.Contains(out, "UnauthorizedAccessException") ||
		strings.Contains(out, "PermissionDenied:")
}

func renderStepGroup(group []stepEntry, width int) []string {
	t := theme.CurrentTheme()
	muted := lipgloss.NewStyle().Foreground(t.TextMuted())
	first := group[0]

	// Failed step: never grouped, always shows last lines of error indented 4 cols.
	if toolResultFailed(first.resp) {
		errStyle := lipgloss.NewStyle().Foreground(t.Error())
		errBold := errStyle.Bold(true)
		verbBold := lipgloss.NewStyle().Bold(true).Foreground(t.Warning())

		head := errBold.Render(stepMarker("fail")) + " " + verbBold.Render(first.spec.verb)
		suffix := " " + errBold.Render("failed")
		det := ""
		if first.det != "" {
			avail := width - lipgloss.Width(head) - lipgloss.Width(suffix) - 3 // " ()"
			if avail > 4 {
				d := first.det
				if lipgloss.Width(d) > avail {
					d = ansi.Truncate(d, avail, "...")
				}
				det = " " + muted.Render("("+d+")")
			}
		}
		out := []string{head + det + suffix}
		for _, el := range errorTailLines(first.resp.Content, max(8, width-4), maxErrorTailLines) {
			out = append(out, "    "+errStyle.Render(el))
		}
		return out
	}

	// Still running or waiting for response.
	if !first.call.Finished || first.resp == nil {
		runMarker := lipgloss.NewStyle().Foreground(t.Warning()).Render(stepMarker("run"))
		verbBold := lipgloss.NewStyle().Bold(true).Foreground(t.TextMuted())
		head := runMarker + " " + verbBold.Render(first.spec.verb)
		det := ""
		if first.det != "" {
			avail := width - lipgloss.Width(head) - 7 // " (...) ..."
			if avail > 4 {
				d := first.det
				if lipgloss.Width(d) > avail {
					d = ansi.Truncate(d, avail, "...")
				}
				det = " " + muted.Render("("+d+") ...")
			}
		}
		return []string{head + det}
	}

	// Succeeded step or group of consecutive same-verb steps.
	markerStyle := lipgloss.NewStyle().Foreground(t.Success())
	verbStyle := lipgloss.NewStyle().Bold(true).Foreground(toolAccentColor(first.call.Name, t))

	verbText := first.spec.verb
	if len(group) > 1 {
		verbText = fmt.Sprintf("%s %d %s", first.spec.verb, len(group), first.spec.plural)
	}
	head := markerStyle.Render(stepMarker("ok")) + " " + verbStyle.Render(verbText)

	details := formatGroupDetails(group)
	if details != "" {
		avail := width - lipgloss.Width(head) - 3 // " ()"
		if avail > 4 {
			if lipgloss.Width(details) > avail {
				details = ansi.Truncate(details, avail, "...")
			}
			head += " " + muted.Render("("+details+")")
		}
	}
	out := []string{head}

	// Research keeps its full report with the red TOTAL cost line.
	if first.call.Name == agent.ResearchToolName && first.resp != nil {
		rendered := renderToolResponseBody(first.call, *first.resp, max(10, width-gutterCols))
		for _, rl := range strings.Split(strings.TrimRight(rendered, "\n"), "\n") {
			if strings.TrimSpace(ansi.Strip(rl)) == "" {
				continue
			}
			out = append(out, "  "+rl)
		}
		return out
	}

	// Edits keep their shortened diff, indented 4 columns.
	for _, e := range group {
		if e.call.Name == tools.EditToolName && e.resp != nil && e.resp.Metadata != "" {
			var meta tools.EditResponseMetadata
			if json.Unmarshal([]byte(e.resp.Metadata), &meta) == nil && strings.TrimSpace(meta.Diff) != "" {
				out = append(out, renderShortEditDiff(meta.Diff, max(10, width-4))...)
			}
		}
	}
	return out
}

func formatGroupDetails(group []stepEntry) string {
	var shown []string
	seen := map[string]bool{}
	extra := 0
	for _, e := range group {
		d := strings.TrimSpace(e.det)
		if d == "" {
			continue
		}
		if len(shown) < 2 {
			if !seen[d] {
				shown = append(shown, d)
				seen[d] = true
			} else {
				extra++
			}
		} else {
			extra++
		}
	}
	if extra > 0 {
		shown = append(shown, fmt.Sprintf("+%d", extra))
	}
	return strings.Join(shown, ", ")
}

func errorTailLines(content string, maxW, maxLines int) []string {
	raw := strings.Split(strings.TrimSpace(content), "\n")
	var nonEmpty []string
	for _, l := range raw {
		l = strings.TrimRight(l, " \r\t")
		if strings.TrimSpace(l) != "" {
			nonEmpty = append(nonEmpty, l)
		}
	}
	if len(nonEmpty) > maxLines {
		nonEmpty = nonEmpty[len(nonEmpty)-maxLines:]
	}
	var out []string
	for _, l := range nonEmpty {
		out = append(out, wrapPlainLines(l, maxW)...)
	}
	if len(out) > maxLines*2 {
		out = out[len(out)-maxLines*2:]
	}
	return out
}

func renderShortEditDiff(rawDiff string, maxW int) []string {
	t := theme.CurrentTheme()
	muted := lipgloss.NewStyle().Foreground(t.TextMuted())
	diffLines := strings.Split(strings.TrimRight(rawDiff, "\n"), "\n")
	total := len(diffLines)
	clipped := rawDiff
	hidden := 0
	if total > maxEditDiffLines {
		clipped = strings.Join(diffLines[:maxEditDiffLines], "\n")
		hidden = total - maxEditDiffLines
	}
	formatted, err := diff.FormatDiff(clipped, diff.WithTotalWidth(maxW))
	if err != nil || strings.TrimSpace(formatted) == "" {
		formatted = clipped
	}
	var out []string
	for _, l := range strings.Split(strings.TrimRight(formatted, "\n"), "\n") {
		// Blank context lines are part of the code, so they stay.
		out = append(out, "    "+ansi.Truncate(l, maxW, "..."))
	}
	for i := range out {
		if strings.TrimSpace(ansi.Strip(out[i])) == "" {
			out[i] = ""
		}
	}
	out = spaceBlocks(out)
	if hidden > 0 {
		out = append(out, "    "+muted.Render(fmt.Sprintf("... +%d more lines (/expand to view)", hidden)))
	}
	return out
}

var (
	reNumberedItem = regexp.MustCompile(`^\s*\d+\.\s+`)
	reBulletItem   = regexp.MustCompile(`^(\s*)([-*+]|\d+\.)(\s+)`)
	reTableLine    = regexp.MustCompile(`^\s*\|.*\|\s*$`)
)

// preprocessMarkdownForLayout fixes the spacing fault noted in the reference
// screenshots: when a numbered item has nested bullets and is immediately
// followed by the next numbered item, insert a blank line between them so the
// next numbered point does not sit directly under the previous point's last
// bullet.
func preprocessMarkdownForLayout(md string) string {
	lines := strings.Split(md, "\n")
	out := make([]string, 0, len(lines)+4)
	inFence := false
	sawNestedBullet := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			sawNestedBullet = false
			out = append(out, line)
			continue
		}
		if !inFence {
			if trimmed == "" {
				sawNestedBullet = false
			} else if reNumberedItem.MatchString(line) && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				if sawNestedBullet && i > 0 && strings.TrimSpace(lines[i-1]) != "" {
					out = append(out, "")
				}
				sawNestedBullet = false
			} else if strings.HasPrefix(line, "  ") && (strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ")) {
				sawNestedBullet = true
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

type mdSegment struct {
	text string
	wide bool // fenced code block or table: may use full terminal width
}

func splitMarkdownSegments(md string) []mdSegment {
	lines := strings.Split(md, "\n")
	var segs []mdSegment
	var cur []string
	curWide := false
	inFence := false
	fenceChar := ""

	flush := func() {
		if len(cur) == 0 {
			return
		}
		text := strings.Join(cur, "\n")
		if strings.TrimSpace(text) != "" {
			segs = append(segs, mdSegment{text: text, wide: curWide})
		}
		cur = nil
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inFence && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			flush()
			inFence = true
			fenceChar = trimmed[:3]
			curWide = true
			cur = append(cur, line)
			continue
		}
		if inFence {
			cur = append(cur, line)
			if strings.HasPrefix(trimmed, fenceChar) {
				flush()
				inFence = false
				curWide = false
			}
			continue
		}
		isTable := reTableLine.MatchString(line)
		if isTable != curWide && len(cur) > 0 {
			flush()
		}
		curWide = isTable
		cur = append(cur, line)
	}
	flush()
	return segs
}

// fixRenderedListAndOrphans repairs two glamour wrapping faults:
//  1. A wrapped bullet/numbered list line that starts under the bullet instead
//     of under the item's text.
//  2. A loose ".." or "..." at column 0 where a long inline code span wrapped.
// leadingMarkerAfterBullet inspects text immediately after a bullet prefix
// (e.g. "- "). If it starts with a symbol/emoji marker (such as ✅, 🟢, ☐, ✓)
// followed by at least one space, it returns the marker string, its display
// width (1 or 2), and the byte length of marker+spaces in the stripped string.
func leadingMarkerAfterBullet(rest string) (marker string, markerW int, consumeBytes int) {
	if rest == "" {
		return "", 0, 0
	}
	r, sz := utf8.DecodeRuneInString(rest)
	if r == utf8.RuneError || !unicode.IsSymbol(r) {
		return "", 0, 0
	}
	end := sz
	// Consume optional variation selector (U+FE0F) so emoji stays intact.
	if end < len(rest) {
		nr, nsz := utf8.DecodeRuneInString(rest[end:])
		if nr == '\uFE0F' {
			end += nsz
		}
	}
	if end >= len(rest) || rest[end] != ' ' {
		return "", 0, 0
	}
	spEnd := end
	for spEnd < len(rest) && rest[spEnd] == ' ' {
		spEnd++
	}
	marker = rest[:end]
	return marker, lipgloss.Width(marker), spEnd
}

var (
	reCheckItem = regexp.MustCompile(`^\s*(?:[-*+]|\d+\.)\s+([✓✔√✗✘])`)
	reSGR       = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

// colorCheckMark paints the check mark that starts a list item green, or red for
// a cross (plan row B3.2). The colour set before it is set again after it, so the
// rest of the item keeps its own.
func colorCheckMark(line string) string {
	m := reCheckItem.FindStringSubmatch(ansi.Strip(line))
	if m == nil {
		return line
	}
	mark := m[1]
	idx := strings.Index(line, mark)
	if idx < 0 {
		return line
	}
	t := theme.CurrentTheme()
	color := t.Success()
	if mark == "✗" || mark == "✘" {
		color = t.Error()
	}
	before := ""
	if all := reSGR.FindAllString(line[:idx], -1); len(all) > 0 {
		before = all[len(all)-1]
	}
	return line[:idx] + lipgloss.NewStyle().Foreground(color).Render(mark) + before + line[idx+len(mark):]
}

// padSingleWidthMarker inserts one extra space right after a 1-column symbol
// marker in a raw (possibly ANSI-styled) bullet line so its text aligns with
// sibling 2-column emoji bullets (e.g. "☐  Paza" aligns with "✅ Micul").
func padSingleWidthMarker(raw string, marker string) string {
	idx := strings.Index(raw, marker+" ")
	if idx < 0 {
		return raw
	}
	cut := idx + len(marker)
	return raw[:cut] + " " + raw[cut:]
}

func fixRenderedListAndOrphans(rendered string, maxW int) string {
	lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")

	// Pre-scan contiguous bullet blocks to see whether any sibling uses a
	// 2-column symbol/emoji marker so 1-column markers (like ☐ or ✓) pad to
	// match their text column.
	needsPad := make([]bool, len(lines))
	blockStart := -1
	blockHasWide := false
	blockHasNarrow := false
	flushBlock := func(end int) {
		if blockStart >= 0 && blockHasWide && blockHasNarrow {
			for j := blockStart; j < end; j++ {
				stripped := ansi.Strip(lines[j])
				if m := reBulletItem.FindStringSubmatchIndex(stripped); m != nil {
					if _, mw, _ := leadingMarkerAfterBullet(stripped[m[1]:]); mw == 1 {
						needsPad[j] = true
					}
				}
			}
		}
		blockStart = -1
		blockHasWide = false
		blockHasNarrow = false
	}
	for i, raw := range lines {
		stripped := ansi.Strip(raw)
		if strings.TrimSpace(stripped) == "" {
			flushBlock(i)
			continue
		}
		if m := reBulletItem.FindStringSubmatchIndex(stripped); m != nil {
			if blockStart < 0 {
				blockStart = i
			}
			_, mw, _ := leadingMarkerAfterBullet(stripped[m[1]:])
			if mw == 2 {
				blockHasWide = true
			} else if mw == 1 {
				blockHasNarrow = true
			}
		}
	}
	flushBlock(len(lines))

	out := make([]string, 0, len(lines))
	activeListIndent := 0
	sawNestedBullet := false
	for i, raw := range lines {
		stripped := ansi.Strip(raw)
		trimmed := strings.TrimSpace(stripped)
		if trimmed == "" {
			activeListIndent = 0
			sawNestedBullet = false
			out = append(out, "")
			continue
		}
		// Drop or re-indent stray ".." / "..." orphan lines at col 0.
		if (trimmed == ".." || trimmed == "...") && len(out) > 0 && out[len(out)-1] != "" {
			if activeListIndent > 0 && !strings.HasPrefix(stripped, strings.Repeat(" ", activeListIndent)) {
				raw = strings.Repeat(" ", activeListIndent) + strings.TrimLeft(raw, " ")
			}
		}
		// Insert a blank line before a numbered item that immediately follows
		// bullets of the previous numbered item.
		if reNumberedItem.MatchString(stripped) {
			if sawNestedBullet && len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			sawNestedBullet = false
		}
		if m := reBulletItem.FindStringSubmatchIndex(stripped); m != nil {
			prefixW := lipgloss.Width(stripped[:m[1]])
			marker, mw, consume := leadingMarkerAfterBullet(stripped[m[1]:])
			if needsPad[i] && mw == 1 {
				raw = padSingleWidthMarker(raw, marker)
				stripped = ansi.Strip(raw)
				_, mw, consume = leadingMarkerAfterBullet(stripped[m[1]:])
			}
			if mw > 0 && consume > 0 {
				activeListIndent = prefixW + lipgloss.Width(stripped[m[1]:m[1]+consume])
			} else {
				activeListIndent = prefixW
			}
			if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
				sawNestedBullet = true
			}
			out = append(out, raw)
			continue
		}
		// Continuation line inside a list item: ensure it is indented at least
		// to activeListIndent so wrapped text aligns under the item's text.
		if activeListIndent > 0 {
			leadSpaces := len(stripped) - len(strings.TrimLeft(stripped, " "))
			if leadSpaces < activeListIndent {
				pad := strings.Repeat(" ", activeListIndent-leadSpaces)
				candidate := pad + raw
				if lipgloss.Width(candidate) <= maxW {
					raw = candidate
				} else {
					// Re-wrap with the proper hanging indent.
					innerW := max(8, maxW-activeListIndent)
					wrapped := ansi.Hardwrap(ansi.Wrap(strings.TrimLeft(raw, " "), innerW, ""), innerW, false)
					for _, wl := range strings.Split(wrapped, "\n") {
						out = append(out, strings.Repeat(" ", activeListIndent)+wl)
					}
					continue
				}
			}
		}
		out = append(out, raw)
	}
	return strings.Join(out, "\n")
}

// renderAnswerCompact renders an assistant prose answer indented 2 columns from
// the left edge, prose capped at ~100 columns, code/tables allowed full width,
// with clean spacing and no double blank lines.
func renderAnswerCompact(md string, width int, info ...string) string {
	if width <= 0 {
		return ""
	}
	proseW := proseWidthFor(width)
	fullContentW := max(1, width-gutterCols)

	pre := preprocessMarkdownForLayout(md)
	segs := splitMarkdownSegments(pre)

	var renderedParts []string
	for _, seg := range segs {
		segW := proseW
		if seg.wide {
			segW = fullContentW
			if tbl, ok := renderMarkdownTable(seg.text, segW); ok {
				renderedParts = append(renderedParts, tbl)
				continue
			}
		}
		var r string
		if inner, ok := blockQuoteInner(seg.text); ok && !seg.wide {
			r = renderQuoteWithBars(inner, segW)
		} else {
			r = toMarkdown(seg.text, false, segW)
		}
		r = strings.Trim(r, "\n")
		if !seg.wide {
			r = fixRenderedListAndOrphans(r, segW)
		}
		if strings.TrimSpace(ansi.Strip(r)) != "" {
			renderedParts = append(renderedParts, r)
		}
	}

	joined := strings.Join(renderedParts, "\n\n")
	var out []string
	for _, line := range strings.Split(joined, "\n") {
		line = colorCheckMark(line)
		if strings.TrimSpace(ansi.Strip(line)) == "" {
			out = append(out, "")
			continue
		}
		if lipgloss.Width(line) > fullContentW {
			if wrapped, ok := rewrapQuoteLine(line, fullContentW); ok {
				for _, hl := range wrapped {
					out = append(out, "  "+hl)
				}
				continue
			}
			hard := ansi.Hardwrap(line, fullContentW, false)
			for _, hl := range strings.Split(hard, "\n") {
				out = append(out, "  "+hl)
			}
		} else {
			out = append(out, "  "+line)
		}
	}

	if len(info) > 0 {
		for _, extra := range info {
			for _, el := range strings.Split(strings.TrimRight(extra, "\n"), "\n") {
				if strings.TrimSpace(ansi.Strip(el)) == "" {
					continue
				}
				trimmed := strings.TrimLeft(el, " ")
				if lipgloss.Width(trimmed) > fullContentW {
					for _, sub := range strings.Split(ansi.Hardwrap(trimmed, fullContentW, false), "\n") {
						out = append(out, "  "+sub)
					}
				} else {
					out = append(out, "  "+trimmed)
				}
			}
		}
	}

	return maybeStripColor(collapseBlankLines(strings.Join(out, "\n")))
}

// RenderExpandedStep returns the full untruncated output of the Nth-from-last
// finished tool call or reasoning block in msgs (1 = most recent).
func RenderExpandedStep(msgs []message.Message, nFromEnd int, width int) (string, bool) {
	if nFromEnd <= 0 {
		nFromEnd = 1
	}
	if width <= 0 {
		width = 80
	}
	type expandable struct {
		title string
		body  string
	}
	var items []expandable
	for _, msg := range msgs {
		if msg.Role != message.Assistant {
			continue
		}
		if th := strings.TrimSpace(msg.ReasoningContent().Thinking); th != "" {
			items = append(items, expandable{
				title: "o Thought (full)",
				body:  th,
			})
		}
		for _, tc := range msg.ToolCalls() {
			spec := stepSpecFor(tc)
			det := toolStepDetail(tc)
			resp := findToolResponse(tc.ID, msgs)
			body := "(waiting for response)"
			if resp != nil {
				body = resp.Content
				if tc.Name == tools.EditToolName && resp.Metadata != "" {
					var meta tools.EditResponseMetadata
					if json.Unmarshal([]byte(resp.Metadata), &meta) == nil && strings.TrimSpace(meta.Diff) != "" {
						body = meta.Diff
					}
				}
			}
			items = append(items, expandable{
				title: fmt.Sprintf("* %s (%s): full output", spec.verb, det),
				body:  body,
			})
		}
	}
	if len(items) == 0 {
		return "", false
	}
	idx := len(items) - nFromEnd
	if idx < 0 {
		idx = 0
	}
	chosen := items[idx]
	contentW := max(10, width-gutterCols)
	t := theme.CurrentTheme()
	head := lipgloss.NewStyle().Bold(true).Foreground(t.Accent()).Render(chosen.title)
	var out []string
	out = append(out, ansi.Truncate(head, width, "..."))
	for _, line := range strings.Split(strings.TrimRight(chosen.body, "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			out = append(out, "")
			continue
		}
		for _, wl := range wrapPlainLines(line, contentW) {
			out = append(out, "  "+wl)
		}
	}
	return collapseBlankLines(strings.Join(out, "\n")), true
}

// RenderAllStepDetails renders all thoughts, full commands, tool outputs, and
// errors across msgs for the Ctrl+G step details overlay.
func RenderAllStepDetails(msgs []message.Message, width int) (string, bool) {
	if width <= 0 {
		width = 80
	}
	type detailItem struct {
		title   string
		body    string
		isError bool
	}
	var items []detailItem
	for _, msg := range msgs {
		if msg.Role != message.Assistant {
			continue
		}
		if th := strings.TrimSpace(msg.ReasoningContent().Thinking); th != "" {
			items = append(items, detailItem{
				title: "Thought",
				body:  th,
			})
		}
		for _, tc := range msg.ToolCalls() {
			spec := stepSpecFor(tc)
			det := toolStepDetail(tc)
			resp := findToolResponse(tc.ID, msgs)
			body := "(waiting for response)"
			isErr := false
			if resp != nil {
				body = resp.Content
				isErr = toolResultFailed(resp)
				if tc.Name == tools.EditToolName && resp.Metadata != "" {
					var meta tools.EditResponseMetadata
					if json.Unmarshal([]byte(resp.Metadata), &meta) == nil && strings.TrimSpace(meta.Diff) != "" {
						body = meta.Diff
					}
				}
			}
			title := fmt.Sprintf("%s (%s)", spec.verb, det)
			if isErr {
				title += " [ERROR]"
			}
			items = append(items, detailItem{
				title:   title,
				body:    body,
				isError: isErr,
			})
		}
	}
	if len(items) == 0 {
		return "", false
	}
	contentW := max(10, width-4)
	t := theme.CurrentTheme()
	var out []string
	for idx, it := range items {
		headStyle := lipgloss.NewStyle().Bold(true).Foreground(t.Accent())
		if it.isError {
			headStyle = lipgloss.NewStyle().Bold(true).Foreground(t.Error())
		}
		out = append(out, ansi.Truncate(headStyle.Render(fmt.Sprintf("%d. %s", idx+1, it.title)), width, "..."))
		for _, line := range strings.Split(strings.TrimRight(it.body, "\n"), "\n") {
			if strings.TrimSpace(line) == "" {
				out = append(out, "")
				continue
			}
			for _, wl := range wrapPlainLines(line, contentW) {
				out = append(out, "  "+wl)
			}
		}
		if idx < len(items)-1 {
			out = append(out, "")
		}
	}
	return collapseBlankLines(strings.Join(out, "\n")), true
}

// renderMarkdownTable renders a pipe-delimited markdown table with columns
// sized to their content (never stretched across the whole window, and never
// cutting a header while there is room). Returns ("", false) if mdTable is not
// a markdown pipe table.
func renderMarkdownTable(mdTable string, maxWidth int) (string, bool) {
	lines := strings.Split(strings.TrimSpace(mdTable), "\n")
	if len(lines) < 2 {
		return "", false
	}
	parseRow := func(line string) ([]string, bool) {
		s := strings.TrimSpace(line)
		if !strings.Contains(s, "|") {
			return nil, false
		}
		s = strings.TrimPrefix(s, "|")
		s = strings.TrimSuffix(s, "|")
		raw := strings.Split(s, "|")
		cells := make([]string, len(raw))
		for i, c := range raw {
			cells[i] = strings.TrimSpace(c)
		}
		return cells, true
	}
	headers, ok := parseRow(lines[0])
	if !ok || len(headers) == 0 {
		return "", false
	}
	sepCells, ok := parseRow(lines[1])
	if !ok || len(sepCells) == 0 {
		return "", false
	}
	rightAlign := make([]bool, len(headers))
	for i, sc := range sepCells {
		trimmed := strings.Trim(sc, ":- ")
		if trimmed != "" || !strings.Contains(sc, "-") {
			return "", false
		}
		if i < len(rightAlign) && strings.HasSuffix(sc, ":") && !strings.HasPrefix(sc, ":") {
			rightAlign[i] = true
		}
	}

	rows := make([][]string, 0, len(lines)-2)
	for _, l := range lines[2:] {
		if strings.TrimSpace(l) == "" {
			continue
		}
		cells, ok := parseRow(l)
		if !ok {
			return "", false
		}
		for len(cells) < len(headers) {
			cells = append(cells, "")
		}
		rows = append(rows, cells[:len(headers)])
	}

	ncols := len(headers)
	colW := make([]int, ncols)
	hdrW := make([]int, ncols)
	for i, h := range headers {
		w := lipgloss.Width(h)
		colW[i] = w
		hdrW[i] = w
	}
	for _, r := range rows {
		for i, c := range r {
			if w := lipgloss.Width(c); w > colW[i] {
				colW[i] = w
			}
		}
	}

	// Overhead per separator between columns is 3 (" | ").
	sepOverhead := (ncols - 1) * 3
	totalW := sepOverhead
	for _, w := range colW {
		totalW += w
	}
	// Shrink widest columns first only when the table does not fit; keep headers
	// uncut while any column has room above its header width.
	for totalW > maxWidth && maxWidth > 0 {
		best := -1
		for i := 0; i < ncols; i++ {
			if colW[i] > hdrW[i] && (best == -1 || colW[i] > colW[best]) {
				best = i
			}
		}
		if best == -1 {
			for i := 0; i < ncols; i++ {
				if colW[i] > 3 && (best == -1 || colW[i] > colW[best]) {
					best = i
				}
			}
		}
		if best == -1 {
			break
		}
		colW[best]--
		totalW--
	}

	// Spread over the width (owner 2026-12-13, wanted/10.png): the spare room is
	// shared out between the columns, so the table is as wide as the window.
	if extra := maxWidth - totalW; maxWidth > 0 && extra > 0 {
		for i := 0; i < ncols; i++ {
			colW[i] += extra / ncols
		}
		for i := 0; i < extra%ncols; i++ {
			colW[ncols-1-i]++
		}
	}

	t := theme.CurrentTheme()
	hdrStyle := lipgloss.NewStyle().Foreground(t.Text()) // not bold (wanted/10.png)
	cellStyle := lipgloss.NewStyle().Foreground(t.MarkdownText())
	borderStyle := lipgloss.NewStyle().Foreground(t.TextMuted())

	padCell := func(s string, w int, right bool) string {
		if lipgloss.Width(s) > w {
			s = ansi.Truncate(s, w, "...")
		}
		pad := w - lipgloss.Width(s)
		if pad < 0 {
			pad = 0
		}
		if right {
			return strings.Repeat(" ", pad) + s
		}
		return s + strings.Repeat(" ", pad)
	}

	var out []string
	// Header line
	hParts := make([]string, ncols)
	for i, h := range headers {
		hParts[i] = hdrStyle.Render(padCell(h, colW[i], rightAlign[i]))
	}
	out = append(out, strings.Join(hParts, borderStyle.Render(" | ")))

	// Separator line
	sParts := make([]string, ncols)
	for i := 0; i < ncols; i++ {
		sParts[i] = strings.Repeat("-", colW[i])
	}
	out = append(out, borderStyle.Render(strings.Join(sParts, "-+-")))

	// Data rows
	for _, r := range rows {
		rParts := make([]string, ncols)
		for i, c := range r {
			rParts[i] = cellStyle.Render(padCell(c, colW[i], rightAlign[i]))
		}
		out = append(out, strings.Join(rParts, borderStyle.Render(" | ")))
	}

	return strings.Join(out, "\n"), true
}

// rewrapQuoteLine splits a too-wide block quote line so that every piece keeps
// the quote bar (plan row B3.2). ok is false when line is not a quote line.
func rewrapQuoteLine(line string, w int) ([]string, bool) {
	plain := ansi.Strip(line)
	lead := len(plain) - len(strings.TrimLeft(plain, " "))
	if !strings.HasPrefix(plain[lead:], styles.VLine+" ") {
		return nil, false
	}
	pw := lead + lipgloss.Width(styles.VLine+" ")
	if w-pw < 8 {
		return nil, false
	}
	prefix := ansi.Cut(line, 0, pw)
	body := ansi.Cut(line, pw, lipgloss.Width(line))
	wrapped := ansi.Hardwrap(ansi.Wrap(body, w-pw, ""), w-pw, false)
	var res []string
	for _, wl := range strings.Split(wrapped, "\n") {
		if strings.TrimSpace(ansi.Strip(wl)) == "" {
			continue
		}
		res = append(res, prefix+wl)
	}
	return res, len(res) > 0
}

// blockQuoteInner returns the text of a markdown block quote with its ">"
// markers removed; ok is false unless every non-blank line starts with ">".
func blockQuoteInner(md string) (string, bool) {
	var out []string
	seen := false
	for _, l := range strings.Split(strings.TrimSpace(md), "\n") {
		t := strings.TrimLeft(l, " ")
		if strings.TrimSpace(t) == "" {
			out = append(out, "")
			continue
		}
		if !strings.HasPrefix(t, ">") {
			return "", false
		}
		t = strings.TrimPrefix(t, ">")
		out = append(out, strings.TrimPrefix(t, " "))
		seen = true
	}
	return strings.Join(out, "\n"), seen
}

// renderQuoteWithBars renders the text of a block quote and puts the quote bar
// on every line, wrapped or not (plan row B3.2, wanted/10.png).
func renderQuoteWithBars(inner string, w int) string {
	bar := lipgloss.NewStyle().Foreground(theme.CurrentTheme().TextMuted()).Render(styles.VLine + " ")
	barW := lipgloss.Width(styles.VLine + " ")
	body := strings.Trim(toMarkdown(inner, false, max(8, w-barW)), "\n")
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if strings.TrimSpace(ansi.Strip(l)) == "" {
			out = append(out, bar)
			continue
		}
		l = strings.TrimRight(l, " ")
		if lipgloss.Width(l) > w-barW {
			for _, wl := range strings.Split(ansi.Hardwrap(l, w-barW, false), "\n") {
				out = append(out, bar+wl)
			}
			continue
		}
		out = append(out, bar+l)
	}
	return strings.Join(out, "\n")
}
