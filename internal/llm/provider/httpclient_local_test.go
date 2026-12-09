package provider

import (
	"net/http"
	"testing"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
)

// Plan G1.1 (qwen.4 trial): LM Studio on 127.0.0.1:1234 was cancelled after the
// 60 s header wait of the Unconstrained profile while it was still reading the
// prompt. A local server must get the long local wait; a remote one keeps the
// profile's wait.
func TestLocalModelServerGetsTheLongHeaderWait(t *testing.T) {
	t.Setenv("GORILLA_OPENCODE_FIRST_BYTE_TIMEOUT", "")
	t.Setenv("GORILLA_OPENCODE_LOCAL_FIRST_BYTE_TIMEOUT", "")
	base := &http.Transport{ResponseHeaderTimeout: 60 * time.Second}
	lt := newLocalAwareTransport(base).(*localAwareTransport)

	for _, host := range []string{"127.0.0.1", "localhost", "::1", "10.77.0.2", "192.168.1.20", "studio.local", "box.lan"} {
		got := lt.pick(host).(*http.Transport).ResponseHeaderTimeout
		if got != config.LocalFirstByteDefault {
			t.Errorf("host %q: header wait %v, want %v", host, got, config.LocalFirstByteDefault)
		}
	}
	for _, host := range []string{"api.openai.com", "generativelanguage.googleapis.com", "8.8.8.8", "integrate.api.nvidia.com"} {
		got := lt.pick(host).(*http.Transport).ResponseHeaderTimeout
		if got != 60*time.Second {
			t.Errorf("remote host %q: header wait %v, want the profile's 60s", host, got)
		}
	}
}

func TestLocalHeaderWaitOverrides(t *testing.T) {
	t.Setenv("GORILLA_OPENCODE_LOCAL_FIRST_BYTE_TIMEOUT", "")
	t.Setenv("GORILLA_OPENCODE_FIRST_BYTE_TIMEOUT", "5m")
	if got := config.LocalFirstByteTimeout(); got != 5*time.Minute {
		t.Fatalf("explicit global override: got %v, want 5m", got)
	}
	t.Setenv("GORILLA_OPENCODE_LOCAL_FIRST_BYTE_TIMEOUT", "45m")
	if got := config.LocalFirstByteTimeout(); got != 45*time.Minute {
		t.Fatalf("local override: got %v, want 45m", got)
	}
	t.Setenv("GORILLA_OPENCODE_LOCAL_FIRST_BYTE_TIMEOUT", "0")
	if got := config.LocalFirstByteTimeout(); got != 0 {
		t.Fatalf("local override 0 (unbounded): got %v", got)
	}
}
