package agent

// F28b and F16: capture what is actually sent to the model, so two questions
// can be answered from a recording instead of from reading code:
//
//   - which Linux cues does a small model see on Windows (F28b)? The record
//     lists every one with where it sits (system prompt, or which tool).
//   - how big is each request, turn by turn (F16)? System, tool schemas and
//     history are counted separately, so a slow first reply can be tied to
//     prompt size, not guessed.
//
// OFF BY DEFAULT. It runs only when GORILLA_CAPTURE_REQUEST names a local file;
// each request appends one JSON line to it. Nothing is sent anywhere, no model
// is called, and the file holds the prompt text, so it stays on this machine:
// a value that looks like a URL is refused.

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/llm/prompt"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/message"
)

const captureEnv = "GORILLA_CAPTURE_REQUEST"

// linuxCue is one thing a model on Windows might read as "this is Linux".
var linuxCues = regexp.MustCompile(`(?i)(/tmp\b|\bbash\b|\bsudo\b|\bapt(?:-get)?\b|\bchmod\b|~/|&&|\bls -la?\b|\bgrep\b|\bmkdir -p\b|\bwhich\b|\bhead -|/usr/|/home/|\bcat\b|\brm -rf\b)`)

// Cue says where a cue was found and the words around it.
type Cue struct {
	Where   string `json:"where"`
	Cue     string `json:"cue"`
	Context string `json:"context"`
}

// CaptureRecord is one line of the capture file.
type CaptureRecord struct {
	Time         string           `json:"time"`
	Session      string           `json:"session"`
	Agent        string           `json:"agent"`
	Model        string           `json:"model"`
	System       string           `json:"system"`
	Tools        []tools.ToolInfo `json:"tools"`
	SystemChars  int              `json:"system_chars"`
	ToolChars    int              `json:"tool_schema_chars"`
	HistoryChars int              `json:"history_chars"`
	HistoryCount int              `json:"history_messages"`
	ApproxTokens int              `json:"approx_prompt_tokens"`
	LinuxCues    []Cue            `json:"linux_cues"`
}

func captureTarget() string {
	p := strings.TrimSpace(os.Getenv(captureEnv))
	if p == "" || strings.Contains(p, "://") {
		return ""
	}
	return p
}

// buildCapture makes the record. Pure, so it is testable without a provider.
func buildCapture(session, agentName, model, system string, sent []tools.BaseTool, history []message.Message, now time.Time) CaptureRecord {
	rec := CaptureRecord{
		Time: now.UTC().Format(time.RFC3339), Session: session, Agent: agentName, Model: model,
		System: system, SystemChars: len(system), HistoryCount: len(history),
	}
	rec.LinuxCues = append(rec.LinuxCues, findCues("system prompt", system)...)
	for _, t := range sent {
		info := t.Info()
		rec.Tools = append(rec.Tools, info)
		if b, err := json.Marshal(info); err == nil {
			rec.ToolChars += len(b)
		}
		rec.LinuxCues = append(rec.LinuxCues, findCues("tool "+info.Name+" description", info.Description)...)
	}
	for _, m := range history {
		rec.HistoryChars += len(m.Content().String())
		for _, tc := range m.ToolCalls() {
			rec.HistoryChars += len(tc.Input)
		}
		for _, tr := range m.ToolResults() {
			rec.HistoryChars += len(tr.Content)
		}
	}
	rec.ApproxTokens = (rec.SystemChars + rec.ToolChars + rec.HistoryChars) / 4
	return rec
}

func findCues(where, text string) []Cue {
	var out []Cue
	for _, loc := range linuxCues.FindAllStringIndex(text, -1) {
		a, b := loc[0], loc[1]
		from, to := a-30, b+30
		if from < 0 {
			from = 0
		}
		if to > len(text) {
			to = len(text)
		}
		out = append(out, Cue{Where: where, Cue: text[a:b], Context: strings.Join(strings.Fields(text[from:to]), " ")})
	}
	return out
}

// captureRequest appends one record when capture is switched on. It never
// fails the turn: a write error is dropped, the request goes ahead.
func captureRequest(agentName config.AgentName, model models.Model, session string, history []message.Message, sent []tools.BaseTool) {
	path := captureTarget()
	if path == "" {
		return
	}
	rec := buildCapture(session, string(agentName), string(model.ID), prompt.GetAgentPromptFor(agentName, model), sent, history, time.Now())
	line, err := json.Marshal(rec)
	if err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}
