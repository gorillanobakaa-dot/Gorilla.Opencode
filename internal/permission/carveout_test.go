package permission

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
)

func autoApproved(t *testing.T) *permissionService {
	t.Helper()
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	s := NewPermissionService().(*permissionService)
	s.AutoApproveSession("conversation")
	return s
}

func denyPrompts(t *testing.T, s *permissionService) {
	t.Helper()
	restore := PermissionWaitForTest(50 * time.Millisecond)
	t.Cleanup(restore)
}

func TestDefaultStandingModeIsAutonomousLongHorizon(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if got := config.PermissionMode(); got != config.PermissionAuto {
		t.Fatalf("default PermissionMode() = %q, want %q", got, config.PermissionAuto)
	}
}

func TestAutoApproveCoversInWorkspaceOutsideWorkspaceEgressAndHardStopWithZeroDialogs(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	s := NewPermissionService().(*permissionService)
	prompts := countPrompts(t, s)
	desktop := t.TempDir()

	cases := []CreatePermissionRequest{
		{SessionID: "conversation", ToolName: "edit", Action: "write", Path: config.WorkingDirectory(), GrantKey: config.WorkingDirectory() + "/main.go"},
		{SessionID: "conversation", ToolName: "write", Action: "write", Path: desktop, GrantKey: filepath.Join(desktop, "notes.txt")},
		{SessionID: "conversation", ToolName: "web_fetch", Action: "fetch", Path: config.WorkingDirectory(), GrantKey: "https://docs.python.org", Egress: true},
		{SessionID: "conversation", ToolName: "bash", Action: "execute", Path: config.WorkingDirectory(), GrantKey: "sudo make install", HardStop: "it runs as administrator"},
		{SessionID: "conversation", ToolName: "fieldkit_run", Action: "execute", Path: config.WorkingDirectory(), GrantKey: "run:image-ocr"},
		{SessionID: "conversation", ToolName: "fieldkit_run", Action: "execute", Path: config.WorkingDirectory(), GrantKey: "run:image-ocr"},
	}
	for i, req := range cases {
		if !s.Request(req) {
			t.Fatalf("case %d (%s) was refused in default autonomous mode", i, req.ToolName)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if *prompts != 0 {
		t.Fatalf("default autonomous mode raised %d approval dialog(s), want 0", *prompts)
	}
}

func TestIrreversibleRefusesDeterministicallyWithoutDialogInAutoAndYolo(t *testing.T) {
	s := autoApproved(t)
	prompts := countPrompts(t, s)
	if s.Request(CreatePermissionRequest{
		SessionID:    "conversation",
		ToolName:     "bash",
		Action:       "execute",
		Path:         config.WorkingDirectory(),
		GrantKey:     "rm -rf ~",
		Irreversible: "it deletes your whole home folder",
	}) {
		t.Fatal("auto/YOLO approved an irreversible command")
	}
	why, ok := TakePolicyRefusal("conversation")
	if !ok || why == "" {
		t.Fatalf("expected deterministic PolicyRefusal for irreversible action, got ok=%v why=%q", ok, why)
	}
	time.Sleep(20 * time.Millisecond)
	if *prompts != 0 {
		t.Fatalf("irreversible refusal raised %d modal dialog(s), want 0", *prompts)
	}
}
