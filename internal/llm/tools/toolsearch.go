// GORILLA (2026-09-02): deferred tool loading, and the search tool that finds them.
//
// THE PROBLEM. Every tool's JSON schema is sent on EVERY turn. Gorilla's
// fourteen tools cost 9,733 tokens before the user has typed anything, and the
// bill repeats for the life of the conversation. Adding tools makes the agent
// more capable and every single turn more expensive, which is a bad trade to be
// forced into: the tools worth having are usually the specialised ones nobody
// needs twice in a row.
//
// THE MECHANISM. Most tools are DEFERRED: the model is told they exist, in one
// line each, but their schemas are withheld. One tool is never deferred --
// tool_search -- and when the model finds it needs a capability it has not got,
// it searches, the schema is loaded, and it stays loaded for the rest of the
// session.
//
// WHY THIS IS CLIENT-SIDE, which is the part that differs from Anthropic's API.
//
// The Claude API implements this SERVER-side: you send every schema on every
// request and set defer_loading, and the API decides what enters the model's
// context. That is elegant and it is unavailable to most of this program's
// users, because Gorilla talks to llama.cpp, LM Studio, Ollama and any
// OpenAI-compatible endpoint, none of which have the feature. Deferring there
// means genuinely NOT SENDING the schema -- the saving has to happen on this
// side of the wire.
//
// So the filter sits above every provider, on the []BaseTool slice the agent
// hands over, and works identically for Anthropic, OpenAI, Gemini and a local
// GGUF. One implementation, five providers, no provider-specific code.
//
// WHAT THIS COSTS, stated plainly because it is not free. Discovery is a round
// trip: the model searches, gets an answer, then calls the tool. On a local
// model at 40 tokens/second that is real seconds, and a small model may not
// reliably notice it lacks a capability at all. That is why the everyday tools
// -- bash, edit, view, write, find -- are NEVER deferred. A model that never
// searches can still do the whole job; it just cannot review code or port a
// patch until it asks.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

const ToolSearchToolName = "tool_search"

// minSearchScore is the relevance floor below which a match is treated as no
// match. See the measurement in searchCatalogue.
const scoreFloor = 1.2

// deferredByDefault names the tools withheld until asked for.
//
// The split is by FREQUENCY, not by importance. Everything needed to read,
// write and run code stays loaded, because that is most turns and because a
// model that has to search before it can edit a file is worse than one that
// costs more. What is deferred is specialised: valuable when wanted, dead
// weight the rest of the time.
var deferredByDefault = map[string]bool{
	BashOutputToolName: true, // P148: read a background command; named in bash's own results
	BashStopToolName:   true, // P148: end one, only on request
	ReviewToolName:    true, // 759 tokens, used on demand
	PatchPortToolName: true, // 734, kernel and Firefox work only
	BioDataToolName:   true, // 506, a minority of users ever
	SparseToolName:    true, // 340, kernel only
	WebSearchToolName: true, // 846
	FetchToolName:     true, // 789
	// The sub-agent tool. Its constant lives in the agent package, which
	// imports this one, so the name is written out rather than imported --
	// the alternative is an import cycle. Guarded by a test that fails if the
	// two ever disagree.
	"agent": true,
	// GORILLA (2026-10-21): the forensics pair, used on demand.
	BinaryInspectToolName: true,
	ArchiveToolName:       true,
	ConvertToolName:       true, // document to Markdown, used on demand
	RepomapToolName:       true, // code map, one catalogue line until asked for
	// GORILLA FIX (2026-11-29): only bash, edit, view, write, find, patch, files and tool_search
	// ride every turn. Everything else is one catalogue line until searched:
	// on a 4 tok/s local model or a satellite link each schema is minutes.
	DiagnosticsToolName: true,
	PeersToolName:       true,
	SendMessageToolName: true,
	UsageToolName:       true,
	ArsenalToolName:     true,
	WindowsToolName:     true,
	"research":          true,
	// GORILLA (2026-12-12, P54): the cost of the tool list is CONSTANT. Only
	// bash, edit and view (and tool_search) carry a schema on every turn;
	// everything else, find, write, patch and files included, is a stub (one
	// catalogue line) until the model asks for it.
	FindToolName:  true,
	WriteToolName: true,
	PatchToolName: true,
	FilesToolName: true,
}

