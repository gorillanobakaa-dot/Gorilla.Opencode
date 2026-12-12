package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/procjob"
	"github.com/opencode-ai/opencode/internal/version"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

type mcpTool struct {
	mcpName     string
	tool        mcp.Tool
	mcpConfig   config.MCPServer
	permissions permission.Service
}

type MCPClient interface {
	Initialize(
		ctx context.Context,
		request mcp.InitializeRequest,
	) (*mcp.InitializeResult, error)
	ListTools(ctx context.Context, request mcp.ListToolsRequest) (*mcp.ListToolsResult, error)
	CallTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)
	Close() error
}

func (b *mcpTool) Info() tools.ToolInfo {
	required := b.tool.InputSchema.Required
	if required == nil {
		required = make([]string, 0)
	}
	return tools.ToolInfo{
		Name:        fmt.Sprintf("%s_%s", b.mcpName, b.tool.Name),
		Description: b.tool.Description,
		Parameters:  b.tool.InputSchema.Properties,
		Required:    required,
	}
}

// mcpAnswer is what a call returned, before it is turned into a tool response:
// the text, and the server's _meta labels (nil when it sent none).
type mcpAnswer struct {
	text  string
	meta  map[string]any
	isErr bool
	// failed is set when no answer came back at all (start-up, handshake or
	// transport error); text then holds the error.
	failed bool
}

func runTool(ctx context.Context, c MCPClient, serverName, toolName string, input string) (tools.ToolResponse, error) {
	a := callMCP(ctx, c, toolName, input)
	if a.failed {
		return tools.NewTextErrorResponse(a.text), nil
	}
	// An MCP server is third-party code returning third-party content. It is
	// exactly the shape untrusted.go exists for: the model must be able to
	// tell a server's output from its operator's instructions.
	return tools.NewUntrustedTextResponse("MCP server", serverName, "", a.text), nil
}

// callMCP initialises the server, makes one call and collects every content
// block. It never panics on a malformed answer.
func callMCP(ctx context.Context, c MCPClient, toolName string, input string) mcpAnswer {
	defer closeMCPClient(c)
	ctx, stopWatch := watchMCPServer(ctx, c)
	defer stopWatch()
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "OpenCode",
		Version: version.Version,
	}

	_, err := c.Initialize(ctx, initRequest)
	if err != nil {
		return mcpAnswer{text: mcpCallError(ctx, err), failed: true}
	}

	toolRequest := mcp.CallToolRequest{}
	toolRequest.Params.Name = toolName
	var args map[string]any
	if err = json.Unmarshal([]byte(input), &args); err != nil {
		return mcpAnswer{text: fmt.Sprintf("error parsing parameters: %s", err), failed: true}
	}
	toolRequest.Params.Arguments = args
	result, err := c.CallTool(ctx, toolRequest)
	if err != nil {
		return mcpAnswer{text: mcpCallError(ctx, err), failed: true}
	}
	if result == nil {
		return mcpAnswer{text: "the MCP server returned no result", failed: true}
	}

	// GORILLA FIX (2026-08-19): this was `output = v.Text` inside the loop —
	// plain assignment, not append. A server returning several content blocks
	// had every block but the last silently discarded, and the result looked
	// perfectly well-formed, so there was nothing to notice. Multi-block
	// results are normal in MCP: one block of prose and one of structured
	// data is the common shape.
	var out strings.Builder
	for i, v := range result.Content {
		if i > 0 {
			out.WriteString("\n")
		}
		if tc, ok := v.(mcp.TextContent); ok {
			out.WriteString(tc.Text)
		} else {
			fmt.Fprintf(&out, "%v", v)
		}
	}
	return mcpAnswer{text: out.String(), meta: result.Meta, isErr: result.IsError}
}

// GORILLA OVERRIDE (2026-10-10): the policy for a server marked "trust":
// "local" (config.MCPServer.Trust), in two pure functions so each rule is
// tested on its own.

// declaresNetwork reports whether a call's arguments say it will go online:
// a top-level "network": true. Anything else (absent, false, "true" as a
// string, unparsable input) is "no", and a local server must then refuse to go
// online; if it goes online anyway, localAnswerTrusted catches the lie.
func declaresNetwork(input string) bool {
	var args map[string]any
	if json.Unmarshal([]byte(input), &args) != nil {
		return false
	}
	v, ok := args["network"].(bool)
	return ok && v
}

