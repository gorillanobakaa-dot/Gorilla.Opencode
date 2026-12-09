package provider

import (
	"errors"
	"strings"
	"testing"
)

// Plan G1.3 (qwen.4 trial): a local model that timed out was told it was a
// "shared endpoint" that has to "start up". A local server gets its own text.
func TestLocalServerTimeoutSaysPromptReading(t *testing.T) {
	t.Setenv("GORILLA_OPENCODE_LOCAL_FIRST_BYTE_TIMEOUT", "")
	t.Setenv("GORILLA_OPENCODE_FIRST_BYTE_TIMEOUT", "")
	local := &openaiClient{options: openaiOptions{baseURL: "http://127.0.0.1:1234/v1"}}
	remote := &openaiClient{options: openaiOptions{baseURL: "https://api.openai.com/v1"}}
	none := &openaiClient{}
	if !local.isLocalServer() || remote.isLocalServer() || none.isLocalServer() {
		t.Fatalf("isLocalServer: local=%v remote=%v empty=%v", local.isLocalServer(), remote.isLocalServer(), none.isLocalServer())
	}
	msg := localFirstByteError(errors.New("net/http: timeout awaiting response headers")).Error()
	for _, want := range []string{"on this computer", "read the whole prompt", "/compact", "GORILLA_OPENCODE_LOCAL_FIRST_BYTE_TIMEOUT", "30m0s", "timeout awaiting response headers"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q: %s", want, msg)
		}
	}
	if strings.Contains(msg, "shared endpoints") {
		t.Errorf("local message still gives the shared-endpoint advice: %s", msg)
	}
}