// mcpDeferred holds MCP tool names: every MCP tool is deferred, since one
// server alone can add thousands of schema tokens to every turn.
var (
	mcpDeferredMu sync.RWMutex
	mcpDeferred   = map[string]bool{}
	// mcpServerOf maps a deferred MCP tool name to its server, so the catalogue
	// can carry ONE line per server instead of one per tool (P54).
	mcpServerOf = map[string]string{}
)

// MarkMCPDeferrable registers an MCP tool name as deferred.
func MarkMCPDeferrable(name string) { MarkMCPServerTool("", name) }

// MarkMCPServerTool registers an MCP tool as deferred and records its server.
func MarkMCPServerTool(server, name string) {
	mcpDeferredMu.Lock()
	mcpDeferred[name] = true
	if server != "" {
		mcpServerOf[name] = server
	}
	mcpDeferredMu.Unlock()
}

// MarkMCPEager makes an MCP tool a stub that is always sent (Fieldkit's
// discover): it is the one entry the model needs on every turn.
func MarkMCPEager(name string) {
	mcpDeferredMu.Lock()
	delete(mcpDeferred, name)
	delete(mcpServerOf, name)
	mcpDeferredMu.Unlock()
}

// NeverDeferred are the tools that must always be present, whatever else
// happens. tool_search is here for the obvious reason -- deferring the thing
// that undefers everything else leaves no way back in. The Claude API rejects
// that configuration outright with "At least one tool must have
// defer_loading=false", and the same reasoning applies to a local model that
// would simply have nothing to call.
var NeverDeferred = map[string]bool{
	ToolSearchToolName: true,
}

// ── discovery state, per session ────────────────────────────────────────────
//
// Session-scoped rather than global: two conversations should not silently
// inherit each other's discoveries, and a fresh session should start cheap
// again. Keyed by session id, cleared when a session is cleared.

var (
	discoveredMu sync.RWMutex
	discovered   = map[string]map[string]bool{}
	// discoveredOrder is the order each session found its tools in: the tools
	// array grows at its END in that order, so a later discovery never moves an
	// earlier one and the local server's cached prefix survives (P54).
	discoveredOrder = map[string][]string{}
)

// MarkDiscovered records that a session may now use a tool.
func MarkDiscovered(sessionID string, names ...string) {
	if sessionID == "" {
		return
	}
	discoveredMu.Lock()
	defer discoveredMu.Unlock()
	set := discovered[sessionID]
	if set == nil {
		set = map[string]bool{}
		discovered[sessionID] = set
	}
	for _, n := range names {
		if !set[n] {
			discoveredOrder[sessionID] = append(discoveredOrder[sessionID], n)
		}
		set[n] = true
	}
}

// IsDiscovered reports whether a session has already loaded a tool.
func IsDiscovered(sessionID, name string) bool {
	discoveredMu.RLock()
	defer discoveredMu.RUnlock()
	return discovered[sessionID][name]
}

// DiscoveredCount is what a status line or a test can ask for.
func DiscoveredCount(sessionID string) int {
	discoveredMu.RLock()
	defer discoveredMu.RUnlock()
	return len(discovered[sessionID])
}

// ForgetSession drops a session's discoveries. Called when a conversation is
// cleared, so /clear really does start from the cheap state again.
func ForgetSession(sessionID string) {
	discoveredMu.Lock()
	delete(discovered, sessionID)
	delete(discoveredOrder, sessionID)
	discoveredMu.Unlock()
	lastQueryMu.Lock()
	delete(lastQuery, sessionID)
	lastQueryMu.Unlock()
}

// lastQuery remembers what a session searched for most recently, so an
// identical repeat can be recognised.
//
// A model that searches, misses, and searches the SAME thing again is stuck.
// Observed on Gemma 4 E2B: it searched for its task subject ("official Go
// release notes for generics"), missed, repeated the query word for word,
// then told the user the capability did not exist -- while web_search sat in
// the miss message it had just been shown twice. Two wasted round trips and a
// wrong answer.
var (
	lastQueryMu sync.Mutex
	lastQuery   = map[string]string{}
)

// repeatedQuery reports whether this session just asked the same thing, and
// records the query either way.
func repeatedQuery(sessionID, q string) bool {
	if sessionID == "" {
		return false
	}
	q = strings.ToLower(strings.TrimSpace(q))
	lastQueryMu.Lock()
	defer lastQueryMu.Unlock()
	same := lastQuery[sessionID] == q
	lastQuery[sessionID] = q
	return same
}

