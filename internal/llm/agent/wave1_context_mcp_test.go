package agent

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

type blockingReloadProvider struct {
	rev int

	started chan int
}

func (b *blockingReloadProvider) SendMessages(ctx context.Context, messages []message.Message, tools []tools.BaseTool) (*provider.ProviderResponse, error) {
	return &provider.ProviderResponse{Content: "ok"}, nil
}

func (b *blockingReloadProvider) StreamResponse(ctx context.Context, messages []message.Message, tools []tools.BaseTool) <-chan provider.ProviderEvent {
	ch := make(chan provider.ProviderEvent, 2)
	select {
	case b.started <- b.rev:
	default:
	}
	go func() {
		defer close(ch)
		if b.rev < 3 {
			<-ctx.Done()
			// Emit stale text after cancellation to verify agent ignores it before DB/tools.
			ch <- provider.ProviderEvent{Type: provider.EventContentDelta, Content: "STALE"}
			return
		}
		ch <- provider.ProviderEvent{Type: provider.EventContentDelta, Content: "FRESH-REV-3"}
		ch <- provider.ProviderEvent{Type: provider.EventComplete, Response: &provider.ProviderResponse{Content: "FRESH-REV-3", FinishReason: message.FinishReasonEndTurn}}
	}()
	return ch
}

func (b *blockingReloadProvider) Model() models.Model {
	return models.Model{ID: "test-model", Name: "Test Model", ContextWindow: 128000}
}

func TestActiveRunStepCancelCancelsBlockedProviderAcrossTwoSuccessiveApplies(t *testing.T) {
	run := &activeRun{}
	ctx := context.Background()
	step1Ctx, step1Cancel := context.WithCancel(ctx)
	run.setStep(0, step1Cancel)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		run.cancelStaleStep(1)
		run.cancelStaleStep(2)
	}()
	wg.Wait()

	select {
	case <-step1Ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("stale provider step was not cancelled immediately on loadout revision bump")
	}
}
