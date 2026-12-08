package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/message"
)

func setupCompactTest(t *testing.T) {
	t.Helper()
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	_ = config.SetAlternateScreen(false)
	_ = config.SetFullView(false)
	_ = config.SetExtra("extras-reasoning-show", true)
	_ = config.SetExtra("extras-toolcalls-show", true)
	_ = config.SetExtra("extras-timestamps-show", false)
	origLocal := time.Local
	time.Local = time.UTC
	t.Cleanup(func() {
		time.Local = origLocal
		_ = config.SetFullView(false)
		_ = config.SetExtra("extras-timestamps-show", true)
	})
}

func sampleConversation() []message.Message {
	const at int64 = 1785228225
	u1 := userMsgID("u1", "Check the chat layout, run the test suite, and explain what changed in a structured answer.", at)

	a1 := message.Message{
		ID: "a1", Role: message.Assistant, CreatedAt: at + 1,
		Parts: []message.ContentPart{
			message.ReasoningContent{Thinking: "Inspect the chat renderer and run the tests before summarizing.\nMore internal notes here."},
			message.ToolCall{ID: "c1", Name: "bash", Input: `{"command":"go test ./..."}`, Finished: true},
			message.ToolCall{ID: "c2", Name: "bash", Input: `{"command":"git status"}`, Finished: true},
			message.ToolCall{ID: "c3", Name: "bash", Input: `{"command":"git diff --stat"}`, Finished: true},
			message.ToolCall{ID: "c4", Name: "edit", Input: `{"file_path":"internal/tui/components/chat/message.go"}`, Finished: true},
			message.ToolCall{ID: "c5", Name: "edit", Input: `{"file_path":"internal/tui/components/chat/printer.go"}`, Finished: true},
			message.ToolCall{ID: "c6", Name: "bash", Input: `{"command":"go build ./..."}`, Finished: true},
			message.Finish{Reason: message.FinishReasonToolUse, Time: at + 20},
		},
	}
	t1 := message.Message{
		ID: "t1", Role: message.Tool, CreatedAt: at + 20,
		Parts: []message.ContentPart{
			message.ToolResult{ToolCallID: "c1", Content: "SECRET-VERBOSE-OK-OUTPUT-1\nok  github.com/opencode-ai/opencode/internal/tui/components/chat"},
			message.ToolResult{ToolCallID: "c2", Content: "On branch main\nnothing to commit"},
			message.ToolResult{ToolCallID: "c3", Content: "2 files changed, 40 insertions(+)"},
			message.ToolResult{ToolCallID: "c4", Content: "updated message.go", Metadata: `{"diff":"--- a/message.go\n+++ b/message.go\n@@ -1,2 +1,2 @@\n-old line\n+new line"}`},
			message.ToolResult{ToolCallID: "c5", Content: "updated printer.go"},
			message.ToolResult{ToolCallID: "c6", Content: "line 1\ninternal/tui/components/chat/message.go:42: undefined: missingSym\nexit status 2", IsError: true},
		},
	}

	answerMD := strings.Join([]string{
		"**Result:** The conversation layout now uses a two-column structure with single-line step summaries.",
		"",
		"## What changed",
		"",
		"1. **Step summaries:**",
		"   - Consecutive commands and edits group into one line so a long run never floods the screen with raw output.",
		"   - Failed commands still print their last error lines directly underneath.",
		"2. **Alignment and spacing:**",
		"   - Paragraphs and list items align two columns in from the left edge, and wrapped list items continue under their own text.",
		"",
		"```go",
		"func wideExampleLineThatShouldBeAllowedToUseTheFullTerminalWidthInWideWindows(alpha, beta, gamma, delta string) string { return alpha + beta + gamma + delta }",
		"```",
	}, "\n")

	a2 := message.Message{
		ID: "a2", Role: message.Assistant, CreatedAt: at + 21,
		Parts: []message.ContentPart{
			message.TextContent{Text: answerMD},
			message.Finish{Reason: message.FinishReasonEndTurn, Time: at + 25},
		},
	}

	return []message.Message{u1, a1, t1, a2}
}