// IsDeferrable reports whether a tool is withheld by default.
func IsDeferrable(name string) bool {
	if NeverDeferred[name] {
		return false
	}
	if deferredByDefault[name] {
		return true
	}
	mcpDeferredMu.RLock()
	defer mcpDeferredMu.RUnlock()
	return mcpDeferred[name]
}

// IsDeferrableLocked is IsDeferrable for a caller already holding mcpDeferredMu.
func IsDeferrableLocked(name string) bool {
	if NeverDeferred[name] {
		return false
	}
	return deferredByDefault[name] || mcpDeferred[name]
}

// maxSearchHits caps what one keyword search loads (plan G2.3).
const maxSearchHits = 3

// stubWords caps a stub line: name plus about twelve words, no schema.
const stubWords = 12

// StubLine is the one-line stub of a tool: its first sentence cut to about
// twelve words.
func StubLine(t BaseTool) string {
	w := strings.Fields(firstSentence(firstParagraph(t.Info().Description)))
	if len(w) > stubWords {
		w = append(w[:stubWords], "...")
	}
	return strings.Join(w, " ")
}

// VisibleTools filters a toolset down to what this session should actually be
// sent: everything non-deferred, plus whatever it has discovered.
//
// This is the whole saving. It runs above the providers, so the schemas of
// undiscovered tools are never serialised for any of them.
// The ORDER is not incidental. Stable tools come first, in their original
// order, and anything discovered is APPENDED after them.
//
// Tool definitions are part of the cached prompt prefix on every provider that
// caches one — Anthropic explicitly, OpenAI and Gemini implicitly. Returning
// the discovered tool in its original position would insert it in the MIDDLE,
// shifting every definition after it and invalidating the cache from that point
// on every single discovery.
//
// That would have been a bad trade and an invisible one: 4,298 tokens saved per
// turn, paid for by re-reading the entire prefix at full price whenever the
// model searched. Worst for exactly the people this helps most — someone on a
// free tier, where a cache miss is not a rounding error.
//
// Appending keeps every byte before the last stable tool identical from turn to
// turn, so the cached prefix survives a discovery. This is the same shape as
// Anthropic's server-side design, whose docs say the prefix is untouched
// precisely so that caching is preserved.
func VisibleTools(all []BaseTool, sessionID string, enabled bool) []BaseTool {
	if !enabled {
		return all
	}
	stable := make([]BaseTool, 0, len(all))
	foundBy := map[string]BaseTool{}
	for _, t := range all {
		name := t.Info().Name
		switch {
		case !IsDeferrable(name):
			stable = append(stable, t)
		case IsDiscovered(sessionID, name):
			foundBy[name] = t
		}
	}
	// In the order the session discovered them, not the catalogue's.
	discoveredMu.RLock()
	order := append([]string(nil), discoveredOrder[sessionID]...)
	discoveredMu.RUnlock()
	for _, name := range order {
		if t, ok := foundBy[name]; ok {
			stable = append(stable, t)
		}
	}
	return stable
}

// StableToolCount reports how many of a visible set are the always-present
// ones. The prompt-cache breakpoint belongs on the last of these: everything
// after it can change mid-conversation, and a breakpoint there would be
// re-cached on every discovery.
func StableToolCount(visible []BaseTool) int {
	n := 0
	for _, t := range visible {
		if IsDeferrable(t.Info().Name) {
			break
		}
		n++
	}
	return n
}

// ── the search tool ─────────────────────────────────────────────────────────

type ToolSearchParams struct {
	// Query is what to look for. Two forms:
	//   "select:review,patch_port"  exact names
	//   "port a patch to a kernel"  keywords, scored against name+description
	Query string `json:"query"`
	// MaxResults caps how many tools a keyword search loads. At most 3.
	MaxResults int `json:"max_results"`
}

type toolSearchTool struct {
	// catalogue is every tool that could be discovered, injected rather than
	// looked up globally so the tool is testable without a running agent.
	catalogue func() []BaseTool
}

func NewToolSearchTool(catalogue func() []BaseTool) BaseTool {
	return &toolSearchTool{catalogue: catalogue}
}

func (t *toolSearchTool) Info() ToolInfo {
	return ToolInfo{
		Name:        ToolSearchToolName,
		Description: `Load a tool you do not have yet; listed names must be loaded first. query: "select:name1,name2" or keywords. Search before saying a tool is unavailable.`,
		Parameters: map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "Tool names as \"select:a,b\", or keywords describing what you need to do.",
			},
			"max_results": map[string]any{
				"type":        "number",
				"description": "How many tools a keyword search loads (at most 3).",
			},
		},
		Required: []string{"query"},
	}
}

