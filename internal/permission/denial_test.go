package permission

import "testing"

func denialReq(session, key, class string) CreatePermissionRequest {
	return CreatePermissionRequest{SessionID: session, ToolName: "bash", Action: "execute", GrantKey: key, SessionClass: class}
}

func TestADenialBlocksTheSameClassButNothingElse(t *testing.T) {
	defer forgetDenials("d1")
	rememberDenial("d1", "bash", "pip3 install foo", "pip3 install")

	for name, r := range map[string]CreatePermissionRequest{
		"the same command":          denialReq("d1", "pip3 install foo", ""),
		"an equivalent command":     denialReq("d1", "pip3 install bar", "pip3 install"),
		"the same class, other key": denialReq("d1", "pip3 install -U baz", "pip3 install"),
	} {
		if !deniedBefore("d1", r) {
			t.Errorf("%s must stay refused after the person's no", name)
		}
	}
	for name, r := range map[string]CreatePermissionRequest{
		"another program":      denialReq("d1", "git status", "git status"),
		"another conversation": denialReq("d2", "pip3 install foo", "pip3 install"),
		"another tool":         {SessionID: "d1", ToolName: "write", Action: "write", GrantKey: "pip3 install foo"},
	} {
		if deniedBefore(nameRoot(name), r) {
			t.Errorf("%s must not be refused", name)
		}
	}
}

// nameRoot picks the conversation each case in the test above is asked in.
func nameRoot(name string) string {
	if name == "another conversation" {
		return "d2"
	}
	return "d1"
}

func TestARepeatedRequestAfterADenialIsRefusedWithoutAsking(t *testing.T) {
	defer forgetDenials("d3")
	svc := NewPermissionService().(*permissionService)
	rememberDenial("d3", "bash", "cargo publish", "cargo publish")
	if svc.Request(denialReq("d3", "cargo publish --dry-run", "cargo publish")) {
		t.Fatal("an equivalent request after a Deny must be refused")
	}
	svc.mu.RLock()
	told := svc.personDenied["d3"]
	svc.mu.RUnlock()
	if !told {
		t.Error("the model must read it as the person's answer")
	}
}

func TestForgetTrustAlsoForgetsDenials(t *testing.T) {
	rememberDenial("d4", "bash", "make deploy", "make deploy")
	ForgetTrust("d4")
	if deniedBefore("d4", denialReq("d4", "make deploy", "make deploy")) {
		t.Fatal("/clear must start the conversation without old denials")
	}
}
