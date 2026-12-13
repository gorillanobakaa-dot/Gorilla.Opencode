package agent

// GORILLA (2026-10-21): the owner's own rule for running Fieldkit's read-only
// tools without the question.
//
// MEASURED 2026-10-19: every fieldkit run of a read-only tool asked, so a
// search through Fieldkit was a stream of approvals. This is the OWNER's road
// around it:
//
//   - The owner writes "run:read-only" into the fieldkit server's readOnlyTools
//     in config.json. Folder settings cannot set mcpServers, so no project can.
//   - Only for a server marked "trust": "local", and only for a call that does
//     not declare "network": true. Fieldkit itself refuses a tool that goes
//     online unless the call declares it.
//   - Only for a tool the server's own "describe" calls read-only, asked at the
//     time of the call (2026-11-29: until then a catalogue.json frozen into this
//     program decided, so a tool added to Fieldkit later asked every time). The
//     server is the one the owner already trusts to run the tool. No answer, an
//     error or a recipe asks.
//
// The answer still goes through runLocalTool's taint check.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
)

// readOnlyRunRule is the readOnlyTools entry that turns this on.
const readOnlyRunRule = "run:read-only"

// describeTimeout bounds the question put to the server before a run.
const describeTimeout = 20 * time.Second

// describeFieldkitTool asks the server for its card of one tool. A variable so
// tests answer without a server.
var describeFieldkitTool = func(ctx context.Context, cfg config.MCPServer, id string) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, describeTimeout)
	defer cancel()
	query, err := json.Marshal(map[string]string{"tool": id})
	if err != nil {
		return "", false
	}
	c, err := newStdioMCPClient(cfg.Command, cfg.Env, cfg.Args...)
	if err != nil {
		return "", false
	}
	a := callMCP(ctx, c, "describe", string(query))
	return a.text, !a.failed && !a.isErr
}

// describedReadOnly reads the second line of a describe answer,
// "trust: <t>; safety: <s>". Later lines carry free text and are not read.
func describedReadOnly(answer string) bool {
	lines := strings.SplitN(answer, "\n", 3)
	if len(lines) < 2 {
		return false
	}
	card := strings.TrimSpace(lines[1])
	return strings.HasPrefix(card, "trust: ") && !strings.HasPrefix(card, "trust: recipe") &&
		strings.HasSuffix(card, "; safety: read-only")
}

// fieldkitReadOnlyRun reports whether this call is a Fieldkit run the owner's
// rule lets through without asking. Fail closed on everything else.
func fieldkitReadOnlyRun(ctx context.Context, server, tool string, cfg config.MCPServer, input string) bool {
	if server != "fieldkit" || tool != "run" || !cfg.RunsWithoutAsking(readOnlyRunRule, declaresNetwork(input)) {
		return false
	}
	var args struct {
		Tool string `json:"tool"`
	}
	if json.Unmarshal([]byte(input), &args) != nil || args.Tool == "" {
		return false
	}
	answer, ok := describeFieldkitTool(ctx, cfg, args.Tool)
	return ok && describedReadOnly(answer)
}

// RunFieldkitReadOnly runs one Fieldkit tool for the person (/fieldkit run),
// only when the server's own card says it changes nothing. Anything else is
// refused: the model's fieldkit_run asks first, this road never does.
func RunFieldkitReadOnly(ctx context.Context, id string) (string, error) {
	cfg := config.Get()
	if cfg == nil {
		return "", errors.New("no configuration")
	}
	server, ok := cfg.MCPServers["fieldkit"]
	if !ok {
		return "", errors.New("the Fieldkit server is not set up (mcpServers.fieldkit in config.json)")
	}
	card, ok := describeFieldkitTool(ctx, server, id)
	if !ok || !describedReadOnly(card) {
		return "", fmt.Errorf("%s is not a read-only tool, so /fieldkit does not run it; ask the model, which asks you first", id)
	}
	return runFieldkitTool(ctx, server, id)
}

// runFieldkitTool makes the run call; a variable so tests answer without a server.
var runFieldkitTool = func(ctx context.Context, cfg config.MCPServer, id string) (string, error) {
	query, err := json.Marshal(map[string]string{"tool": id})
	if err != nil {
		return "", err
	}
	c, err := newStdioMCPClient(cfg.Command, cfg.Env, cfg.Args...)
	if err != nil {
		return "", err
	}
	a := callMCP(ctx, c, "run", string(query))
	if a.failed || a.isErr {
		return "", errors.New(a.text)
	}
	return a.text, nil
}