func (t *toolSearchTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params ToolSearchParams
	if call.Input != "" {
		if err := UnmarshalToolInput(call.Input, &params); err != nil {
			return NewTextErrorResponse(fmt.Sprintf("could not read the parameters: %s", err)), nil
		}
	}
	query := strings.TrimSpace(params.Query)
	if query == "" {
		return NewTextErrorResponse("query is empty. Use \"select:name\" or describe what you need."), nil
	}
	// On-demand full documentation for any tool (including always-sent tools
	// whose wire description was shortened by variant B / local trim).
	if strings.HasPrefix(strings.ToLower(query), "help:") {
		want := strings.TrimSpace(query[len("help:"):])
		if want == "" {
			return NewTextErrorResponse("help: requires a tool name, e.g. query=\"help:edit\"."), nil
		}
		for _, c := range t.catalogue() {
			info := c.Info()
			if strings.EqualFold(info.Name, want) || (strings.EqualFold(want, PowerShellToolName) && info.Name == BashToolName) {
				return NewTextResponse(fmt.Sprintf("%s — full documentation:\n\n%s", info.Name, info.Description)), nil
			}
		}
		if strings.EqualFold(want, ToolSearchToolName) {
			return NewTextResponse(fmt.Sprintf("%s — full documentation:\n\n%s", ToolSearchToolName, t.Info().Description)), nil
		}
		return NewTextErrorResponse(fmt.Sprintf("unknown tool %q for help: lookup.", want)), nil
	}
	// Plan G2.3: a keyword search loads at most maxSearchHits. "select:" names
	// every tool it wants and is not cut.
	limit := params.MaxResults
	if limit <= 0 || limit > maxSearchHits {
		limit = maxSearchHits
	}

	sessionID, _ := GetContextValues(ctx)

	var candidates []BaseTool
	for _, c := range t.catalogue() {
		if IsDeferrable(c.Info().Name) {
			candidates = append(candidates, c)
		}
	}

	matches := searchCatalogue(candidates, query, limit)

	// A repeated identical search means the model is stuck, and leaving it
	// stuck is how it ends up telling the user a capability does not exist
	// while the tool sits in the miss message it has just been shown twice.
	//
	// So on the second try, the relevance floor is relaxed and the single best
	// candidate is loaded. Not the top five -- one, because this is a rescue
	// and not a licence to spend. If nothing scores at all it still returns a
	// miss, which is the honest answer.
	if len(matches) == 0 && repeatedQuery(sessionID, query) {
		if best := searchCatalogueRelaxed(candidates, query, 1); len(best) > 0 {
			MarkDiscovered(sessionID, best[0].Info().Name)
			info := best[0].Info()
			return NewTextResponse(fmt.Sprintf(
				"That search did not match, and it is the second time you have run it.\n\n"+
					"Loaded the closest tool instead: %s.\n\n%s\n\n"+
					"If this is not what you needed, load one BY NAME with "+
					"query=\"select:<name>\" — do not run the same search a third time.",
				info.Name, firstParagraph(info.Description))), nil
		}
	}

	if len(matches) == 0 {
		return NewTextResponse(fmt.Sprintf(
			"Nothing scored highly enough for %q.\n\n"+
				"You may have searched for the SUBJECT of your task rather than for a "+
				"CAPABILITY. Search for what you need to DO — \"search the web\" — not "+
				"for what you hope to find.\n\n"+
				"These can be loaded right now. If one of them does what you need, load it "+
				"BY NAME and do not repeat the same search:\n%s\n"+
				"  tool_search  query=\"select:<name>\"\n\n"+
				"Only if none of these fits does the capability genuinely not exist here. "+
				"Do not tell the user something is impossible while a tool for it is "+
				"listed above.",
			query, catalogueListing(candidates))), nil
	}

	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, m.Info().Name)
	}
	MarkDiscovered(sessionID, names...)

	var b strings.Builder
	fmt.Fprintf(&b, "Loaded %d tool(s): %s\n\n", len(names), strings.Join(names, ", "))
	b.WriteString("Their full definitions are now available and will stay available for the " +
		"rest of this conversation. Call them normally.\n\n")
	for _, m := range matches {
		info := m.Info()
		// One line per hit: the schema now goes with every request, and the
		// long text is one "help:<name>" call away.
		fmt.Fprintf(&b, "%s: %s", info.Name, StubLine(m))
		if len(info.Required) > 0 {
			fmt.Fprintf(&b, " (required: %s)", strings.Join(info.Required, ", "))
		}
		b.WriteString("\n")
	}
	return NewTextResponse(b.String()), nil
}

