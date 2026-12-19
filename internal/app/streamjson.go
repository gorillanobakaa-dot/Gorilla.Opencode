package app

// P149: --output-format stream-json for the one-shot run.

import (
	"context"
	"errors"
	"sync"

	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/pubsub"
	"github.com/opencode-ai/opencode/internal/streamjson"
)

// streamAssistantText emits a "text" line for each new piece of assistant
// text as the stored message grows. The returned func stops it.
func (a *App) streamAssistantText(ctx context.Context, sessionID string) func() {
	sctx, cancel := context.WithCancel(ctx)
	events := a.Messages.Subscribe(sctx)
	seen := map[string]int{}
	var mu sync.Mutex
	emit := func(m message.Message) {
		if m.SessionID != sessionID || m.Role != message.Assistant {
			return
		}
		text := m.Content().String()
		mu.Lock()
		defer mu.Unlock()
		if n := seen[m.ID]; len(text) > n {
			streamjson.Emit("text", map[string]any{"text": text[n:], "message_id": m.ID})
			seen[m.ID] = len(text)
		}
	}
	finished := make(chan struct{})
	go func() {
		defer logging.RecoverPanic("stream-json-text", nil)
		defer close(finished)
		for ev := range events {
			if ev.Type != pubsub.CreatedEvent && ev.Type != pubsub.UpdatedEvent {
				continue
			}
			emit(ev.Payload)
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-finished
			// catch up on anything the event stream had not delivered yet
			if msgs, err := a.Messages.List(context.Background(), sessionID); err == nil {
				for _, m := range msgs {
					emit(m)
				}
			}
		})
	}
}

// finishStream writes the cost line and the closing done line.
func (a *App) finishStream(sessionID string, result agent.AgentEvent) error {
	cost := 0.0
	if s, err := a.Sessions.Get(context.Background(), sessionID); err == nil {
		cost = s.Cost
	}
	streamjson.Emit("cost", map[string]any{"usd": cost, "session_id": sessionID})
	fields := map[string]any{"ok": result.Error == nil, "session_id": sessionID}
	if result.Error != nil {
		fields["error"] = result.Error.Error()
	}
	streamjson.Emit("done", fields)
	if result.Error != nil && !errors.Is(result.Error, context.Canceled) {
		return result.Error
	}
	return nil
}