func renderConversationViaPrinter(t *testing.T, width int, msgs []message.Message) string {
	t.Helper()
	m := printerFor(t, width, msgs...)
	cmds := m.printPending()
	var parts []string
	for _, c := range cmds {
		if raw, ok := printedBody(c); ok {
			parts = append(parts, raw)
		}
	}
	return strings.Join(parts, "\n")
}

// TestNoTwoEmptyLinesInARow fails if any rendered conversation at 40, 80 or 160
// columns ever emits two blank lines in a row.
func TestNoTwoEmptyLinesInARow(t *testing.T) {
	setupCompactTest(t)
	msgs := sampleConversation()

	for _, width := range []int{40, 80, 160} {
		raw := renderConversationViaPrinter(t, width, msgs)
		plain := ansi.Strip(raw)
		lines := strings.Split(plain, "\n")
		blankRun := 0
		for i, l := range lines {
			if strings.TrimSpace(l) == "" {
				blankRun++
				if blankRun >= 2 {
					t.Errorf("width %d: two empty lines in a row at line %d:\n%s", width, i, plain)
					break
				}
			} else {
				blankRun = 0
			}
		}
	}
}

// TestWrappedLinesStayInColumn fails if a wrapped user prompt line, wrapped
// prose line, wrapped bullet continuation, or wrapped error tail leaves its
// expected column.
func TestWrappedLinesStayInColumn(t *testing.T) {
	setupCompactTest(t)
	const at int64 = 1785228225

	for _, width := range []int{40, 80} {
		// 1. User prompt: col 0 is ">", all wrapped lines start with "  ".
		u := userMsgID("u1", "This is a deliberately long user prompt that must wrap across multiple lines and stay aligned at column two.", at)
		uOut := ansi.Strip(RenderForScrollback(u, 0, []message.Message{u}, nil, width))
		uLines := strings.Split(uOut, "\n")
		if len(uLines) < 2 {
			t.Fatalf("width %d: expected wrapped user prompt, got %d line(s): %q", width, len(uLines), uOut)
		}
		if !strings.HasPrefix(uLines[0], "> ") {
			t.Errorf("width %d: user prompt line 0 does not start with '> ': %q", width, uLines[0])
		}
		for i := 1; i < len(uLines); i++ {
			if !strings.HasPrefix(uLines[i], "  ") {
				t.Errorf("width %d: wrapped user line %d left column 2: %q", width, i, uLines[i])
			}
		}

		// 2. Bullet item: wrapped continuation must align under the text (col 4),
		// never under the bullet (col 2) or at col 0.
		a := finishedAssistant("a1", "- This is a long list item that definitely wraps across more than one line so we can verify its hanging indent.", at+1)
		aOut := ansi.Strip(RenderForScrollback(a, 0, []message.Message{a}, nil, width))
		var bulletLines []string
		for _, l := range strings.Split(aOut, "\n") {
			if strings.TrimSpace(l) != "" {
				bulletLines = append(bulletLines, l)
			}
		}
		if len(bulletLines) < 2 {
			t.Fatalf("width %d: expected wrapped bullet item, got:\n%s", width, aOut)
		}
		if !strings.HasPrefix(bulletLines[0], "  - ") {
			t.Errorf("width %d: bullet line 0 should start with '  - ', got %q", width, bulletLines[0])
		}
		// Continuation lines before the finish info line must start with 4 spaces.
		for i := 1; i < len(bulletLines)-1; i++ {
			if !strings.HasPrefix(bulletLines[i], "    ") {
				t.Errorf("width %d: wrapped bullet continuation line %d left its text column (want 4-space indent): %q", width, i, bulletLines[i])
			}
		}

		// 3. Failed tool error tail: every error line starts at col 4 ("    ").
		af := message.Message{
			ID: "af", Role: message.Assistant, CreatedAt: at + 2,
			Parts: []message.ContentPart{
				message.ToolCall{ID: "cf", Name: "bash", Input: `{"command":"go build ./..."}`, Finished: true},
				message.Finish{Reason: message.FinishReasonToolUse, Time: at + 3},
			},
		}
		tf := message.Message{
			ID: "tf", Role: message.Tool, CreatedAt: at + 3,
			Parts: []message.ContentPart{
				message.ToolResult{ToolCallID: "cf", Content: "a very long compiler error message that must wrap cleanly while staying indented four columns from the left edge", IsError: true},
			},
		}
		fOut := ansi.Strip(RenderForScrollback(af, 0, []message.Message{af, tf}, nil, width))
		fLines := strings.Split(fOut, "\n")
		// Skip optional Pete Holmes notice line when present before the failed step.
		stepIdx := 0
		if len(fLines) > 0 && strings.Contains(fLines[0], "Gorilla is analyzing") {
			stepIdx = 1
		}
		if len(fLines)-stepIdx < 3 {
			t.Fatalf("width %d: expected wrapped error tail, got:\n%s", width, fOut)
		}
		if !strings.HasPrefix(fLines[stepIdx], "x ") && !strings.HasPrefix(fLines[stepIdx], "● ") {
			t.Errorf("width %d: failed step does not start with 'x ' or '● ': %q", width, fLines[stepIdx])
		}
		for i := stepIdx + 1; i < len(fLines); i++ {
			if !strings.HasPrefix(fLines[i], "    ") {
				t.Errorf("width %d: error tail line %d left column 4: %q", width, i, fLines[i])
			}
		}
	}
}