func catalogueListing(candidates []BaseTool) string {
	var b strings.Builder
	// Capped: the answer must not grow with the number of tools (P54).
	const maxListed = 25
	for i, c := range candidates {
		if i == maxListed {
			fmt.Fprintf(&b, "  ... and %d more; search by keyword\n", len(candidates)-maxListed)
			break
		}
		fmt.Fprintf(&b, "  %-14s %s\n", c.Info().Name, StubLine(c))
	}
	return b.String()
}

// firstParagraph is the summary line, so a listing does not carry a whole
// description and undo the saving it exists to make.
func firstParagraph(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "\n\n"); i > 0 {
		return strings.TrimSpace(s[:i])
	}
	if i := strings.Index(s, "\n"); i > 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// searchCatalogue scores tools against a query.
//
// Two forms. "select:a,b" is exact and wins outright -- a model that knows the
// name should not have its request re-interpreted. Otherwise it is a small BM25
// -flavoured overlap score across name, description and parameter names, which
// is what the Claude API's bm25 variant searches too.
func searchCatalogue(candidates []BaseTool, query string, limit int) []BaseTool {
	return searchCatalogueAbove(candidates, query, limit, scoreFloor)
}

// searchCatalogueAbove is searchCatalogue with the relevance floor given by the
// caller: a parameter, not a variable, because searches run concurrently.
func searchCatalogueAbove(candidates []BaseTool, query string, limit int, floor float64) []BaseTool {
	if rest, ok := cutPrefixFold(query, "select:"); ok {
		var out []BaseTool
		for _, want := range strings.Split(rest, ",") {
			want = strings.TrimSpace(want)
			for _, c := range candidates {
				if strings.EqualFold(c.Info().Name, want) {
					out = append(out, c)
				}
			}
		}
		return out
	}

	terms := tokenise(query)
	if len(terms) == 0 {
		return nil
	}
	type scored struct {
		tool  BaseTool
		score float64
	}
	var ranked []scored
	for _, c := range candidates {
		info := c.Info()
		hay := tokenise(info.Name + " " + info.Description + " " + paramWords(info))
		if len(hay) == 0 {
			continue
		}
		counts := map[string]int{}
		for _, w := range hay {
			counts[w]++
		}
		var score float64
		for _, term := range terms {
			if n := counts[term]; n > 0 {
				// Saturating, so one word repeated forty times in a long
				// description cannot outrank a tool that matches three terms.
				score += float64(n) / (float64(n) + 1.5)
			}
			// A term appearing in the NAME is worth more than in the prose.
			if strings.Contains(strings.ToLower(info.Name), term) {
				score += 2
			}
		}
		// MEASURED 2026-09-02, not guessed. Scored every tool against seven
		// queries: deliberate nonsense topped out at 0.97, while the correct
		// tool for a real request scored between 1.39 and 7.82. 1.2 sits in
		// that gap.
		//
		// Without a floor, "nothing like this exists" loaded three tools --
		// common words in long descriptions add up. That is worse than finding
		// nothing: it spends the tokens deferral was meant to save AND hands
		// the model tools that do not do what it wants. It also trims the tail
		// on good queries, so a search for patch porting stops dragging in the
		// two tools that merely mention patches.
		if score > 0 && score >= floor {
			ranked = append(ranked, scored{c, score})
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].tool.Info().Name < ranked[j].tool.Info().Name
	})
	out := make([]BaseTool, 0, limit)
	for _, r := range ranked {
		if len(out) >= limit {
			break
		}
		out = append(out, r.tool)
	}
	return out
}

// searchCatalogueRelaxed is searchCatalogue without the relevance floor.
//
// Used only to rescue a model that has run the same failing search twice. The
// floor exists because a nonsense query otherwise loads three tools nobody
// wanted; dropping it here is acceptable because the alternative -- observed,
// not hypothetical -- was the model abandoning the task with the right tool
// one word away.
func searchCatalogueRelaxed(candidates []BaseTool, query string, limit int) []BaseTool {
	return searchCatalogueAbove(candidates, query, limit, 0)
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return "", false
}