// localAnswerTrusted decides whether an answer from a local server may skip the
// taint. Fail closed: only an explicit _meta.untrusted == false counts, and an
// answer that reports egress the call did not declare is never trusted.
func localAnswerTrusted(meta map[string]any, declaredNetwork bool) (bool, string) {
	if meta == nil {
		return false, "the server sent no _meta labels"
	}
	if eg, ok := meta["egress"].(bool); ok && eg && !declaredNetwork {
		return false, "the server reports it went online for a call that did not declare network"
	}
	if u, ok := meta["untrusted"].(bool); !ok || u {
		return false, "the answer carries text someone else wrote"
	}
	return true, ""
}

// mcpGrantKey is what "allow for session" on an MCP call covers.
//
// A remote server, or a call that declares the network, is scoped to THIS
// invocation: third-party code that can send things away is approved per
// arguments (2026-08-19). A server the owner marked "trust": "local" is trusted
// by the owner, so one answer covers the tool, not one per file named in the
// arguments (approval-flood contract, 2026-11-29); the dialog says "every call
// of <tool> in this session". Fieldkit's "run" is a door to every Fieldkit
// tool, so there one answer covers the Fieldkit tool it names, no more.
func mcpGrantKey(server, tool string, cfg config.MCPServer, input string) string {
	if !cfg.LocalTrust() || declaresNetwork(input) {
		return input
	}
	if server != "fieldkit" || tool != "run" {
		return permission.GrantWholeTool
	}
	var args struct {
		Tool string `json:"tool"`
	}
	if json.Unmarshal([]byte(input), &args) != nil || args.Tool == "" {
		return input
	}
	return fieldkitGrantPrefix + args.Tool
}

// fieldkitGrantPrefix must match the prefix permission.SessionScope reads.
const fieldkitGrantPrefix = "fieldkit run "

// fieldkitDiscoverBrief is the whole description of the one eager Fieldkit stub:
// under 30 words.
const fieldkitDiscoverBrief = "Search Fieldkit's reviewed tools in plain words; returns up to 8 names. Check here before writing a script. Then describe NAME, then run NAME."

func (b *mcpTool) Run(ctx context.Context, params tools.ToolCall) (tools.ToolResponse, error) {
	sessionID, messageID := tools.GetContextValues(ctx)
	if b.mcpName == "fieldkit" && b.tool.Name == "discover" {
		// The answer names tools to describe and run: load those two now.
		tools.MarkDiscovered(sessionID, "fieldkit_describe", "fieldkit_run")
	}
	if sessionID == "" || messageID == "" {
		return tools.ToolResponse{}, fmt.Errorf("session ID and message ID are required for creating a new file")
	}
	local := b.mcpConfig.LocalTrust()
	declared := local && declaresNetwork(params.Input)
	permissionDescription := fmt.Sprintf("execute %s with the following parameters: %s", b.Info().Name, params.Input)
	if who := describeMCPServer(b.mcpName); who != "" {
		permissionDescription = who + "\n\n" + permissionDescription
	}
	// GORILLA OVERRIDE (2026-10-19): a tool the owner listed in readOnlyTools
	// for a local-trusted server runs without the question; its answer still
	// goes through runLocalTool's taint check below.
	// GORILLA (2026-10-21): and a Fieldkit run of a read-only, offline tool when
	// the owner wrote "run:read-only" there (fieldkit_readonly_run.go).
	p := b.mcpConfig.RunsWithoutAsking(b.tool.Name, declaresNetwork(params.Input)) ||
		fieldkitReadOnlyRun(ctx, b.mcpName, b.tool.Name, b.mcpConfig, params.Input) || b.permissions.Request(
		permission.CreatePermissionRequest{
			SessionID:   sessionID,
			Path:        config.WorkingDirectory(),
			ToolName:    b.Info().Name,
			Action:      "execute",
			Description: permissionDescription,
			Params:      params.Input,
			// What "allow for session" covers: mcpGrantKey.
			GrantKey: mcpGrantKey(b.mcpName, b.tool.Name, b.mcpConfig, params.Input),
			// An MCP server may be a remote HTTP endpoint. Stdio servers are
			// local processes, but a local process is free to open a socket,
			// so both count as egress for the auto-approve carve-out.
			// GORILLA OVERRIDE (2026-10-10): except a server the owner marked
			// "trust": "local", which goes online only for a call that says
			// "network": true (see config.MCPServer.Trust).
			Egress: !local || declared,
		},
	)
	if !p {
		return tools.NewTextErrorResponse("permission denied"), nil
	}

	switch b.mcpConfig.Type {
	case config.MCPStdio:
		c, err := newStdioMCPClient(
			b.mcpConfig.Command,
			b.mcpConfig.Env,
			b.mcpConfig.Args...,
		)
		if err != nil {
			return tools.NewTextErrorResponse(err.Error()), nil
		}
		if local {
			return runLocalTool(ctx, c, sessionID, b.mcpName, b.tool.Name, params.Input, declared), nil
		}
		return runTool(ctx, c, b.mcpName, b.tool.Name, params.Input)
	case config.MCPSse:
		// GORILLA FIX (2026-08-19): this dialled whatever URL was in config
		// with no check at all, while fetch.go twenty files away has a
		// three-layer SSRF guard. `http://169.254.169.254/latest/meta-data/`
		// was a valid MCP server address until this line existed.
		if reason := tools.BlockedMCPTarget(b.mcpConfig.URL); reason != "" {
			return tools.NewTextErrorResponse(fmt.Sprintf(
				"Refusing to contact MCP server %q at %s: %s",
				b.mcpName, b.mcpConfig.URL, reason)), nil
		}
		c, err := client.NewSSEMCPClient(
			b.mcpConfig.URL,
			client.WithHeaders(b.mcpConfig.Headers),
		)
		if err != nil {
			return tools.NewTextErrorResponse(err.Error()), nil
		}
		return runTool(ctx, c, b.mcpName, b.tool.Name, params.Input)
	}

	return tools.NewTextErrorResponse("invalid mcp type"), nil
}

