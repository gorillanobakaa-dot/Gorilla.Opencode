package export

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/session"
)

func TestExportCarriesLastProblemsAndCompaction(t *testing.T) {
	old := recentLogs
	t.Cleanup(func() { recentLogs = old })
	base := time.Unix(realStoredTimestamp, 0)
	recentLogs = func() []logging.LogMessage {
		var out []logging.LogMessage
		for i := 1; i <= 6; i++ {
			out = append(out, logging.LogMessage{Time: base.Add(time.Duration(i) * time.Second), Level: "warn", Message: fmt.Sprintf("request timeout %d", i)})
		}
		out = append(out, logging.LogMessage{Time: base.Add(time.Minute), Level: "info", Message: "just chatter"})
		return append(out, logging.LogMessage{Time: base.Add(time.Minute), Level: "error", Message: "tool returned an error"})
	}
	msgs := []message.Message{{
		Role:      message.Assistant,
		CreatedAt: realStoredTimestamp,
		Parts:     []message.ContentPart{message.Finish{Reason: message.FinishReasonError, Time: realStoredTimestamp + 30, Details: "provider said 529 overloaded"}},
	}}

	out := Render(session.Session{ID: "ses_1", SummaryMessageID: "msg_summary"}, msgs, base)
	start := strings.Index(out, "## Last problems")
	if start < 0 {
		t.Fatalf("no problems section:\n%s", out)
	}
	parts := strings.SplitN(out[start:], "```", 3)
	if len(parts) < 3 {
		t.Fatalf("no fenced list of problems:\n%s", out[start:])
	}
	section := parts[0] + parts[1]
	for _, want := range []string{"was compacted", "request timeout 6", "request timeout 3", "529 overloaded"} {
		if !strings.Contains(section, want) {
			t.Errorf("section lacks %q:\n%s", want, section)
		}
	}
	for _, unwanted := range []string{"request timeout 2", "just chatter", "tool returned"} {
		if strings.Contains(section, unwanted) {
			t.Errorf("section should not carry %q:\n%s", unwanted, section)
		}
	}

	recentLogs = func() []logging.LogMessage { return nil }
	quiet := Render(session.Session{ID: "ses_2"}, nil, base)
	if !strings.Contains(quiet, "has not been compacted") || !strings.Contains(quiet, "No provider errors") {
		t.Errorf("quiet session is not stated plainly:\n%s", quiet)
	}
}
