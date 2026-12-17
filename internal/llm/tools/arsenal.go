package tools

// GORILLA (G6.1): /arsenal is a dialog for the person, so a model never learned
// what this computer has: it said it could not read images while tesseract sat
// installed. This tool reads the same manifest as the dialog. It installs
// nothing; offer only words the command for the person.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/opencode-ai/opencode/internal/arsenal"
)

// ArsenalToolName is the arsenal tool's wire name.
const ArsenalToolName = "arsenal"

type arsenalTool struct {
	// probe answers which entries are on this machine; a test imagines one.
	probe func(arsenal.Manifest) (arsenal.PackageManager, map[string]arsenal.Status)
}

// NewArsenalTool builds the arsenal tool.
func NewArsenalTool() BaseTool { return arsenalTool{probe: arsenal.DetectAll} }

// Summary is the arsenal tool's line in the system prompt's tool table.
func (arsenalTool) Summary() string { return "Helper programs: what is here, what is missing" }

func (arsenalTool) Info() ToolInfo {
	return ToolInfo{
		Name: ArsenalToolName,
		Description: "Helper programs on this computer (OCR, video, images, search ...). " +
			"list: what is installed and what is not. need: find the program for a job. " +
			"offer: the command that adds a missing one, to show the person. Installs nothing.",
		Parameters: map[string]any{
			"action": map[string]any{"type": "string", "enum": []string{"list", "need", "offer"}},
			"query":  map[string]any{"type": "string", "description": "need: the job, e.g. read text in images; offer: the id"},
		},
		Required: []string{"action"},
	}
}

func (t arsenalTool) Run(_ context.Context, call ToolCall) (ToolResponse, error) {
	var p struct{ Action, Query string }
	if err := json.Unmarshal([]byte(call.Input), &p); err != nil {
		return NewTextErrorResponse("bad arguments: " + err.Error()), nil
	}
	m, err := arsenal.Load()
	if err != nil {
		return NewTextErrorResponse("cannot read the helper manifest: " + err.Error()), nil
	}
	m = arsenal.ForPlatform(m)
	pm, status := t.probe(m)
	var entries []arsenal.Entry
	for _, s := range m.Series {
		entries = append(entries, s.Entries...)
	}
	state := func(e arsenal.Entry) string {
		st := status[e.ID]
		switch {
		case st.Present && st.OffPath:
			return "installed at " + strings.Join(st.Found, ", ")
		case st.Present:
			return "installed: " + strings.Join(st.Found, ", ")
		case st.Partial():
			return "partly installed, missing " + strings.Join(st.Missing, ", ")
		}
		return "missing"
	}

	var b strings.Builder
	switch p.Action {
	case "list":
		for _, e := range entries {
			fmt.Fprintf(&b, "%s (%s): %s\n", e.ID, e.Title, state(e))
		}
	case "need":
		words := strings.Fields(strings.ToLower(p.Query))
		for _, e := range entries {
			text := strings.ToLower(e.ID + " " + e.Title + " " + e.Teaches + " " + strings.Join(e.Unlocks, " "))
			hits := 0
			for _, w := range words {
				if len(w) > 2 && strings.Contains(text, w) {
					hits++
				}
			}
			if hits > 0 && hits*2 >= len(words) {
				fmt.Fprintf(&b, "%s (%s): %s. Gives: %s\n", e.ID, e.Title, state(e), strings.Join(e.Unlocks, "; "))
			}
		}
		if b.Len() == 0 {
			b.WriteString("nothing in the manifest matches; action=list shows all of it\n")
		}
	case "offer":
		for _, e := range entries {
			if !strings.EqualFold(e.ID, strings.TrimSpace(p.Query)) {
				continue
			}
			if status[e.ID].Present {
				return NewTextResponse(e.ID + " is already " + state(e)), nil
			}
			if arsenal.Never(e.ID) {
				return NewTextResponse("The person said never to " + e.Title + ": do not ask again; work without it."), nil
			}
			o, ok := arsenal.NewOffer(e, pm)
			if !ok {
				return NewTextResponse(e.ID + ": " + arsenal.UnavailableNote(e, pm)), nil
			}
			arsenal.Ask(o)
			return NewTextResponse(fmt.Sprintf(
				"%s is missing. The person is asked on screen whether to install it; do not run the command yourself. "+
					"If there is no screen, show them what it gives (%s) and this command:\n%s",
				o.Title, o.Gives, strings.Join(o.Commands, "\n"))), nil
		}
		return NewTextErrorResponse("no helper with id " + p.Query + "; action=list shows the ids"), nil
	default:
		return NewTextErrorResponse("action must be list, need or offer"), nil
	}
	return NewTextResponse(strings.TrimRight(b.String(), "\n")), nil
}