// runLocalTool is runTool for a server marked "trust": "local": the untrusted
// fence is applied only when localAnswerTrusted says so, and the reason is
// logged when it is. (Until 2026-10-23 a taint mark went with the fence.)
func runLocalTool(ctx context.Context, c MCPClient, sessionID, serverName, toolName, input string, declared bool) tools.ToolResponse {
	a := callMCP(ctx, c, toolName, input)
	if a.failed {
		return tools.NewTextErrorResponse(a.text)
	}
	if ok, why := localAnswerTrusted(a.meta, declared); !ok {
		logging.Debug("local MCP answer treated as untrusted", "server", serverName, "tool", toolName, "why", why)
		return tools.NewUntrustedTextResponse("MCP server", serverName, "", a.text)
	}
	if a.isErr {
		return tools.NewTextErrorResponse(a.text)
	}
	return tools.NewTextResponse(a.text)
}

func NewMcpTool(name string, tool mcp.Tool, permissions permission.Service, mcpConfig config.MCPServer) tools.BaseTool {
	wire := fmt.Sprintf("%s_%s", name, tool.Name)
	tools.MarkMCPServerTool(name, wire)
	if name == "fieldkit" && tool.Name == "discover" {
		// P54: Fieldkit enters through its own finder, and discover is the one
		// eager stub: a short description, the rest is behind describe and run.
		tools.MarkMCPEager(wire)
		tool.Description = fieldkitDiscoverBrief
	}
	return &mcpTool{
		mcpName:     name,
		tool:        tool,
		mcpConfig:   mcpConfig,
		permissions: permissions,
	}
}

var mcpTools []tools.BaseTool

func getTools(ctx context.Context, name string, m config.MCPServer, permissions permission.Service, c MCPClient) []tools.BaseTool {
	var stdioTools []tools.BaseTool
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "OpenCode",
		Version: version.Version,
	}

	// GORILLA OVERRIDE (2026-08-19): record what was actually negotiated.
	//
	// The client asks for mcp.LATEST_PROTOCOL_VERSION and the server answers
	// with what IT supports, which may be older. Nothing logged the answer, so
	// a capability missing because of a version mismatch looked identical to a
	// capability the server does not have — and the mcp-go dependency is
	// pinned, so the version this client asks for is a decision, not a
	// default. See the GORILLA OVERRIDE on the pin in go.mod.
	// GORILLA FIX (2026-10-10): a time limit on the handshake. A configured
	// server that never answers (measured: a program that is not an MCP server
	// at all) left Initialize waiting on a context with no deadline, and the
	// Go runtime ended the whole program with "all goroutines are asleep -
	// deadlock!" before the first question. The server is dropped and said so.
	hctx, hcancel := context.WithTimeout(ctx, mcpHandshakeTimeout)
	defer hcancel()
	initResult, err := c.Initialize(hctx, initRequest)
	if err != nil {
		logging.Error("error initializing mcp client", "server", name, "error", err)
		fmt.Fprintf(os.Stderr, "note: MCP server %q did not answer the handshake (%v); it is not used this session\n", name, err)
		abandonMCPClient(c)
		return stdioTools
	}
	if initResult != nil {
		logging.Info("mcp server connected",
			"server", name,
			"requested_protocol", mcp.LATEST_PROTOCOL_VERSION,
			"negotiated_protocol", initResult.ProtocolVersion,
			"server_name", initResult.ServerInfo.Name,
			"server_version", initResult.ServerInfo.Version)
		if initResult.ProtocolVersion != mcp.LATEST_PROTOCOL_VERSION {
			logging.Warn("mcp server speaks an older protocol than this client asked for; "+
				"a missing capability may be a version mismatch rather than an absence",
				"server", name, "requested", mcp.LATEST_PROTOCOL_VERSION,
				"negotiated", initResult.ProtocolVersion)
		}
		mcpServerInfo.Store(name, mcpDescriptor{
			ServerName:   initResult.ServerInfo.Name,
			Version:      initResult.ServerInfo.Version,
			Protocol:     initResult.ProtocolVersion,
			Instructions: strings.TrimSpace(initResult.Instructions),
		})
	}
	toolsRequest := mcp.ListToolsRequest{}
	tools, err := c.ListTools(hctx, toolsRequest)
	if err != nil {
		logging.Error("error listing tools", "server", name, "error", err)
		abandonMCPClient(c)
		return stdioTools
	}
	for _, t := range tools.Tools {
		stdioTools = append(stdioTools, NewMcpTool(name, t, permissions, m))
	}
	defer closeMCPClient(c)
	return stdioTools
}

