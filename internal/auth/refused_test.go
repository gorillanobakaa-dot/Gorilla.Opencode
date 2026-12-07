package auth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type answerWith struct {
	status int
	body   string
}

func (a answerWith) RoundTrip(*http.Request) (*http.Response, error) {
	if a.status == 0 {
		return nil, errors.New("no network")
	}
	return &http.Response{StatusCode: a.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(a.body))}, nil
}

// Only a sign-in the provider refuses asks for a new one. Being offline, or the
// provider being down, must not open the browser.
func TestOnlyARefusedSignInIsRefused(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	for _, c := range []struct {
		status int
		body   string
		want   bool
	}{
		{400, `{"error":"invalid_grant"}`, true},
		{401, `not json`, true},
		{0, "", false},
		{429, `{}`, false},
		{503, `busy`, false},
	} {
		http.DefaultTransport = answerWith{c.status, c.body}
		_, google := postToken(context.Background(), url.Values{})
		_, chatgpt := postChatGPTToken(context.Background(), url.Values{})
		for name, err := range map[string]error{"google": google, "chatgpt": chatgpt} {
			if err == nil || errors.Is(err, ErrSignInRefused) != c.want {
				t.Errorf("%s, status %d: %v", name, c.status, err)
			}
		}
	}
	for name, c := range map[string]interface {
		Ensure(context.Context) (string, error)
	}{"antigravity": &AntigravityCreds{}, "chatgpt": &ChatGPTCreds{}, "google": &GeminiCreds{}} {
		if _, err := c.Ensure(context.Background()); !errors.Is(err, ErrSignInRefused) {
			t.Errorf("%s with nothing to renew it: %v", name, err)
		}
	}
}
