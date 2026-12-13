package provider

import (
	"encoding/json"
	"testing"
)

func TestChatGPTCachedTokensAreCountedOnce(t *testing.T) {
	var ev cgEvent
	raw := `{"type":"response.completed","response":{"usage":{"input_tokens":1000,"output_tokens":50,"input_tokens_details":{"cached_tokens":800}}}}`
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	u := chatgptUsage(ev.Response.Usage.InputTokens, ev.Response.Usage.OutputTokens, ev.Response.Usage.InputTokensDetails.CachedTokens)
	if u.InputTokens != 200 || u.CacheReadTokens != 800 || u.OutputTokens != 50 || !u.CacheReported {
		t.Fatalf("got %+v, want input 200, cache read 800, output 50, reported", u)
	}
}

func TestChatGPTWithoutCacheFieldIsNotReported(t *testing.T) {
	var ev cgEvent
	raw := `{"type":"response.completed","response":{"usage":{"input_tokens":1000,"output_tokens":50}}}`
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	u := chatgptUsage(ev.Response.Usage.InputTokens, ev.Response.Usage.OutputTokens, ev.Response.Usage.InputTokensDetails.CachedTokens)
	if u.InputTokens != 1000 || u.CacheReported || u.CacheReadTokens != 0 {
		t.Fatalf("got %+v", u)
	}
}
