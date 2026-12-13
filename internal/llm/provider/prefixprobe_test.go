package provider

import (
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

// Plan G1.6: the probe stays quiet while a history only grows and names the
// first differing byte when something earlier is rewritten.
func TestPrefixProbeFindsFirstDifference(t *testing.T) {
	msg := func(s string) message.Message {
		return message.Message{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: s}}}
	}
	var p prefixProbe
	first := requestSegments("system", []message.Message{msg("one")}, nil)
	if _, changed := p.observe(first); changed {
		t.Fatal("the first request has nothing to differ from")
	}
	if c, changed := p.observe(requestSegments("system", []message.Message{msg("one"), msg("two")}, nil)); changed {
		t.Fatalf("appending is not a change: %+v", c)
	}
	c, changed := p.observe(requestSegments("system", []message.Message{msg("ONE"), msg("two")}, nil))
	if !changed || c.Segment != "message 1" {
		t.Fatalf("rewritten history not found: %+v %v", c, changed)
	}
	if before := len("system") + len(first[1].text); c.Offset < before || c.Offset >= before+len(first[2].text) {
		t.Fatalf("offset %d is not inside message 1 (starts at %d)", c.Offset, before)
	}
	c, changed = p.observe(requestSegments("syst3m", nil, nil))
	if !changed || c.Segment != "system prompt" || c.Offset != 4 {
		t.Fatalf("system prompt change: %+v %v", c, changed)
	}
}