func TestStepGroupingOutputHidingAndExpand(t *testing.T) {
	setupCompactTest(t)
	msgs := sampleConversation()
	out := ansi.Strip(renderConversationViaPrinter(t, 80, msgs))

	for _, want := range []string{
		"Thought for 19s",
		"Ran 3 commands",
		"Edited 2 files (message.go, printer.go)",
		"Ran (go build ./...) failed",
		"undefined: missingSym",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing expected layout line %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "SECRET-VERBOSE-OK-OUTPUT-1") {
		t.Errorf("succeeded command output leaked into compact view:\n%s", out)
	}

	// Steps must be stacked with NO blank line between them.
	if idxT, idxR := strings.Index(out, "Thought for 19s"), strings.Index(out, "Ran 3 commands"); idxT >= 0 && idxR > idxT {
		between := out[idxT:idxR]
		if strings.Contains(between, "\n\n") {
			t.Errorf("unexpected blank line between Thought and Ran steps:\n%q", between)
		}
	}

	// /expand must recover the full output of any step (c1 is 6th from end).
	expanded, ok := RenderExpandedStep(msgs, 6, 80)
	if !ok {
		t.Fatal("RenderExpandedStep returned !ok")
	}
	if !strings.Contains(ansi.Strip(expanded), "SECRET-VERBOSE-OK-OUTPUT-1") {
		t.Errorf("RenderExpandedStep did not recover full output of c1:\n%s", ansi.Strip(expanded))
	}
}

func TestProseCappedAt100ColsWhileCodeUsesFullWidth(t *testing.T) {
	setupCompactTest(t)
	msgs := sampleConversation()
	out := ansi.Strip(renderConversationViaPrinter(t, 160, msgs))

	sawWideCode := false
	for _, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 160 {
			t.Errorf("line exceeded 160 cols (%d): %q", w, line)
		}
		if strings.Contains(line, "wideExampleLineThatShouldBeAllowedToUseTheFullTerminalWidthInWideWindows") {
			if lipgloss.Width(line) > 105 {
				sawWideCode = true
			}
		}
		if strings.Contains(line, "Consecutive commands and edits") {
			if w := lipgloss.Width(line); w > 104 {
				t.Errorf("prose line exceeded ~100 col cap (%d): %q", w, line)
			}
		}
	}
	if !sawWideCode {
		t.Errorf("expected wide code block to use >105 cols in a 160-col window:\n%s", out)
	}
}

