package permission

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/pubsub"
)

// A long job in auto must never wait for a person. Every kind of request a tool
// raises is sent here, from the conversation and from a helper under it, and
// nothing may be published. The one place that publishes a question is
// Request, so this covers MCP, the web, files outside the project and helpers.
func TestAutoPublishesNoDialogForAnyKindOfRequest(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	before := config.Get().Permissions.Mode
	t.Cleanup(func() { config.Get().Permissions.Mode = before })
	root := config.WorkingDirectory()
	outside := filepath.Join(t.TempDir(), "elsewhere")

	requests := map[string]struct {
		req  CreatePermissionRequest
		want bool
	}{
		"edit in the project":    {CreatePermissionRequest{ToolName: "edit", Action: "write", Path: root, GrantKey: filepath.Join(root, "a.go")}, true},
		"write outside":          {CreatePermissionRequest{ToolName: "write", Action: "write", Path: outside, GrantKey: filepath.Join(outside, "b.txt")}, true},
		"patch outside":          {CreatePermissionRequest{ToolName: "patch", Action: "write", Path: outside, GrantKey: filepath.Join(outside, "c.txt")}, true},
		"read outside":           {CreatePermissionRequest{ToolName: "view", Action: "read", Path: outside, GrantKey: "shot.png"}, true},
		"shell command":          {CreatePermissionRequest{ToolName: "bash", Action: "execute", Path: root, GrantKey: "go build ./..."}, true},
		"shell command outside":  {CreatePermissionRequest{ToolName: "bash", Action: "execute", Path: outside, GrantKey: "make"}, true},
		"web page":               {CreatePermissionRequest{ToolName: "web_fetch", Action: "fetch", Path: root, GrantKey: "https://example.org", Egress: true}, true},
		"MCP tool":               {CreatePermissionRequest{ToolName: "server_tool", Action: "execute", Path: root, GrantKey: "{}", Egress: true}, true},
		"irreversible, refused":  {CreatePermissionRequest{ToolName: "bash", Action: "execute", Path: root, GrantKey: "wipe", Irreversible: "it erases a disk"}, false},
		"administrator, refused": {CreatePermissionRequest{ToolName: "bash", Action: "execute", Path: root, GrantKey: "sudo x", HardStop: "it runs as the administrator"}, false},
	}
	for _, mode := range []string{"", config.PermissionAuto} {
		config.Get().Permissions.Mode = mode
		s := NewPermissionService().(*permissionService)
		s.RegisterChildSession("helper", "chat")
		ctx, cancel := context.WithCancel(context.Background())
		events := s.Subscribe(ctx)
		for name, c := range requests {
			for _, session := range []string{"chat", "helper"} {
				c.req.SessionID = session
				done := make(chan bool, 1)
				go func() { done <- s.Request(c.req) }()
				select {
				case got := <-done:
					if got != c.want {
						t.Errorf("mode %q, %s, from %s: approved = %v, want %v", mode, name, session, got, c.want)
					}
				case ev := <-events:
					if ev.Type == pubsub.CreatedEvent {
						t.Fatalf("mode %q, %s, from %s: a dialog was published", mode, name, session)
					}
				case <-time.After(10 * time.Second):
					t.Fatalf("mode %q, %s, from %s: the tool waits for a person", mode, name, session)
				}
			}
		}
		cancel()
	}
}
