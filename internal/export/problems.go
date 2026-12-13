package export

// GORILLA OVERRIDE (G7.1, audit X4): a bug report needs the last provider
// errors, timeouts and the compaction status in one place. They were spread
// over hundreds of messages, and retries and timeouts were only in the log,
// which is gone when the program closes.

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

const (
	problemLimit = 5
	problemWidth = 400
)

// recentLogs is a variable so a test can supply its own log.
var recentLogs = logging.List

type problem struct {
	when time.Time
	text string
}

func writeProblems(b *strings.Builder, sess session.Session, msgs []message.Message) {
	var found []problem
	recorded := map[string]bool{}

	// Failed turns are stored with the conversation, so they survive a restart.
	for _, m := range msgs {
		if m.FinishReason() != message.FinishReasonError {
			continue
		}
		fin := m.FinishPart()
		text := strings.TrimSpace(fin.Details)
		recorded[text] = true
		if text == "" {
			text = "no error text was recorded"
		}
		when := fin.Time
		if when == 0 {
			when = m.CreatedAt
		}
		found = append(found, problem{at(when), "failed turn: " + text})
	}

	// Retries, timeouts and rejections are only in this run's log.
	for _, l := range recentLogs() {
		if !strings.EqualFold(l.Level, "error") && !strings.EqualFold(l.Level, "warn") {
			continue
		}
		// Tool failures are not provider problems; they are counted above.
		if strings.HasPrefix(l.Message, "tool ") || recorded[l.Message] {
			continue
		}
		text := l.Message
		for _, a := range l.Attributes {
			if a.Key == "error" || a.Key == "err" || a.Key == "status" {
				text += " " + a.Key + "=" + a.Value
			}
		}
		found = append(found, problem{l.Time, text})
	}

	sort.SliceStable(found, func(i, j int) bool { return found[i].when.Before(found[j].when) })
	if len(found) > problemLimit {
		found = found[len(found)-problemLimit:]
	}

	b.WriteString("## Last problems\n\n")
	if sess.SummaryMessageID == "" {
		b.WriteString("- Compaction: this conversation has not been compacted.\n")
	} else {
		b.WriteString("- Compaction: this conversation was compacted; the model sees a summary in place of the older messages.\n")
	}
	if len(found) == 0 {
		b.WriteString("- No provider errors or timeouts were recorded.\n\n")
		return
	}
	fmt.Fprintf(b, "- Last %d errors and warnings, oldest first. Warnings cover this run of the program, any conversation.\n\n```\n", len(found))
	for _, p := range found {
		text := strings.Join(strings.Fields(p.text), " ")
		if r := []rune(text); len(r) > problemWidth {
			text = string(r[:problemWidth]) + "…"
		}
		fmt.Fprintf(b, "%s  %s\n", p.when.Format(timeLayout), strings.ReplaceAll(text, "```", "'''"))
	}
	b.WriteString("```\n\n")
}
