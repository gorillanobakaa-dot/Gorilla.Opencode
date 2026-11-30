package models

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/opencode-ai/opencode/internal/logging"
)

const (
	ProviderLocal ModelProvider = "local"

	localModelsPath        = "v1/models"
	lmStudioBetaModelsPath = "api/v0/models"
)

// GORILLA OVERRIDE: multiple OpenAI-compatible endpoints (NIM, Ollama, Kilo,
// LM Studio, ...) can be registered and coexist. Each model routes to the
// endpoint it came from via its own baseURL + apiKey, recorded here.
type localRouteInfo struct {
	BaseURL string
	APIKey  string
	// Endpoint is the user's name for the connection ("Gorilla.FREE.NVIDIA.NIM",
	// "ollama"). Every OpenAI-compatible endpoint lands under the single "local"
	// provider, so without this a picker showing 104 models cannot say which of
	// them is NVIDIA and which is the local Ollama.
	Endpoint string
}

var localRoute = map[ModelID]localRouteInfo{}

// localHTTP is the bounded client used to ask an endpoint what it serves.
//
// GORILLA OVERRIDE (2026-09-01): this was http.DefaultClient, which has NO
// timeout. Listing runs during config load, before the TUI takes the screen, so
// one endpoint that accepts a connection and then never answers — a model server
// still loading weights is the everyday case — hung the whole program at startup
// with nothing on screen to say why. A local listing that has not answered in
// five seconds is not going to.
var localHTTP = &http.Client{Timeout: 5 * time.Second}

// localTurnHTTP is the same listing asked at the start of a turn, where a slow
// server must not hold the user's message for long.
var localTurnHTTP = &http.Client{Timeout: 2 * time.Second}

// DefaultLocalRuntimes are the two local model servers common enough to be worth
// looking for without being asked: Ollama and LM Studio, on their default ports.
//
// GORILLA OVERRIDE (2026-09-01): this replaces a separate DetectOllama/
// DetectLMStudio pair that lived in internal/llm/provider, had no callers at
// all, built a second HTTP client outside the egress inventory, and reimplemented
// — less completely — the endpoint registration that already exists in this file.
// Discovery belongs where registration is: everything downstream (model listing,
// per-model routing, context windows, chat-model preference, cost metadata) is
// then had for free instead of being written twice.
var DefaultLocalRuntimes = []struct{ Name, BaseURL string }{
	{"ollama", "http://127.0.0.1:11434/v1"},
	{"lmstudio", "http://127.0.0.1:1234/v1"},
}

// DiscoverLocalRuntimes registers any default-port local model server that is
// actually running and answering. It returns the endpoints it registered.
//
// Only called when the user has configured no local endpoints of their own, so
// it can never fight an explicit setup. Endpoints that are not running cost one
// refused TCP connection to loopback, which is immediate.
func DiscoverLocalRuntimes() []string {
	var found []string
	for _, rt := range DefaultLocalRuntimes {
		n, _ := RegisterLocalEndpoint(rt.Name, rt.BaseURL, "")
		if n > 0 {
			logging.Info("discovered a local model server", "name", rt.Name, "models", n)
			found = append(found, rt.Name)
		}
	}
	return found
}

// LocalProbe is what a local model server said when asked what it serves.
type LocalProbe struct {
	Running bool     // the port answered with a usable model list
	Count   int      // how many models it offers
	Names   []string // the first few, for display
}

// Summary renders the probe as the half-sentence a picker row needs.
func (p LocalProbe) Summary() string {
	if !p.Running {
		return "not running"
	}
	switch p.Count {
	case 0:
		return "running, but no models installed"
	case 1:
		return "running - " + p.Names[0]
	}
	shown := p.Names
	if len(shown) > 2 {
		shown = shown[:2]
	}
	return fmt.Sprintf("running - %d models (%s...)", p.Count, strings.Join(shown, ", "))
}

// probeHTTP is separate from localHTTP because it runs on the LAUNCH path, in
// front of a person waiting for a menu to appear.
//
// GORILLA OVERRIDE (2026-09-01): 1.5 seconds, not five. A refused connection to
// loopback is instant, so this budget is only ever spent on a server that IS
// listening but is busy loading weights — and in that case the honest answer is
// "not running yet", delivered immediately, rather than a menu that hangs.
var probeHTTP = &http.Client{Timeout: 1500 * time.Millisecond}

