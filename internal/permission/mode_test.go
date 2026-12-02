package permission

// GORILLA OVERRIDE (2026-10-11): the standing permission mode (/mode,
// Shift+Tab). Each mode is asserted against the request it must approve, the
// request it must still ask about, and the carve-outs it must never undo.

import (
	"context"
	"errors"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/pubsub"
)

func withMode(t *testing.T, mode string) *permissionService {
	t.Helper()
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if err := config.SetPermissionMode(mode); err != nil {
		t.Fatalf("SetPermissionMode(%s): %v", mode, err)
	}
	t.Cleanup(func() { _ = config.SetPermissionMode(config.PermissionAsk) })
	s := NewPermissionService().(*permissionService)
	denyPrompts(t, s)
	return s
}

// countPrompts counts prompts actually published while the test runs.
func countPrompts(t *testing.T, s *permissionService) *int {
	t.Helper()
	n := new(int)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ch := s.Subscribe(ctx)
	ready := make(chan struct{})
	go func() {
		close(ready)
		for ev := range ch {
			if ev.Type == pubsub.CreatedEvent {
				*n++
			}
		}
	}()
	<-ready
	return n
}

func editReq() CreatePermissionRequest {
	return CreatePermissionRequest{SessionID: "conversation", ToolName: "edit", Action: "write",
		Path: config.WorkingDirectory(), GrantKey: config.WorkingDirectory() + "/main.go"}
}

func bashReq() CreatePermissionRequest {
	return CreatePermissionRequest{SessionID: "conversation", ToolName: "bash", Action: "execute",
		Path: config.WorkingDirectory(), GrantKey: "go build ./..."}
}

func TestAskModeChangesNothing(t *testing.T) {
	s := withMode(t, config.PermissionAsk)
	if s.Request(editReq()) || s.Request(bashReq()) {
		t.Fatal("ask mode approved something without a prompt")
	}
}

func TestAcceptEditsApprovesEditsInsideTheRootsOnly(t *testing.T) {
	s := withMode(t, config.PermissionAcceptEdits)
	if !s.Request(editReq()) {
		t.Error("an in-workspace edit still asked under accept-edits")
	}
	if s.Request(bashReq()) {
		t.Error("a shell command was approved under accept-edits")
	}
	outside := editReq()
	outside.Path = t.TempDir()
	outside.GrantKey = outside.Path + "/x"
	if s.Request(outside) {
		t.Error("an edit outside every workspace root was approved under accept-edits")
	}
}

func TestPlanModeRefusesWithoutAskingButStillAsksForTheWeb(t *testing.T) {
	s := withMode(t, config.PermissionPlan)
	prompts := countPrompts(t, s)
	if s.Request(editReq()) {
		t.Fatal("plan mode approved a source edit")
	}
	if *prompts != 0 {
		t.Fatalf("plan mode published %d prompts; a source edit must be refused without asking", *prompts)
	}
	web := CreatePermissionRequest{SessionID: "conversation", ToolName: "web_fetch", Action: "fetch",
		Path: config.WorkingDirectory(), GrantKey: "https://example.test", Egress: true}
	s.Request(web)
	if *prompts != 1 {
		t.Fatalf("a web read in plan mode did not reach a person (prompts=%d)", *prompts)
	}
}

func TestAutoModeIsYoloForEverySessionWithTheSameCarveOuts(t *testing.T) {
	s := withMode(t, config.PermissionAuto)
	for _, sid := range []string{"conversation", "another-conversation"} {
		r := bashReq()
		r.SessionID = sid
		if !s.Request(r) {
			t.Errorf("session %s still asked under auto", sid)
		}
	}
	r := bashReq()
	r.Irreversible = "it deletes everything"
	if s.Request(r) {
		t.Error("auto approved an irreversible command")
	}
	// GORILLA OVERRIDE (2026-10-23, owner's order): web reads run under auto,
	// to any host, whatever the turn has read.
	web := CreatePermissionRequest{SessionID: "conversation", ToolName: "web_fetch", Action: "fetch",
		Path: config.WorkingDirectory(), GrantKey: "https://example.test", Egress: true}
	if !s.Request(web) {
		t.Error("auto asked for an ordinary web read")
	}
	web.GrantKey = "https://evil.example"
	if !s.Request(web) {
		t.Error("auto asked for a web read to another host")
	}
	sudo := bashReq()
	sudo.HardStop = "it runs as the administrator (sudo)"
	if s.Request(sudo) {
		t.Error("auto approved sudo")
	}
	outside := editReq()
	outside.Path = t.TempDir()
	if !s.Request(outside) {
		t.Error("auto asked for a path outside every root")
	}
	if !s.IsAutoApproved("any-session") || EffectiveMode("any-session") != config.PermissionAuto {
		t.Error("auto mode is not reported as auto-approved for display")
	}
}

