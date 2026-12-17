package auth

import "testing"

func TestOrder15e_AuthServiceNameFromURL(t *testing.T) {
	if got := authServiceNameFromURL("https://auth.openai.com/oauth/authorize?foo=1"); got != "ChatGPT" {
		t.Errorf("openai url -> %q, want ChatGPT", got)
	}
	if got := authServiceNameFromURL("https://accounts.google.com/o/oauth2/v2/auth"); got != "Google" {
		t.Errorf("google url -> %q, want Google", got)
	}
	if got := authServiceNameFromURL("https://claude.ai/oauth/authorize"); got != "Claude" {
		t.Errorf("claude url -> %q, want Claude", got)
	}
}