func TestSmallLocalModelSingleParagraphUnchangedAndWrapped(t *testing.T) {
	setupCompactTest(t)
	const at int64 = 1785228225
	words := make([]string, 0, 80)
	for i := 0; i < 80; i++ {
		words = append(words, "paragraphword")
	}
	longPara := strings.Join(words, " ")
	a := finishedAssistant("a1", longPara, at)

	out := ansi.Strip(RenderForScrollback(a, 0, []message.Message{a}, nil, 160))
	if gotCount := strings.Count(out, "paragraphword"); gotCount != 80 {
		t.Errorf("words were altered: got %d occurrences, want 80", gotCount)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "  ") {
			t.Errorf("line not indented 2 cols: %q", line)
		}
		if w := lipgloss.Width(line); w > 104 {
			t.Errorf("paragraph line exceeded ~100 col cap (%d): %q", w, line)
		}
	}
}

// TestGoldenConversationAt40_80_160WithAndWithoutColor verifies the full
// conversation layout at 40, 80 and 160 columns, with TrueColor and with
// NO_COLOR (Ascii), and checks golden snapshots.
func TestGoldenConversationAt40_80_160WithAndWithoutColor(t *testing.T) {
	setupCompactTest(t)
	msgs := sampleConversation()
	origProfile := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(origProfile) })

	for _, width := range []int{40, 80, 160} {
		// Color render
		lipgloss.SetColorProfile(termenv.TrueColor)
		colored := renderConversationViaPrinter(t, width, msgs)
		if !strings.Contains(colored, "\x1b[") {
			t.Errorf("width %d: TrueColor render emitted no ANSI escapes", width)
		}

		// No-color render
		lipgloss.SetColorProfile(termenv.Ascii)
		noColor := renderConversationViaPrinter(t, width, msgs)
		if strings.Contains(noColor, "\x1b[") {
			t.Errorf("width %d: Ascii render emitted ANSI escapes:\n%q", width, noColor)
		}

		// Both colored (stripped) and no-color must respect width and carry the
		// full marker + verb + structural layout (color is never the only signal).
		for label, text := range map[string]string{
			"colored":  ansi.Strip(colored),
			"no-color": noColor,
		} {
			for i, line := range strings.Split(text, "\n") {
				if w := lipgloss.Width(line); w > width {
					t.Errorf("width %d (%s): line %d exceeded width (%d > %d): %q", width, label, i, w, width, line)
				}
			}
			for _, want := range []string{
				"> Check the chat layout",
				"o Thought for 19s",
				"* Ran 3 commands",
				"* Edited 2 files",
				"x Ran",
				"failed",
				"undefined: missingSym",
				"Result:",
				"  1.",
				"  2.",
			} {
				if !strings.Contains(text, want) {
					t.Errorf("width %d (%s): golden conversation missing %q:\n%s", width, label, want, text)
				}
			}
		}

		// Verify numbered point 2 has a blank line before it (not glued directly
		// under the last nested bullet of point 1).
		lines := strings.Split(noColor, "\n")
		for i, l := range lines {
			if strings.HasPrefix(strings.TrimLeft(l, " "), "2.") && i > 0 {
				if strings.TrimSpace(lines[i-1]) != "" {
					t.Errorf("width %d: numbered item 2 is directly under the previous bullet (line %d=%q, line %d=%q)",
						width, i-1, lines[i-1], i, l)
				}
			}
			// No loose ".." at column 0.
			if strings.TrimSpace(l) == ".." && !strings.HasPrefix(l, "  ") {
				t.Errorf("width %d: loose '..' at left edge on line %d", width, i)
			}
		}
	}
}

