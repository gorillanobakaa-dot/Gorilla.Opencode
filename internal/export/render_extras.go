package export

// P146: the plain-words parts of the markdown that come from the run's own
// record (see Extras): the header facts, the time line, and the one-line clock
// under each tool result and model turn.

import (
	"fmt"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/session"
)

// mdExtra is what writeMessage borrows. nil means a plain export.
type mdExtra struct {
	b       built
	clk     map[string]toolClock
	usedHk  map[int]bool
	timeCol bool
}

func newMdExtra(sessID string, b built, x Extras) *mdExtra {
	return &mdExtra{b: b, clk: clocks(x, sessID), usedHk: map[int]bool{}}
}

func thousands(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// writeRunFacts: version, system, shell, folder, start model, thinking, tokens.
func writeRunFacts(b *strings.Builder, sess session.Session, x Extras, bt built) {
	h := x.Header
	line := func(label, v string) {
		if strings.TrimSpace(v) != "" {
			fmt.Fprintf(b, "- **%s:** %s\n", label, v)
		}
	}
	line("App version", h.Version)
	line("System", h.OS)
	shell := h.Shell
	if h.ShellVersion != "" {
		shell += " " + h.ShellVersion
	}
	line("Shell", shell)
	line("Working folder", h.WorkDir)
	line("Started on model", h.StartModel)
	line("Thinking level", h.Thinking)
	if sess.CumulativePromptTokens > 0 || sess.CumulativeCompletionTokens > 0 {
		fmt.Fprintf(b, "- **Tokens (whole run):** %s in / %s out", thousands(sess.CumulativePromptTokens), thousands(sess.CumulativeCompletionTokens))
		if bt.cached > 0 {
			fmt.Fprintf(b, " (%s of the input came from the cache)", thousands(bt.cached))
		}
		b.WriteString("\n")
		fmt.Fprintf(b, "- **Cost (whole run):** $%.4f, by the program's own price table\n", sess.Cost)
	}
	if x.Lost > 0 {
		fmt.Fprintf(b, "- **Notes lost:** %d of the oldest run notes were dropped to stay in the size limit\n", x.Lost)
	}
}

// writeTimeline lists what went wrong or changed, in time order, in plain
// words. The full record is in the .jsonl next to this file.
func writeTimeline(b *strings.Builder, bt built, start time.Time) {
	const limit = 60
	var rows []string
	for _, s := range bt.steps {
		t := time.UnixMilli(s.at)
		if s.Type == "assistant_message" || s.Type == "user_message" || s.Type == "system_message" {
			continue
		}
		var text string
		switch s.Type {
		case "app_event":
			text = s.Content
		case "context_pruned":
			text = s.Content
		case "provider_error", "log":
			text = "warning: " + s.Error
		case "hook":
			if s.Status == "ok" {
				continue
			}
			text = s.Content + " — FAILED"
			if s.ExitCode != nil {
				text += fmt.Sprintf(" (exit %d)", *s.ExitCode)
			}
			if s.Error != "" {
				text += ": " + headLine(s.Error)
			}
		case "tool_result":
			if s.Status == "ok" {
				continue
			}
			text = fmt.Sprintf("%v tool: %s", s.Data["tool"], s.Status)
		default:
			continue
		}
		rows = append(rows, fmt.Sprintf("- %s (+%s) — %s", t.Format(timeLayout), humanDuration(t.Sub(start)), strings.Join(strings.Fields(text), " ")))
	}
	b.WriteString("## Time line\n\n")
	if len(rows) == 0 {
		b.WriteString("- Nothing out of the ordinary was recorded: no model switch, no left-out context, no failed hook or tool.\n\n")
		return
	}
	more := 0
	if len(rows) > limit {
		more = len(rows) - limit
		rows = rows[:limit]
	}
	b.WriteString(strings.Join(rows, "\n"))
	b.WriteString("\n")
	if more > 0 {
		fmt.Fprintf(b, "- … and %d more (all of them are in the .jsonl file next to this one)\n", more)
	}
	b.WriteString("\n")
}

// turnLine is the one line under a model turn.
func (x *mdExtra) turnLine(id string) string {
	if x == nil {
		return ""
	}
	a, ok := x.b.turns[id]
	if !ok {
		return ""
	}
	var parts []string
	if a.in > 0 || a.out > 0 {
		t := fmt.Sprintf("tokens %s in", thousands(a.in))
		if a.cached > 0 {
			t += fmt.Sprintf(" (%s cached)", thousands(a.cached))
		}
		t += fmt.Sprintf(" / %s out", thousands(a.out))
		parts = append(parts, t)
	}
	if a.cost != nil {
		parts = append(parts, fmt.Sprintf("cost $%.4f", *a.cost))
	}
	if r := a.request; r != nil {
		parts = append(parts, fmt.Sprintf("sent %d messages (about %s tokens)", num(r, "messages_kept"), thousands(num(r, "context_tokens_sent_estimate"))))
		if n := num(r, "messages_not_sent"); n > 0 {
			parts = append(parts, fmt.Sprintf("%d older messages were not sent (compacted)", n))
		}
		if v, ok := r["first_user_message_in_context"].(bool); ok && !v {
			parts = append(parts, "THE FIRST MESSAGE OF THE SESSION WAS NOT SENT")
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "<sub>" + strings.Join(parts, " · ") + "</sub>\n\n"
}

// toolLine is the clock line under a tool result, then the hooks that ran
// around the call.
func (x *mdExtra) toolLine(callID, tool, status string) string {
	if x == nil {
		return ""
	}
	var sb strings.Builder
	k, ok := x.clk[callID]
	if ok {
		fmt.Fprintf(&sb, "<sub>ran %s → %s (%.1f s)", time.UnixMilli(k.start).Format("15:04:05.000"),
			time.UnixMilli(k.end).Format("15:04:05.000"), float64(k.end-k.start)/1000)
		if k.timeoutMS > 0 {
			fmt.Fprintf(&sb, " · timeout %d s", k.timeoutMS/1000)
		}
		if k.exit != nil {
			fmt.Fprintf(&sb, " · exit code %d", *k.exit)
		}
		fmt.Fprintf(&sb, " · the screen showed: %s</sub>\n\n", status)
		// hooks that ran around this call
		for i, h := range x.b.hooks {
			if x.usedHk[i] || str(h.data, "tool") != tool {
				continue
			}
			ev := str(h.data, "event")
			near := (ev == "after_tool" && h.at >= k.end-50 && h.at <= k.end+120000) ||
				(ev == "before_tool" && h.at <= k.start+50 && h.at >= k.start-120000)
			if !near {
				continue
			}
			x.usedHk[i] = true
			fmt.Fprintf(&sb, "<sub>%s hook `%s` → exit %d", ev, str(h.data, "name"), num(h.data, "exit_code"))
			if boolean(h.data, "timed_out") {
				sb.WriteString(" (timed out)")
			}
			if e := headLine(str(h.data, "stderr_head")); e != "" {
				fmt.Fprintf(&sb, " · output: %s", e)
			}
			sb.WriteString("</sub>\n\n")
		}
	}
	return sb.String()
}
