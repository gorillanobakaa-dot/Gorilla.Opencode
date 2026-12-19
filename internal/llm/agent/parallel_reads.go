package agent

// P149 (1): read-only tool calls from one model turn run at once.
//
// Only tools that cannot change anything are listed. Write tools, bash and
// everything unknown stay sequential, in the old loop. At most
// maxParallelReads run together (the old-laptop limit); results are kept by
// call position, so the order the model sees never changes.

import (
	"context"
	"fmt"
	"sync"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

const maxParallelReads = 4

var readOnlyTools = map[string]bool{
	tools.ViewToolName:    true,
	tools.FindToolName:    true,
	tools.FetchToolName:   true,
	tools.RepomapToolName: true,
	"grep":                true,
	"glob":                true,
	"ls":                  true,
}

// IsParallelRead reports whether a tool may run beside others.
func IsParallelRead(name string) bool { return readOnlyTools[name] }

type prefetched struct {
	resp tools.ToolResponse
	err  error
}

// prefetchReads runs every read-only call in calls (when two or more) at once
// and returns the results by call index. lookup resolves a call to its tool,
// or nil. Calls it does not return are run by the normal loop.
func prefetchReads(ctx context.Context, calls []message.ToolCall,
	lookup func(message.ToolCall) tools.BaseTool) map[int]prefetched {
	var idx []int
	for i, c := range calls {
		if t := lookup(c); t != nil && IsParallelRead(t.Info().Name) {
			idx = append(idx, i)
		}
	}
	if len(idx) < 2 {
		return nil
	}
	out := make(map[int]prefetched, len(idx))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxParallelReads)
	for _, i := range idx {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					mu.Lock()
					out[i] = prefetched{err: errPanic(r)}
					mu.Unlock()
				}
			}()
			c := calls[i]
			resp, err := lookup(c).Run(ctx, tools.ToolCall{ID: c.ID, Name: c.Name, Input: c.Input})
			mu.Lock()
			out[i] = prefetched{resp, err}
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	return out
}

func errPanic(r any) error { return fmt.Errorf("tool panicked: %v", r) }
