package agent

import (
	"context"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

type slowTool struct {
	name  string
	delay time.Duration
}

func (s slowTool) Info() tools.ToolInfo { return tools.ToolInfo{Name: s.name} }
func (s slowTool) Run(ctx context.Context, c tools.ToolCall) (tools.ToolResponse, error) {
	time.Sleep(s.delay)
	return tools.ToolResponse{Content: "r-" + c.ID}, nil
}

func TestParallelReadsFasterAndOrdered(t *testing.T) {
	reg := map[string]tools.BaseTool{
		"view": slowTool{"view", 200 * time.Millisecond},
		"find": slowTool{"find", 200 * time.Millisecond},
		"edit": slowTool{"edit", 200 * time.Millisecond},
	}
	calls := []message.ToolCall{{ID: "1", Name: "view"}, {ID: "2", Name: "find"}, {ID: "3", Name: "view"}, {ID: "4", Name: "edit"}}
	start := time.Now()
	got := prefetchReads(context.Background(), calls, func(c message.ToolCall) tools.BaseTool { return reg[c.Name] })
	if d := time.Since(start); d > 450*time.Millisecond {
		t.Fatalf("three reads took %v, want about one delay", d)
	}
	if _, ok := got[3]; ok {
		t.Fatal("a write tool must never be prefetched in parallel")
	}
	for _, i := range []int{0, 1, 2} {
		if got[i].resp.Content != "r-"+calls[i].ID {
			t.Fatalf("result %d is %q: order lost", i, got[i].resp.Content)
		}
	}
}

func TestParallelReadsSingleStaysSequential(t *testing.T) {
	reg := map[string]tools.BaseTool{"view": slowTool{"view", 0}}
	got := prefetchReads(context.Background(), []message.ToolCall{{ID: "1", Name: "view"}},
		func(c message.ToolCall) tools.BaseTool { return reg[c.Name] })
	if got != nil {
		t.Fatal("one call needs no prefetch")
	}
}
