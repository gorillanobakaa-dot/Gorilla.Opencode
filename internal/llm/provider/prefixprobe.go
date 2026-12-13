package provider

// GORILLA OVERRIDE (2026-12-13, plan G1.6): a server with a prompt cache reuses
// only the part of a request that is byte for byte the same as the last one.
// LM Studio reported f_sim_best = 0.237 and nothing here could say what had
// changed. This compares each request with the previous one and logs where they
// first differ. Nothing leaves the machine.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/message"
)

type prefixSegment struct{ name, text string }

type prefixProbe struct {
	mu   sync.Mutex
	prev []prefixSegment
}

// prefixChange is where a request stopped matching the one before it.
type prefixChange struct {
	Segment string // "system prompt", "tools" or "message N"
	Offset  int    // first differing byte, counted from the start of the request
	Total   int    // bytes of the previous request
}

// requestSegments serializes a request in the order a chat template lays it
// out: system prompt, tools, then the history.
func requestSegments(system string, msgs []message.Message, toolset []tools.BaseTool) []prefixSegment {
	infos := make([]tools.ToolInfo, len(toolset))
	for i, t := range toolset {
		infos[i] = t.Info()
	}
	schema, _ := json.Marshal(infos)
	out := []prefixSegment{{"system prompt", system}, {"tools", string(schema)}}
	for i, m := range msgs {
		text := string(m.Role)
		for _, p := range m.Parts {
			switch p.(type) {
			case message.Finish, message.ReasoningContent:
				continue // never re-sent
			}
			b, _ := json.Marshal(p)
			text += string(b)
		}
		out = append(out, prefixSegment{fmt.Sprintf("message %d", i+1), text})
	}
	return out
}

// observe records this request and reports where the previous one stopped
// being its prefix. ok is false when the history only grew.
func (p *prefixProbe) observe(next []prefixSegment) (change prefixChange, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	prev := p.prev
	p.prev = next
	for _, s := range prev {
		change.Total += len(s.text)
	}
	for i, s := range prev {
		var now string
		if i < len(next) {
			now = next[i].text
		}
		if now == s.text {
			change.Offset += len(s.text)
			continue
		}
		n := 0
		for n < len(s.text) && n < len(now) && s.text[n] == now[n] {
			n++
		}
		change.Offset += n
		change.Segment = s.name
		return change, true
	}
	return change, false
}

// probePrefix logs the stable prefix of this request (hash) and, when earlier
// bytes changed, where the server's cache stops being usable.
func (p *baseProvider[C]) probePrefix(msgs []message.Message, toolset []tools.BaseTool) {
	segs := requestSegments(p.options.systemMessage, msgs, toolset)
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(segs[0].text+segs[1].text)))[:12]
	if c, changed := p.probe.observe(segs); changed {
		logging.Info("request prefix changed, the server re-reads from there",
			"segment", c.Segment, "first_differing_byte", c.Offset, "of", c.Total, "system_tools_hash", hash)
		return
	}
	logging.Debug("request prefix stable", "system_tools_hash", hash)
}