// ProbeLocalEndpoint asks a local model server what it serves, WITHOUT
// registering anything.
//
// GORILLA OVERRIDE (2026-09-01): the provider picker needs to say whether Ollama
// is actually running before the user commits to it. Before this, the Ollama row
// was hardcoded Configured:true with the comment "reachability is checked on
// apply" — so it displayed the same readiness marker as a working cloud key,
// the user selected it, and only THEN found out nothing was listening. For an
// audience that does not know what a port is, "it said it was ready" followed by
// a failure is indistinguishable from the program being broken.
func ProbeLocalEndpoint(baseURL, apiKey string) LocalProbe {
	base, err := url.Parse(baseURL)
	if err != nil {
		return LocalProbe{}
	}
	// An explicit client, NOT a swapped package var: ProbeDefaultLocalRuntimes
	// runs these concurrently, and mutating shared state from two goroutines is
	// a data race that would show up as a mystery timeout once in a hundred
	// launches.
	raw := fetchLocalModelsWith(probeHTTP, base.String(), apiKey)
	if len(raw) == 0 {
		return LocalProbe{}
	}

	// GORILLA OVERRIDE (2026-09-01): count only models that can actually hold a
	// conversation.
	//
	// A local server commonly serves embedders and rerankers alongside chat
	// models — a stock LM Studio install has nomic-embed-text sitting right next
	// to the coder model. Counting those means telling someone "3 models
	// available" when the picker will only ever offer them two, and selecting an
	// embedder answers a chat request with a bare HTTP 400. The same cannotChat
	// list already governs which model is preferred on first connect; this makes
	// the number the user is shown agree with it.
	p := LocalProbe{Running: true}
	for _, m := range raw {
		if isNotAChatModel(m.ID) {
			continue
		}
		p.Count++
		if len(p.Names) < 3 {
			p.Names = append(p.Names, friendlyModelName(m.ID))
		}
	}
	if p.Count == 0 {
		// The server is up but serves nothing you could talk to. Running, but
		// not usable — and those need different advice, so they stay distinct.
		p.Running = true
	}
	return p
}