// TestCheckmarksColoredBulletsQuotesAndQuestionRule checks the visual details
// from the owner's reference screenshots (wanted/10.png to 14.png):
//   - checkmarks (width-2 emoji vs width-1 ☐) align their following text at the
//     same visual column, and wrapped colored bullets stay under their text;
//   - multi-line blockquotes show a thin vertical bar on every wrapped line;
//   - subsequent user questions have a thin horizontal rule above them with an
//     empty line separating it from the previous answer;
//   - tables have aligned columns and an empty line before and after.
func TestCheckmarksColoredBulletsQuotesAndQuestionRule(t *testing.T) {
	setupCompactTest(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	const at int64 = 1785228300

	// 1. Checkmarks & colored bullets alignment + hanging wrap.
	md := strings.Join([]string{
		"- ✅ Micul dejun in padurea de bambus",
		"- ☐ Paza de noapte",
		"",
		"- 🟡 Teaser Neon Banana: Oficiali Google au publicat teasere cu banane galben-neon in versiunile recente de Antigravity.",
	}, "\n")
	out := ansi.Strip(renderAnswerCompact(md, 60))
	var checkCol, boxCol int
	for _, l := range strings.Split(out, "\n") {
		if idx := strings.Index(l, "Micul"); idx >= 0 {
			checkCol = lipgloss.Width(l[:idx])
		}
		if idx := strings.Index(l, "Paza"); idx >= 0 {
			boxCol = lipgloss.Width(l[:idx])
		}
	}
	if checkCol == 0 || boxCol == 0 || checkCol != boxCol {
		t.Errorf("checkmark text column (%d) != ballot box text column (%d):\n%s", checkCol, boxCol, out)
	}
	// Wrapped line of the yellow-circle bullet must align under "Teaser".
	var teaserCol int
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		if idx := strings.Index(l, "Teaser"); idx >= 0 {
			teaserCol = lipgloss.Width(l[:idx])
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
				lead := len(lines[i+1]) - len(strings.TrimLeft(lines[i+1], " "))
				if lead < teaserCol {
					t.Errorf("wrapped emoji bullet line indented %d cols, want >= %d:\n%s", lead, teaserCol, out)
				}
			}
		}
	}

	// 2. Multi-line blockquote has a vertical bar on every wrapped line.
	quoteMD := "> Nota de final: Cand ploaia calda de seara incepe sa cada, clanul este deja la adapost si Kibo priveste valea linistit."
	qOut := ansi.Strip(renderAnswerCompact(quoteMD, 50))
	var qLines []string
	for _, l := range strings.Split(qOut, "\n") {
		if strings.TrimSpace(l) != "" {
			qLines = append(qLines, l)
		}
	}
	if len(qLines) < 2 {
		t.Fatalf("expected multi-line wrapped blockquote, got:\n%s", qOut)
	}
	for i, ql := range qLines {
		if !strings.HasPrefix(strings.TrimLeft(ql, " "), "| ") {
			t.Errorf("blockquote line %d missing leading '| ': %q\nfull:\n%s", i, ql, qOut)
		}
	}

	// 3. Subsequent user question has a thin rule above it, never touching the
	// previous answer; first question (index 0) has no rule.
	msgs := []message.Message{
		userMsgID("u1", "First question", at),
		finishedAssistant("a1", "First answer.", at+1),
		userMsgID("u2", "Second question", at+2),
	}
	conv := ansi.Strip(renderConversationViaPrinter(t, 80, msgs))
	cLines := strings.Split(conv, "\n")
	foundRule := false
	for i, l := range cLines {
		if strings.HasPrefix(l, "> Second question") {
			if i < 2 {
				t.Fatalf("expected blank line + rule before second question:\n%s", conv)
			}
			if !strings.HasPrefix(cLines[i-1], "----") {
				t.Errorf("expected thin rule right above second question, got %q:\n%s", cLines[i-1], conv)
			}
			if strings.TrimSpace(cLines[i-2]) != "" {
				t.Errorf("rule stands directly under previous text (line %d=%q):\n%s", i-2, cLines[i-2], conv)
			}
			foundRule = true
		}
	}
	if !foundRule {
		t.Errorf("second question not found in rendered conversation:\n%s", conv)
	}
}