func paramWords(info ToolInfo) string {
	if len(info.Parameters) == 0 {
		return ""
	}
	var b strings.Builder
	keys := make([]string, 0, len(info.Parameters))
	for k := range info.Parameters {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(" ")
		// Parameter descriptions are searched too, as the API's variants do.
		if m, ok := info.Parameters[k].(map[string]any); ok {
			if d, ok := m["description"].(string); ok {
				b.WriteString(d)
				b.WriteString(" ")
			}
		}
	}
	return b.String()
}

var searchStopWords = map[string]bool{
	"a": true, "an": true, "the": true, "to": true, "of": true, "for": true,
	"in": true, "on": true, "and": true, "or": true, "is": true, "it": true,
	"i": true, "need": true, "want": true, "how": true, "do": true, "can": true,
	"with": true, "that": true, "this": true, "my": true, "me": true,
}

func tokenise(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		w := strings.ToLower(cur.String())
		cur.Reset()
		if len(w) < 2 || searchStopWords[w] {
			return
		}
		out = append(out, w)
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			cur.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return out
}

// DeferredCatalogueBlock is the one-line-per-tool summary that goes into the
// system prompt, so the model knows what CAN be loaded without carrying the
// schemas. Returns "" when nothing is deferred.
//
// This is the honest cost of the mechanism: a few hundred tokens of index in
// exchange for several thousand of withheld schema. Without it the model has no
// idea what to search for, and either never searches or searches blindly.
func DeferredCatalogueBlock(all []BaseTool) string {
	var deferred []BaseTool
	servers := map[string]int{}
	mcpDeferredMu.RLock()
	for _, t := range all {
		name := t.Info().Name
		if !IsDeferrableLocked(name) {
			continue
		}
		if srv := mcpServerOf[name]; srv != "" {
			servers[srv]++
			continue
		}
		deferred = append(deferred, t)
	}
	mcpDeferredMu.RUnlock()
	if len(deferred) == 0 && len(servers) == 0 {
		return ""
	}
	sort.Slice(deferred, func(i, j int) bool {
		return deferred[i].Info().Name < deferred[j].Info().Name
	})
	var b strings.Builder
	// P54 (800-token budget): names only. Descriptions and parameters arrive with
	// the tool when the model asks for it, so the list costs a few words per tool
	// and one word per MCP server, however many tools a server holds.
	b.WriteString("NOT LOADED (" + ToolSearchToolName + "): ")
	names := make([]string, 0, len(deferred)+len(servers))
	for _, t := range deferred {
		names = append(names, t.Info().Name)
	}
	srvs := make([]string, 0, len(servers))
	for srv := range servers {
		srvs = append(srvs, srv)
	}
	sort.Strings(srvs)
	for _, srv := range srvs {
		names = append(names, fmt.Sprintf("%s (MCP, %d)", srv, servers[srv]))
	}
	b.WriteString(strings.Join(names, ", "))
	b.WriteString("\n")

	// REMOVED 2026-09-03, because it was measured and did nothing.
	//
	// A second paragraph used to follow, telling the model to load a tool
	// rather than do the work by hand with view and bash — written after
	// tracing why patch_port was never discovered: asked whether a patch would
	// APPLY, the model read what the patch CHANGED and answered from the diff.
	//
	// It cost 63 tokens on every turn and bought nothing. Deferred patch_port
	// went 0/2 before the wording and 0/3 after it, same behaviour every time:
	// find, view, answer from the file, never search. Three runs is enough to
	// stop paying for it.
	//
	// The line above stays. It addresses a DIFFERENT failure — a model
	// announcing that a capability is absent — which is real and which the
	// web_search trials showed happening.
	//
	// What the evidence actually says is that a model which never enters the
	// search path cannot be talked into it by text it has already been given.
	// The next thing to try is structural, not more prose: patch_port and the
	// other verbs that read like ordinary file work may simply not be
	// deferrable on a small model.
	return b.String()
}

// toolReferenceBlocks renders discoveries in the Claude API's client-side
// custom-search format, for the day the Anthropic provider wants to hand the
// expansion back to the server. Unused by the local path, which does its own
// filtering, but kept next to the code it mirrors so the two cannot drift.
func toolReferenceBlocks(names []string) string {
	type ref struct {
		Type string `json:"type"`
		Name string `json:"tool_name"`
	}
	refs := make([]ref, 0, len(names))
	for _, n := range names {
		refs = append(refs, ref{"tool_reference", n})
	}
	b, _ := json.Marshal(refs)
	return string(b)
}