// ProbeDefaultLocalRuntimes probes Ollama and LM Studio concurrently and returns
// the results keyed by runtime name. Concurrent because two sequential 1.5s
// timeouts in front of the launch menu is three seconds of nothing.
func ProbeDefaultLocalRuntimes() map[string]LocalProbe {
	out := make(map[string]LocalProbe, len(DefaultLocalRuntimes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, rt := range DefaultLocalRuntimes {
		wg.Add(1)
		go func(name, baseURL string) {
			defer wg.Done()
			p := ProbeLocalEndpoint(baseURL, "")
			mu.Lock()
			out[name] = p
			mu.Unlock()
		}(rt.Name, rt.BaseURL)
	}
	wg.Wait()
	return out
}

// isNotAChatModel reports whether an id names an embedder, reranker or
// classifier rather than something you can converse with.
func isNotAChatModel(id string) bool {
	low := strings.ToLower(id)
	for _, pat := range cannotChat {
		if strings.Contains(low, pat) {
			return true
		}
	}
	return false
}

// LocalRouteFor returns the endpoint baseURL + apiKey a given local model
// should be reached with. ok is false for non-local / unknown models.
func LocalRouteFor(id ModelID) (baseURL, apiKey string, ok bool) {
	r, ok := localRoute[id]
	return r.BaseURL, r.APIKey, ok
}

// RegisterLocalEndpoint fetches an OpenAI-compatible endpoint's model list and
// registers each model into SupportedModels, routing every one to this
// endpoint's baseURL + apiKey. Returns how many were discovered and the first
// registered model id. IDs stay flat ("local.<rawID>" on a loopback endpoint,
// "remote.<rawID>" on any other host: see onmachine.go) so existing config
// references keep resolving; only a cross-endpoint id collision is namespaced
// as "<prefix><name>/<rawID>". Safe to call at runtime (e.g. from /connect).
func RegisterLocalEndpoint(name, baseURL, apiKey string) (int, ModelID) {
	raw := fetchLocalModels(baseURL, apiKey)
	if len(raw) == 0 {
		logging.Debug("No local models found", "endpoint", baseURL)
		return 0, ""
	}
	// Sort local first. It was 0, and getEnabledProviders maps 0 to 999 ("not
	// ranked, show last") — so a deliberately configured endpoint sorted BELOW
	// every provider the user has never touched. An endpoint someone added by
	// hand is the one they are looking for.
	ProviderPopularity[ProviderLocal] = 1
	// After the listing, never across it: see registry_edit.go.
	SupportedModels, localRoute, commit := beginRegistryEdit()
	defer commit()
	registered := make([]ModelID, 0, len(raw))
	n := 0
	prefix := EndpointIDPrefix(baseURL)
	for _, m := range raw {
		model := convertLocalModel(m)
		model.ID = ModelID(prefix + m.ID)
		if existing, dup := SupportedModels[model.ID]; dup {
			// GORILLA FIX (2026-09-01): compare CANONICAL urls.
			//
			// Raw string comparison treated http://127.0.0.1:1234/v1 and
			// http://localhost:1234/v1 as two servers, so every model from one LM
			// Studio was registered twice -- the second copy namespaced under the
			// endpoint name. The owner saw each model listed twice, as [lmstudio]
			// and [LM Studio], and asked how to tell them apart. There was nothing
			// to tell apart.
			if r, routed := localRoute[model.ID]; routed &&
				CanonicalEndpointURL(r.BaseURL) != CanonicalEndpointURL(baseURL) {
				// same model id from a different endpoint -> namespace newcomer
				model.ID = ModelID(prefix + name + "/" + m.ID)
			}
			_ = existing
		}
		SupportedModels[model.ID] = model
		localRoute[model.ID] = localRouteInfo{BaseURL: baseURL, APIKey: apiKey, Endpoint: name}
		registered = append(registered, model.ID)
		n++
	}
	// GORILLA OVERRIDE (2026-10-05): no two rows of one endpoint may read the
	// same. The bundled metadata names nvidia/nemotron-parse and
	// nvidia/nemotron-parse-2.0 both "Nemotron Parse"; found by the model
	// doctor on its first run. A name shared inside this endpoint gets the
	// provider's own id appended. Idempotent: an id already there is not added
	// twice.
	byName := map[string][]ModelID{}
	for _, id := range registered {
		byName[SupportedModels[id].Name] = append(byName[SupportedModels[id].Name], id)
	}
	for name, same := range byName {
		if len(same) < 2 {
			continue
		}
		for _, id := range same {
			m := SupportedModels[id]
			if tag := " [" + m.APIModel + "]"; !strings.HasSuffix(name, tag) {
				m.Name = name + tag
				SupportedModels[id] = m
			}
		}
	}
	return n, preferredChatModel(registered)
}

// cannotChat matches ids that are not chat models at all — embedders,
// rerankers, retrievers and safety classifiers. Selecting one as an agent
// produces an immediate, baffling failure (the safety classifiers answer a chat
// request with a bare HTTP 400).
var cannotChat = []string{
	"embed", "embedding", "rerank", "retriever", "bge-", "guard", "safety", "moderation",
}

// preferredChatModel picks the model to start on when a local endpoint is first
// configured.
//
// GORILLA FIX: this used to be whatever the provider listed FIRST.
//
// NVIDIA returns its catalogue in id order, so position 0 is "01-ai/yi-large"
// — it sorts first purely because it begins with "01". Every re-run of the
// startup portal therefore pinned all four agents to that one model, which on
// this account is not even entitled (HTTP 404). Positions 2 and 5 are a vision
// model and an EMBEDDING model, so list order is not merely unlucky here; it
// carries no information about whether the model can hold a conversation.
//
// Preference order, then anything that is not obviously a non-chat model, then
// (only if everything looks unusable) the first id, because returning nothing
// would leave the endpoint configured with no model at all.
func preferredChatModel(ids []ModelID) ModelID {
	if len(ids) == 0 {
		return ""
	}
	// GORILLA OVERRIDE (2026-10-05): no model is named here any more.
	//
	// The fix described above was a list of four ids to prefer, led by
	// "meta/llama-3.3-70b-instruct". NVIDIA retired that model on 2026-08-26
	// and the other three before it, so the list matched nothing, the code
	// fell through to "first id that is not obviously an embedder" and the
	// default was 01-ai/yi-large again: the exact bug the list was written to
	// remove, back within weeks, with the comment still claiming it was fixed.
	//
	// The order now comes from rules and from evidence (probe.go): a model that
	// was SEEN to answer with a tool call first, then unchecked models by family
	// and size, and a model seen to be retired last. Nothing to retype.
	if order := candidateOrder(ids); len(order) > 0 {
		return order[0]
	}
	return ids[0]
}

// UnregisterLocalEndpoint drops every model routed to baseURL (used when a
// connection is disabled/removed so its models vanish from the picker).
func UnregisterLocalEndpoint(baseURL string) {
	SupportedModels, localRoute, commit := beginRegistryEdit()
	defer commit()
	for id, r := range localRoute {
		if r.BaseURL == baseURL {
			delete(localRoute, id)
			delete(SupportedModels, id)
		}
	}
}

// UnregisterLocalEndpointByName drops the models registered BY A NAMED endpoint.
//
// GORILLA OVERRIDE: the baseURL variant above is wrong for removal. Several
// configured endpoints may share one baseURL (the duplicate-NVIDIA case), and
// after collapsing, exactly one of them owns the registered models. Deleting by
// URL would therefore take the surviving endpoint's models down with the
// redundant entry being removed. The route records which endpoint registered it,
// so match on that.
func UnregisterLocalEndpointByName(name string) int {
	SupportedModels, localRoute, commit := beginRegistryEdit()
	defer commit()
	n := 0
	for id, r := range localRoute {
		if r.Endpoint == name {
			delete(localRoute, id)
			delete(SupportedModels, id)
			n++
		}
	}
	return n
}

// PurgeLocalModels drops every model that came from an OpenAI-compatible
// endpoint (NVIDIA NIM, Ollama, LM Studio, anything added with /connect) and
// forgets their routes. Returns how many left the picker.
//
// GORILLA FIX (2026-08-21): /purge missed these entirely. It cleared OpenRouter
// and Antigravity because those arrive as cache FILES, and local models arrive
// over the wire at startup instead — so a purge left the picker holding NVIDIA
// NIM's ~100 entries, which on this account is the largest single block in it.
// From the user's side "purge the downloaded model lists" plainly includes the
// list downloaded from their own endpoint; the storage mechanism is an
// implementation detail they are not required to know.
//
// The endpoint itself is NOT touched. It stays configured, keeps its key, and
// re-registers on the next launch or /update — the same reversible bargain the
// fetched catalogues get. Removing it for good is /connection, which is a
// different decision and asks first.
// keep names the models an agent is currently pointed at; those survive, so a
// purge cannot blank out the model you are talking to right now.
func PurgeLocalModels(keep map[ModelID]bool) int {
	SupportedModels, localRoute, commit := beginRegistryEdit()
	defer commit()
	n := 0
	for id, m := range SupportedModels {
		if m.Provider != ProviderLocal || keep[id] {
			continue
		}
		delete(SupportedModels, id)
		delete(localRoute, id)
		n++
	}
	// A route with no model behind it routes nothing; drop the leftovers rather
	// than keep a map that outlives the registry it describes.
	for id := range localRoute {
		if _, live := SupportedModels[id]; !live {
			delete(localRoute, id)
		}
	}
	return n
}

// fetchLocalModels tries the LM Studio beta path first, then the standard
// OpenAI /v1/models path, against baseURL (authenticating with apiKey).
func fetchLocalModels(baseURL, apiKey string) []localModel {
	return fetchLocalModelsWith(localHTTP, baseURL, apiKey)
}

// fetchLocalModelsWith is the same listing with an explicit client, so a caller
// on the launch path can use a shorter deadline without mutating shared state.
func fetchLocalModelsWith(client *http.Client, baseURL, apiKey string) []localModel {
	base, err := url.Parse(baseURL)
	if err != nil {
		logging.Debug("Failed to parse local endpoint", "error", err, "endpoint", baseURL)
		return nil
	}
	try := func(path string) []localModel {
		u := *base
		u.Path = path
		return listLocalModelsWith(client, u.String(), apiKey)
	}
	models := try(lmStudioBetaModelsPath)
	if len(models) == 0 {
		models = try(localModelsPath)
	}
	if len(models) == 0 {
		// GORILLA OVERRIDE: a provider-specific fallback for endpoints that are
		// OpenAI-compatible for CHAT but not for LISTING.
		//
		// Cloudflare Workers AI is the case that forced this: its
		// /v1/chat/completions is a drop-in, but GET /v1/models answers
		// "405 GET not supported for requested URI" (measured 2026-08-05). Without
		// a fallback the endpoint looks completely broken — discovery finds zero
		// models and the portal reports "no models found ... is the key valid?",
		// which points the user at their key when the key is fine.
		models = fetchCloudflareModels(base, apiKey)
	}
	return models
}

// cfModelSearch is Cloudflare's own model listing. Only the fields needed to
// decide "can this hold a conversation?" are decoded.
type cfModelSearch struct {
	Success bool `json:"success"`
	Result  []struct {
		Name string `json:"name"`
		Task struct {
			Name string `json:"name"`
		} `json:"task"`
	} `json:"result"`
}

// fetchCloudflareModels lists Workers AI models via Cloudflare's native
// endpoint and returns only the text-generation ones.
//
// The chat base URL is .../accounts/<id>/ai/v1; the listing lives one level up
// at .../accounts/<id>/ai/models/search, so the path is derived rather than
// requiring the user to supply a second URL.
//
// Of 61 models the account exposes, 26 are Text Generation — the rest are image,
// speech, embedding and classification models that cannot act as an agent at
// all. Filtering here means the picker never offers one.
func fetchCloudflareModels(base *url.URL, apiKey string) []localModel {
	if base == nil || !strings.Contains(base.Host, "api.cloudflare.com") {
		return nil
	}
	u := *base
	u.Path = strings.TrimSuffix(strings.TrimSuffix(u.Path, "/"), "/v1") + "/models/search"
	u.RawQuery = "per_page=100"

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logging.Debug("Cloudflare model listing failed", "error", err)
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logging.Debug("Cloudflare model listing rejected", "status", resp.StatusCode)
		return nil
	}
	var out cfModelSearch
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || !out.Success {
		return nil
	}
	models := make([]localModel, 0, len(out.Result))
	for _, m := range out.Result {
		if m.Task.Name != "Text Generation" {
			continue
		}
		models = append(models, localModel{ID: m.Name})
	}
	return models
}

type localModelList struct {
	Data []localModel `json:"data"`
}

type localModel struct {
	ID                  string `json:"id"`
	Object              string `json:"object"`
	Type                string `json:"type"`
	Publisher           string `json:"publisher"`
	Arch                string `json:"arch"`
	CompatibilityType   string `json:"compatibility_type"`
	Quantization        string `json:"quantization"`
	State               string `json:"state"`
	MaxContextLength    int64  `json:"max_context_length"`
	LoadedContextLength int64  `json:"loaded_context_length"`
}

// isConversational reports whether a runtime-reported model type can hold a
// chat. An empty type is accepted: endpoints that do not classify their models
// must not be filtered to nothing.
func isConversational(modelType string) bool {
	switch modelType {
	case "", "llm", "vlm":
		return true
	}
	return false
}

func listLocalModels(modelsEndpoint, apiKey string) []localModel {
	return listLocalModelsWith(localHTTP, modelsEndpoint, apiKey)
}

func listLocalModelsWith(client *http.Client, modelsEndpoint, apiKey string) []localModel {
	req, err := http.NewRequest(http.MethodGet, modelsEndpoint, nil)
	if err != nil {
		logging.Debug("Failed to build local models request",
			"error", err,
			"endpoint", modelsEndpoint,
		)
		return []localModel{}
	}
	// GORILLA OVERRIDE: allow authenticated OpenAI-compatible endpoints
	// (e.g. NVIDIA NIM) to act as the "local" provider — the original
	// unauthenticated http.Get gets 401 from any keyed endpoint.
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	res, err := client.Do(req)
	if err != nil {
		logging.Debug("Failed to list local models",
			"error", err,
			"endpoint", modelsEndpoint,
		)
		return []localModel{}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		logging.Debug("Failed to list local models",
			"status", res.StatusCode,
			"endpoint", modelsEndpoint,
		)
		return []localModel{}
	}

	var modelList localModelList
	if err = json.NewDecoder(res.Body).Decode(&modelList); err != nil {
		logging.Debug("Failed to list local models",
			"error", err,
			"endpoint", modelsEndpoint,
		)
		return []localModel{}
	}

	var supportedModels []localModel
	for _, model := range modelList.Data {
		if strings.HasSuffix(modelsEndpoint, lmStudioBetaModelsPath) {
			// GORILLA FIX (2026-09-01): a vision model is still a model you can
			// talk to.
			//
			// This accepted only type == "llm", so LM Studio's "vlm" -- every
			// vision-language model -- was dropped without appearing anywhere a
			// user could see. The owner had Bonsai 27B loaded and asked why the
			// picker could not see it: type=vlm, filtered out here, while the
			// picker cheerfully offered an idle model instead.
			//
			// Gemma 4, Qwen3 VL and Qwen3.8 are all vlm too, so this hid a large
			// and growing part of what people actually run. They serve the same
			// /v1/chat/completions and answer text exactly like any other model;
			// vision is an ADDITIONAL capability, not a different protocol.
			//
			// Embeddings stay excluded, and that is not the same judgement: they
			// have no chat endpoint at all and selecting one could only fail.
			if model.Object != "model" || !isConversational(model.Type) {
				logging.Debug("Skipping unsupported LMStudio model",
					"endpoint", modelsEndpoint,
					"id", model.ID,
					"object", model.Object,
					"type", model.Type,
				)

				continue
			}
		}

		supportedModels = append(supportedModels, model)
	}

	return supportedModels
}

func convertLocalModel(model localModel) Model {
	// GORILLA OVERRIDE: enrich discovered models with bundled metadata
	// (curated name, capability description, real context window, pricing) so a
	// user facing 100+ NVIDIA NIM models can tell them apart. Falls
	// back to the auto-generated name when a model isn't in the bundle.
	name := friendlyModelName(model.ID)
	description := ""
	var metaCtx int64
	rank := 0
	var costIn, costInCached, costOut, costOutCached float64
	if meta, ok := lookupModelMeta(model.ID); ok {
		if meta.Name != "" {
			// A typed name is kept for its spelling only. One of them read
			// "Nemotron Nano 3 30B-A3B (unverified listing)": a claim about
			// the provider's list, typed once, shown for ever.
			name, _, _ = strings.Cut(meta.Name, " (")
		}
		// GORILLA OVERRIDE (2026-10-05, second pass): the typed description and
		// the typed price went the way of the typed rank.
		//
		// The picker was still printing nim.json's sentences beside models the
		// provider had retired, and beside a model the same row said had failed
		// its test: "best speed/quality NVIDIA tier", "shit tier". And the
		// status bar charged "$0.11" for a conversation on an endpoint that
		// bills nothing, from a market price typed for a different seller. An
		// endpoint that reports no price has no price here. The one description
		// kept is a verdict EARNED in this project, which cites its evidence.
		_ = meta.Description
		metaCtx = meta.ContextWindow
		// GORILLA OVERRIDE (2026-10-05): the typed rank is NOT used.
		//
		// metadata/nim.json ranks 31 models "probe-verified, 1 = best". On this
		// date 26 of them answered HTTP 410 (retired), its rank 1, 2 and 3 among
		// them, and the five survivors sat at the top of the picker numbered 5,
		// 6, 10, 18 and 31 above every current model. A ranking typed once is a
		// claim with no expiry date. The order now comes from what the provider
		// lists today and what answered when asked (probe.go); the bundle still
		// supplies names, descriptions, context sizes and prices.
		_ = meta.Rank
		_, _, _, _ = meta.CostIn, meta.CostInCached, meta.CostOut, meta.CostOutCached
	}
	if v, ok := EarnedVerdict(model.ID); ok {
		description = "tested here: " + v.Verdict
	}
	// GORILLA OVERRIDE (2026-09-01): the ADVERTISED ceiling is deliberately
	// NOT used as the operating window.
	//
	// A model the runtime has not loaded reports LoadedContextLength 0 and a
	// MaxContextLength of whatever the weights permit -- 262,144 for the ones
	// on this machine. Believing that number would be worse than the 32K
	// floor, not better: LM Studio loads a model at ITS OWN saved setting,
	// which here is 20,224, so we would build a prompt thirteen times larger
	// than the server will accept and have the request rejected.
	//
	// Overstating breaks requests; understating only wastes capacity. So the
	// ceiling is carried in MaxContextWindow, for the picker to SHOW, and the
	// operating window stays conservative until the runtime tells us what it
	// actually loaded. Re-probing after a load would settle it properly and
	// is not done yet.
	ctx := cmp.Or(model.LoadedContextLength, metaCtx, 32768)
	return Model{
		ID:          ModelID("local." + model.ID),
		Name:        name,
		Description: description,
		Rank:        rank,
		Provider:    ProviderLocal,
		APIModel:    model.ID,
		// GORILLA OVERRIDE: prefer the endpoint's reported length, then
		// bundled metadata, then a conservative 32K floor. 4096 (the
		// original) crippled endpoints that report nothing (Ollama
		// /v1/models, NVIDIA NIM).
		ContextWindow:    ctx,
		DefaultMaxTokens: min(ctx/2, 8192),
		// GORILLA OVERRIDE: local models must not be assumed reasoning-capable.
		// CanReason=true made the OpenAI-compat client send reasoning_effort,
		// which Ollama (2026) rejects with 400 "does not support thinking"
		// for non-thinking models like qwen2.5-coder.
		CanReason:           false,
		SupportsAttachments: true,
		// GORILLA OVERRIDE: copy token pricing from curated metadata
		// so the cost meter moves for NIM/Ollama/LM Studio models.
		CostPer1MIn:        costIn,
		CostPer1MOut:       costOut,
		CostPer1MInCached:  costInCached,
		CostPer1MOutCached: costOutCached,
		// GORILLA OVERRIDE (2026-09-01): so the picker can say which of these
		// the runtime is actually holding, and what choosing an idle one will
		// cost. Empty for endpoints that do not report it.
		LocalState:       model.State,
		MaxContextWindow: model.MaxContextLength,
	}
}

var modelInfoRegex = regexp.MustCompile(`(?i)^([a-z0-9]+)(?:[-_]?([rv]?\d[\.\d]*))?(?:[-_]?([a-z]+))?.*`)

func friendlyModelName(modelID string) string {
	mainID := modelID
	tag := ""

	if slash := strings.LastIndex(mainID, "/"); slash != -1 {
		mainID = mainID[slash+1:]
	}

	if at := strings.Index(modelID, "@"); at != -1 {
		mainID = modelID[:at]
		tag = modelID[at+1:]
	}

	match := modelInfoRegex.FindStringSubmatch(mainID)
	if match == nil {
		return modelID
	}

	capitalize := func(s string) string {
		if s == "" {
			return ""
		}
		runes := []rune(s)
		runes[0] = unicode.ToUpper(runes[0])
		return string(runes)
	}

	family := capitalize(match[1])
	version := ""
	label := ""

	if len(match) > 2 && match[2] != "" {
		version = strings.ToUpper(match[2])
	}

	if len(match) > 3 && match[3] != "" {
		label = capitalize(match[3])
	}

	var parts []string
	if family != "" {
		parts = append(parts, family)
	}
	if version != "" {
		parts = append(parts, version)
	}
	if label != "" {
		parts = append(parts, label)
	}
	if tag != "" {
		parts = append(parts, tag)
	}

	return strings.Join(parts, " ")
}

// RegisterLocalRouteForTest and ClearLocalRouteForTest expose the route table to
// tests in other packages. localRoute is intentionally unexported — a route is
// only legitimately created by RegisterLocalEndpoint after a successful /v1/models
// listing — but config's validateAgent needs to be testable against a routed
// model without standing up a real endpoint. GORILLA OVERRIDE.
func RegisterLocalRouteForTest(id ModelID, baseURL, apiKey string) {
	localRoute[id] = localRouteInfo{BaseURL: baseURL, APIKey: apiKey, Endpoint: "test"}
}

func ClearLocalRouteForTest(id ModelID) { delete(localRoute, id) }

// IsolateLocalEndpointsForTest forgets every endpoint model for the length of
// a test and returns the function that puts them back. Load discovers a model
// server running on its default port, so a test about "what this machine
// serves" would otherwise read the developer's own LM Studio.
func IsolateLocalEndpointsForTest() (restore func()) {
	savedRoutes := maps.Clone(localRoute)
	savedModels := map[ModelID]Model{}
	for id := range localRoute {
		if m, ok := SupportedModels[id]; ok {
			savedModels[id] = m
		}
	}
	for id := range savedRoutes {
		delete(SupportedModels, id)
	}
	localRoute = map[ModelID]localRouteInfo{}
	return func() {
		localRoute = savedRoutes
		maps.Copy(SupportedModels, savedModels)
	}
}

// RegisterLocalRouteForTestNamed is the same but records the OWNING endpoint,
// which matters for any test about removal: routes are dropped by endpoint name,
// not by baseURL, precisely because several endpoints can share a URL.
func RegisterLocalRouteForTestNamed(id ModelID, baseURL, apiKey, endpoint string) {
	localRoute[id] = localRouteInfo{BaseURL: baseURL, APIKey: apiKey, Endpoint: endpoint}
}

// LocalEndpointFor returns the user's name for the connection a local model is
// served by, or "" if the model is not local.
func LocalEndpointFor(id ModelID) string { return localRoute[id].Endpoint }

// HasLocalModels reports whether any OpenAI-compatible endpoint successfully
// registered models.
//
// GORILLA OVERRIDE: the /model picker builds its provider list from
// cfg.Providers plus the *_API_KEY environment variables. ProviderLocal appears
// in neither — local endpoints are configured as localEndpoints entries and
// authenticate with their own per-endpoint key — so every discovered local
// model was invisible in the picker. With an NVIDIA NIM key added through
// /connect that meant 102 working models registered and none selectable, which
// looks exactly like the key having been rejected.
// RefreshLocalEndpoints re-reads every local endpoint already registered and
// updates what is known about each model, returning how many were seen.
//
// GORILLA OVERRIDE (2026-09-01): the picker used to read the model list once,
// at startup, and never again. Which models a runtime is HOLDING changes
// constantly -- LM Studio evicts on an idle timer, the user loads something
// else in another window, a just-in-time load finishes -- so a list read at
// launch describes a machine that has since moved on. The owner hit exactly
// that: Bonsai loaded, the picker showing a stale world, and the wrong model
// being talked to as a result.
//
// This only RE-READS. It never asks a runtime to load or unload anything.
// That restraint is deliberate and was learned the hard way: LM Studio's
// POST /api/v1/models/load is not idempotent, and calling it for a model that
// is already resident starts a SECOND copy -- two llama-server processes,
// twice the memory, no warning. A refresh button that could silently double
// someone's memory use is not a refresh button.
func RefreshLocalEndpoints() int {
	type endpoint struct{ name, baseURL, apiKey string }
	// Distinct by base URL: several model ids share one endpoint, and
	// re-fetching the same URL once per model would be a burst of identical
	// requests at a runtime that may be mid-load and slow to answer.
	seen := make(map[string]endpoint)
	for _, r := range localRoute {
		if _, dup := seen[r.BaseURL]; !dup {
			seen[r.BaseURL] = endpoint{r.Endpoint, r.BaseURL, r.APIKey}
		}
	}
	total := 0
	for _, e := range seen {
		n, _ := RegisterLocalEndpoint(e.name, e.baseURL, e.apiKey)
		total += n
	}
	return total
}

// PreferredLocalModel returns a locally served model to fall back on, or "" if
// no local endpoint has any.
//
// GORILLA FIX (2026-09-01): a local model is a legitimate answer to "what
// should this agent use", and until now it was not on the list at all.
//
// setDefaultModelForAgent considered nine cloud providers, every one of them
// gated on an API-key environment variable, and nothing else. So a user whose
// only models are local -- which is the configuration this project actively
// steers people toward -- had no fallback whatsoever. When their configured
// model went away, validation could not substitute anything and the program
// refused to START, with "no valid provider available for agent title".
//
// That is exactly what happened to the owner: a local model was deleted while
// it was the configured one, and the program became unlaunchable on a machine
// with a perfectly good model server running on loopback.
//
// Selection is deterministic -- lowest rank first, then by id -- so the same
// machine picks the same model every launch. An agent that silently changed
// model between runs would be worse than one that failed.
func PreferredLocalModel() ModelID {
	// GORILLA OVERRIDE (2026-10-05): "lowest rank, then lowest id" picked
	// local.01-ai/yi-large whenever nothing was ranked, because "01" sorts
	// first. The same rule as an endpoint's default is used instead: a model
	// seen to answer, then by family and size. Still deterministic.
	//
	// GORILLA OVERRIDE (2026-10-25): a model on THIS machine first. "Local"
	// used to mean any OpenAI-compatible endpoint, NVIDIA's cloud included,
	// and that is how a deleted LM Studio model became a prompt sent to NVIDIA.
	if on := OnMachineModels(); len(on) > 0 {
		return on[0]
	}
	var ids []ModelID
	for id, m := range SupportedModels {
		if m.Provider == ProviderLocal {
			ids = append(ids, id)
		}
	}
	return preferredChatModel(sortedIDs(ids))
}

// CanonicalEndpointURL reduces a local endpoint URL to a form that compares
// equal for endpoints that are actually the same server.
//
// GORILLA FIX (2026-09-01): the duplicate check compared raw URL strings, so
// http://127.0.0.1:1234/v1 and http://localhost:1234/v1 were treated as two
// different servers. They are the same machine on the same port. The owner's
// config held exactly that pair, and the result was every local model listed
// TWICE in the picker -- once as [lmstudio] and once as [LM Studio] -- with no
// way to tell them apart, because there was nothing to tell apart.
//
// It is worse than cosmetic. The second registration is namespaced to avoid an
// id collision, so the config ends up holding an id like
// "local.LM Studio/google/gemma-4-e2b" whose validity depends on a duplicate
// entry continuing to exist.
//
// Loopback spellings are folded together, the scheme and host are lowercased,
// and a trailing slash is dropped. Anything that fails to parse is returned
// unchanged: an unparseable URL is not this function's problem, and mangling it
// would turn a listing bug into a routing bug.
func CanonicalEndpointURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return raw
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "localhost", "127.0.0.1", "::1", "0.0.0.0":
		host = "localhost"
	}
	if port := u.Port(); port != "" {
		host = net.JoinHostPort(host, port)
	}
	u.Host = host
	u.Scheme = strings.ToLower(u.Scheme)
	u.Path = strings.TrimSuffix(u.Path, "/")
	return u.String()
}

func HasLocalModels() bool { return len(localRoute) > 0 }