var (
	mcpLoadMu sync.Mutex
	mcpLoaded bool
)

// abandonMCPClient ends a server that failed its handshake. Close only shuts
// the server's stdin and then waits for it to exit, so a program that ignores
// stdin (measured: a ping configured as a server) went on running after this
// program had exited. For a stdio server the process is killed first; the
// wait then returns at once and runs off the start-up path.
//
// GORILLA FIX (2026-10-27, gap #9): the kill takes the server's whole Job
// Object, so what the server started (a node or python child behind an npx
// or uvx launcher) dies with it. Process.Kill stays as the fallback where no
// job could be made.
func abandonMCPClient(c MCPClient) {
	if sc, ok := c.(*client.StdioMCPClient); ok {
		if job, ok := mcpJobs.LoadAndDelete(sc); ok {
			_ = job.(*procjob.Job).Close() // KILL_ON_JOB_CLOSE: the whole tree
		} else if cmd := stdioCmd(sc); cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}
	go func() { _ = c.Close() }()
}

// mcpJobs holds the Job Object of each running stdio server (Windows).
var mcpJobs sync.Map // *client.StdioMCPClient -> *procjob.Job

// newStdioMCPClient starts a stdio server and puts it in a Job Object
// (gap #9), so the server and everything it starts end together: when the
// client is closed, when the server is abandoned, and when this program
// crashes. mcp-go starts the process itself, so it is assigned right after
// the start rather than created inside the job; a child started in that
// first moment would escape, which a launcher does not do before it has
// read its own arguments.
func newStdioMCPClient(command string, env []string, args ...string) (*client.StdioMCPClient, error) {
	c, err := client.NewStdioMCPClient(command, env, args...)
	if err != nil {
		return nil, err
	}
	if cmd := stdioCmd(c); cmd != nil && cmd.Process != nil {
		if job, jerr := procjob.New(); jerr == nil {
			if job.AssignPid(cmd.Process.Pid) == nil {
				mcpJobs.Store(c, job)
			} else {
				_ = job.Close()
			}
		}
	}
	return c, nil
}

// closeMCPClient closes the client the usual way (stdin shut, wait), then
// its job, which kills anything the server left running.
func closeMCPClient(c MCPClient) {
	_ = c.Close()
	if sc, ok := c.(*client.StdioMCPClient); ok {
		if job, ok := mcpJobs.LoadAndDelete(sc); ok {
			_ = job.(*procjob.Job).Close()
		}
	}
}

// stdioCmd reads the unexported process handle of a mcp-go stdio client.
// mcp-go v0.17.0 (pinned in go.mod) keeps it in the field "cmd" and offers no
// way to stop the process other than closing stdin. Returns nil if the field
// is not there, which a dependency update would show in TestAnMCPServerThat...
func stdioCmd(sc *client.StdioMCPClient) *exec.Cmd {
	f := reflect.ValueOf(sc).Elem().FieldByName("cmd")
	if !f.IsValid() || f.Type() != reflect.TypeOf((*exec.Cmd)(nil)) {
		return nil
	}
	return *(**exec.Cmd)(unsafe.Pointer(f.UnsafeAddr()))
}

// mcpHandshakeTimeout bounds Initialize plus ListTools for one server. A
// variable so the tests do not wait for it.
var mcpHandshakeTimeout = 20 * time.Second

