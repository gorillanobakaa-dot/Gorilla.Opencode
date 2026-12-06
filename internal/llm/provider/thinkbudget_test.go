package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/opencode-ai/opencode/internal/llm/models"
)

// thinkingServer streams thoughts until its answer is started for it. refuse
// makes it answer 400 to a started answer.
type thinkingServer struct {
	mu     sync.Mutex
	last   []string // the last message of each request, "role: content"
	refuse bool
}

func (s *thinkingServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body struct {
		Messages []struct {
			Role    string `json:"role"`
			Content any    `json:"content"`
		} `json:"messages"`
	}
	_ = json.Unmarshal(raw, &body)
	m := body.Messages[len(body.Messages)-1]
	s.mu.Lock()
	s.last = append(s.last, fmt.Sprintf("%s: %v", m.Role, m.Content))
	n := len(s.last)
	s.mu.Unlock()
	if m.Role == "assistant" && s.refuse {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":{"message":"last message must be from the user"}}`)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	if m.Role != "assistant" {
		for i := 0; i < 20; i++ {
			fmt.Fprint(w, sseChunk(`{"reasoning_content":"thought and "}`))
		}
	}
	fmt.Fprint(w, sseChunk(fmt.Sprintf(`{"content":"answer %d"}`, n)))
	fmt.Fprint(w, sseDone())
}

func (s *thinkingServer) ask(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(s)
	defer srv.Close()
	startedAnswerRefused.Delete("test-model")
	content, err := askOnce(t, newTestOpenAIClient(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestThinkingPastTheBudgetIsClosedAndTheAnswerFollows(t *testing.T) {
	withReasoningDisabled(t)
	t.Setenv(thinkBudgetEnv, "10")
	s := &thinkingServer{}
	if got := s.ask(t); got != "answer 2" {
		t.Fatalf("answer %q", got)
	}
	if len(s.last) != 2 || !strings.HasPrefix(s.last[1], "assistant: <think>\nthought and") || !strings.HasSuffix(s.last[1], "\n</think>\n") {
		t.Fatalf("requests ended with %q", s.last)
	}
}

func TestAServerThatRefusesAStartedAnswerIsAskedAsBefore(t *testing.T) {
	withReasoningDisabled(t)
	t.Setenv(thinkBudgetEnv, "10")
	t.Cleanup(func() { startedAnswerRefused.Delete("test-model") })
	s := &thinkingServer{refuse: true}
	if got := s.ask(t); got != "answer 3" {
		t.Fatalf("answer %q", got)
	}
	if len(s.last) != 3 || !strings.HasPrefix(s.last[2], "user:") {
		t.Fatalf("requests ended with %q", s.last)
	}
	if newThinkBudget("local.test/test-model", "test-model", true).limit != 0 {
		t.Error("the refusal was not remembered")
	}
}

func TestNoBudgetMeansOneRequest(t *testing.T) {
	withReasoningDisabled(t)
	// "": not set, and the test model is not routed to this machine.
	for _, v := range []string{"0", ""} {
		t.Setenv(thinkBudgetEnv, v)
		s := &thinkingServer{}
		if got := s.ask(t); got != "answer 1" || len(s.last) != 1 {
			t.Fatalf("budget %q: answer %q after %d requests", v, got, len(s.last))
		}
	}
	t.Setenv(thinkBudgetEnv, "10")
	if newThinkBudget(models.ModelID("openai.x"), "x", false).limit != 0 {
		t.Error("a hosted model got a budget")
	}
}

func TestAToolCallThatBeganIsNotCut(t *testing.T) {
	b := &thinkBudget{limit: 1}
	b.add("more than four characters")
	if !b.spent() {
		t.Fatal("the budget was not spent")
	}
	b.acted()
	if b.spent() {
		t.Error("cut after a tool call began")
	}
}
