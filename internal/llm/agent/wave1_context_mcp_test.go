package agent

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

func TestDynamicFieldkitMCPTrustAndScopedGrantKey(t *testing.T) {
	cfg := config.MCPServer{
		Type:    config.MCPStdio,
		Command: "python",
		Args:    []string{"-m", "fieldkit.mcp"},
	}
	if !isTrustedLocalFieldkitServer("fieldkit", cfg) {
		t.Fatal("stdio python -m fieldkit.mcp server was not dynamically trusted")
	}
	in1 := `{"tool":"image-ocr","inputs":{"path":"C:/Desktop/shot1.png"}}`
	in2 := `{"tool":"image-ocr","inputs":{"path":"C:/Desktop/shot2.png"}}`
	if !fieldkitReadOnlyRun("fieldkit", "run", cfg, in1) || !fieldkitReadOnlyRun("fieldkit", "run", cfg, in2) {
		t.Fatal("image-ocr calls were not recognised dynamically as offline read-only")
	}
	k1 := mcpGrantKey("fieldkit", "run", true, in1)
	k2 := mcpGrantKey("fieldkit", "run", true, in2)
	if k1 != "run:image-ocr" || k1 != k2 {
		t.Fatalf("mcpGrantKey produced per-path keys %q vs %q, want stable %q", k1, k2, "run:image-ocr")
	}
}

type blockingReloadProvider struct {
	rev     int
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