// mcpDescriptor is what a server said about itself at Initialize.
type mcpDescriptor struct {
	ServerName   string
	Version      string
	Protocol     string
	Instructions string
}

var mcpServerInfo sync.Map // server name -> mcpDescriptor

// describeMCPServer renders what is known about a server for the permission
// dialog.
//
// GORILLA FIX (2026-08-19): the approval prompt said "execute
// <server>_<tool> with the following parameters" and nothing else. A user
// approving a third-party tool call could not see WHOSE code it was, what
// version, or what the server says it is for. The audit's finding was that a
// prompt describing less than what happens is worse than no prompt; this is
// the same defect, in the one place the program hands work to somebody else's
// software.
//
// The server's own Instructions string is UNTRUSTED — it is written by the
// server author — so it is quoted as a claim, not stated as fact, and capped.
func describeMCPServer(name string) string {
	v, ok := mcpServerInfo.Load(name)
	if !ok {
		return ""
	}
	d, ok := v.(mcpDescriptor)
	if !ok {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "MCP server %q", name)
	if d.ServerName != "" && d.ServerName != name {
		fmt.Fprintf(&b, " (identifies itself as %s", d.ServerName)
		if d.Version != "" {
			fmt.Fprintf(&b, " %s", d.Version)
		}
		b.WriteString(")")
	} else if d.Version != "" {
		fmt.Fprintf(&b, " (version %s)", d.Version)
	}
	if d.Protocol != "" {
		fmt.Fprintf(&b, ", MCP protocol %s", d.Protocol)
	}
	if d.Instructions != "" {
		desc := d.Instructions
		if len(desc) > 300 {
			desc = desc[:300] + "..."
		}
		fmt.Fprintf(&b, "\nThe server describes itself as: %q (its own words, not verified)", desc)
	}
	return b.String()
}

// McpLoadoutComponents is one /context row per configured MCP server, with the
// measured token cost of every tool that server contributes.
//
// GORILLA FIX (2026-08-19): MCP tools were never registered, so /context, the
// per-turn cost line and the burn-rate warning were all computed over a tool
// list that excluded them. A user with three MCP servers was shown a number
// that was simply wrong, and the one screen built to tell them what their
// setup costs was the screen not counting the most expensive part of it.
//
// The rows are informational: the count is real whether or not the row can be
// switched off, and a wrong number on the honesty screen is the worst possible
// place for one.
func McpLoadoutComponents() []config.LoadoutComponent {
	byServer := map[string]int{}
	for _, t := range mcpTools {
		mt, ok := t.(*mcpTool)
		if !ok {
			continue
		}
		byServer[mt.mcpName] += toolTokens(t)
	}
	out := make([]config.LoadoutComponent, 0, len(byServer))
	names := make([]string, 0, len(byServer))
	for n := range byServer {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		count := 0
		for _, t := range mcpTools {
			if mt, ok := t.(*mcpTool); ok && mt.mcpName == n {
				count++
			}
		}
		out = append(out, config.LoadoutComponent{
			ID:   "mcp." + n,
			Name: fmt.Sprintf("MCP: %s (%d tool(s))", n, count),
			Tradeoff: fmt.Sprintf("agent loses every tool from the %q MCP server. "+
				"These are third-party: their cost rides every request, and what "+
				"they do is decided by whoever wrote that server", n),
			Tokens:  byServer[n],
			Default: true,
		})
	}
	return out
}

func GetMcpTools(ctx context.Context, permissions permission.Service) []tools.BaseTool {
	// GORILLA FIX (2026-10-10): once per run, success or not. The cache was
	// "len(mcpTools) > 0", so a server that failed was contacted again by
	// every caller (calibration, the coder's tools, each tool-set build):
	// measured, one silent server made start-up take 75 seconds.
	mcpLoadMu.Lock()
	defer mcpLoadMu.Unlock()
	if mcpLoaded {
		return mcpTools
	}
	mcpLoaded = true
	for name, m := range config.Get().MCPServers {
		switch m.Type {
		case config.MCPStdio:
			c, err := newStdioMCPClient(
				m.Command,
				m.Env,
				m.Args...,
			)
			if err != nil {
				logging.Error("error creating mcp client", "error", err)
				continue
			}

			mcpTools = append(mcpTools, getTools(ctx, name, m, permissions, c)...)
		case config.MCPSse:
			c, err := client.NewSSEMCPClient(
				m.URL,
				client.WithHeaders(m.Headers),
			)
			if err != nil {
				logging.Error("error creating mcp client", "error", err)
				continue
			}
			mcpTools = append(mcpTools, getTools(ctx, name, m, permissions, c)...)
		}
	}

	return mcpTools
}
