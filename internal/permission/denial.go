package permission

// F9: a person's Deny is an answer the model reads. Asking the same thing
// again in another spelling is not a new question: after a Deny, the same
// request (same tool, same grant key) and every request of the same class
// (`pip3 install`, the program and subcommand) is refused without a dialog for
// the rest of the conversation, and the model is told it was the person's no.
//
// What this never does: it grants nothing, widens nothing and only ever makes
// a request less likely to run. /clear forgets it (see ForgetTrust).

import "sync"

var denied = struct {
	mu   sync.Mutex
	keys map[string]map[string]bool // conversation root -> denial keys
}{keys: map[string]map[string]bool{}}

// denialKeys are what a denial of p stands for: the exact request, and its
// class when it has one.
func denialKeys(tool, grantKey, class string) []string {
	keys := []string{}
	if grantKey != "" {
		keys = append(keys, tool+"\x00key:"+grantKey)
	}
	if class != "" {
		keys = append(keys, tool+"\x00class:"+class)
	}
	return keys
}

func rememberDenial(root, tool, grantKey, class string) {
	keys := denialKeys(tool, grantKey, class)
	if root == "" || len(keys) == 0 {
		return
	}
	denied.mu.Lock()
	defer denied.mu.Unlock()
	if denied.keys[root] == nil {
		denied.keys[root] = map[string]bool{}
	}
	for _, k := range keys {
		denied.keys[root][k] = true
	}
}

// deniedBefore reports whether the person already said no to this request or
// to its class in this conversation.
func deniedBefore(root string, opts CreatePermissionRequest) bool {
	denied.mu.Lock()
	defer denied.mu.Unlock()
	set := denied.keys[root]
	if len(set) == 0 {
		return false
	}
	for _, k := range denialKeys(opts.ToolName, opts.GrantKey, opts.SessionClass) {
		if set[k] {
			return true
		}
	}
	return false
}

func forgetDenials(sessionID string) {
	denied.mu.Lock()
	delete(denied.keys, sessionID)
	denied.mu.Unlock()
}
