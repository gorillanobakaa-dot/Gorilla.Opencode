package permission

import (
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

// newAskServiceForTest switches the standing mode to "ask" for unit tests that
// specifically exercise interactive session/family/fleet grants. Default mode
// in production is now PermissionAuto (Contract 4: Long-Horizon Unattended).
func newAskServiceForTest(t *testing.T) *permissionService {
	t.Helper()
	if config.Get() == nil {
		if _, err := config.Load(t.TempDir(), false); err != nil {
			t.Fatalf("config.Load: %v", err)
		}
	}
	if err := config.SetPermissionMode(config.PermissionAsk); err != nil {
		t.Fatalf("SetPermissionMode(ask): %v", err)
	}
	t.Cleanup(func() { _ = config.SetPermissionMode(config.PermissionAuto) })
	return NewPermissionService().(*permissionService)
}