func TestModeCycleAndSpellings(t *testing.T) {
	if config.NextPermissionMode(config.PermissionAuto) != config.PermissionAsk ||
		config.NextPermissionMode(config.PermissionAsk) != config.PermissionAcceptEdits {
		t.Error("Shift+Tab cycle order is wrong")
	}
	for in, want := range map[string]string{"yolo": "auto", "Accept Edits": "accept-edits", "readonly": "plan", "default": "ask", "bogus": ""} {
		if got := config.NormalisePermissionMode(in); got != want {
			t.Errorf("NormalisePermissionMode(%q) = %q, want %q", in, got, want)
		}
	}
}

// A refusal by plan mode must not look like a person's Deny: the agent loop ends
// the batch on ErrorPermissionDenied, and nobody was asked here.
func TestRefusedInPlanModeIsNotTheDenySentinel(t *testing.T) {
	withMode(t, config.PermissionPlan)
	err := Refused("edit")
	if err == nil || errors.Is(err, ErrorPermissionDenied) {
		t.Fatalf("plan-mode refusal must be a plain error, got %v", err)
	}
	if err := config.SetPermissionMode(config.PermissionAsk); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(Refused("edit"), ErrorPermissionDenied) {
		t.Fatalf("outside plan mode the sentinel must stay")
	}
}

func TestPlanDocumentWritesAreAllowedSourceIsNot(t *testing.T) {
	for p, want := range map[string]bool{"PLAN.md": true, "docs/ROADMAP.md": true, "main.go": false, "plan.go": false, "notes.md": false, "": false,
		"Improvements.gorilla.opencode/fix.me": true, "src/improvements/x.go": false} {
		if isPlanDocument(p) != want {
			t.Errorf("isPlanDocument(%q) = %v, want %v", p, !want, want)
		}
	}
}

// Approval-flood contract (2026-11-29): with nothing set the mode is auto, red
// lines are refused without a prompt, and a typo falls back to asking.
func TestTheDefaultModeIsAutoAndNeverPrompts(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	config.Get().Permissions.Mode = ""
	if got := config.PermissionMode(); got != config.PermissionAuto || config.PermissionModeChosen() {
		t.Fatalf("unset mode = %q, chosen = %v", got, config.PermissionModeChosen())
	}
	s := NewPermissionService().(*permissionService)
	prompts := countPrompts(t, s)
	if !s.Request(bashReq()) {
		t.Error("the default mode asked for an ordinary command")
	}
	irreversible, sudo := bashReq(), bashReq()
	irreversible.Irreversible = "it deletes everything"
	sudo.HardStop = "it runs as the administrator (sudo)"
	if s.Request(irreversible) || s.Request(sudo) {
		t.Error("the default mode approved a red line")
	}
	if *prompts != 0 {
		t.Errorf("%d prompts under the default mode", *prompts)
	}
	config.Get().Permissions.Mode = "yollo"
	if got := config.PermissionMode(); got != config.PermissionAsk {
		t.Errorf("an unreadable mode = %q, want ask", got)
	}
}

func TestSessionScopeNamesTheFieldkitTool(t *testing.T) {
	got := SessionScope(PermissionRequest{ToolName: "fieldkit_run", GrantKey: "fieldkit run image-ocr"})
	if got != "every offline run of the Fieldkit tool image-ocr in this session" {
		t.Errorf("SessionScope = %q", got)
	}
}
