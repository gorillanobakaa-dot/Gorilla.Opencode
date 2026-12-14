package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/permission"
)

// GORILLA OVERRIDE: this tool exists because the agent had NO way to search.
//
// On 2026-08-07 a model was asked for papers outside PubMed and arXiv. With no
// search tool it hand-constructed query URLs for IEEE, ACM, Springer, CORE and
// Semantic Scholar from memory - every one returned 403, 404 or 429 - and then,
// cornered, fabricated a citation table and a "How I found them" narrative
// describing searches that had failed. Four of its six links resolved to real
// pages containing entirely different papers, which is worse than a dead link
// because it survives a spot-check.
//
// The fabrication was the model's choice. Being cornered was the harness's
// fault, and this is that half of the fix.
//
// Backends are chosen on measured reliability, not on brand:
//
//	DuckDuckGo's HTML endpoint is DELIBERATELY ABSENT. It answers 200 with a
//	block page ("anomaly" markers, ~14KB) on every attempt from this machine. A
//	search tool that returns 200-with-garbage is worse than none, because the
//	model cannot tell the difference and will summarise the block page.
//
// The three below were verified to return real, parseable content and need no
// API key. If a general-web backend is added later it must be behind a key and
// must fail loudly rather than return a block page.
//
// GORILLA OVERRIDE (2026-08-08): general web search now exists as source "web",
// and it is SearXNG only. That is not a preference, it is what survived an audit
// of every alternative:
//
//	Google Custom Search JSON API  discontinued for new customers, sunset 2027-01-01
//	Bing Search API                retired by Microsoft
//	Brave Search API               credit card required even for the free credit
//	Mojeek                         no self-serve tier, sales-gated
//	DuckDuckGo HTML                block pages, see above
//
// SearXNG is the only general-web backend left that needs no key, no account and
// no card. It also satisfies the rule this file already lived by, better than any
// paid API can: its JSON response carries `unresponsive_engines`, a per-query list
// of which upstreams failed. A grounding API returns confident prose whether or not
// the search worked; SearXNG hands over the failure list, so "every engine blocked
// us" is distinguishable from "no such thing exists". We refuse in the first case
// instead of summarising nothing.

const (
	WebSearchToolName = "web_search"

	openAlexAPI  = "https://api.openalex.org/works"
	crossrefAPI  = "https://api.crossref.org/works"
	europePMCAPI = "https://www.ebi.ac.uk/europepmc/webservices/rest/search"
	unpaywallAPI = "https://api.unpaywall.org/v2/"
	doajAPI      = "https://doaj.org/api/search/articles/"
	gutendexAPI  = "https://gutendex.com/books"
	openLibAPI   = "https://openlibrary.org/search.json"
	wikipediaAPI = "https://en.wikipedia.org/w/api.php"

	// OpenAlex and Crossref give better rate limits to requests that identify a
	// contact ("the polite pool").
	politeContact = "gorilla-opencode (+https://github.com/gorillanobakaa-dot/Gorilla.Opencode)"

	// searxngEnvVar is the fallback when nothing is in config.json, so a user can
	// try this without editing a file.
	searxngEnvVar = "SEARXNG_URL"

	webSearchDescriptionBase = `Search the web and scholarly sources by keyword.

Search here before guessing a URL — and before guessing a FACT. Do not
hand-build search URLs for publisher sites; most block automated access and
return 403.

source:
  web (default)      the open web: pages, documentation, weather, prices, news.
                     The last lines here say whether this machine has it.
  scholar            OpenAlex — all disciplines, ~250M works
  medical            Europe PMC — indexes MEDLINE/PubMed
  preprints          bioRxiv, medRxiv and other preprints, via Europe PMC's
                     preprint index. NOT PEER REVIEWED — say so whenever you
                     cite one. Use it for work too recent to be published, and
                     check whether a preprint has since appeared in a journal
                     before treating it as the final word.
  crossref           Crossref — DOI metadata across publishers
  openaccess         a DOI goes to Unpaywall ("is there a legal free copy of
                     THIS?"); keywords go to DOAJ. Use it at any paywall.
  books              Project Gutenberg (full text), Open Library
  reference          Wikipedia
  news               GDELT — global news coverage, all languages, updated every
                     15 minutes. World events, conflicts, incidents.
  worldbank          World Bank Documents & Reports — country analyses, project
                     reports, development economics. All open access.
  humanitarian       Humanitarian Data Exchange (UN OCHA) — datasets from the
                     whole humanitarian cluster (IOM, UNHCR, WFP, ACLED), each
                     with its owning organisation and update date. For prose
                     situation reports, search reliefweb.int via source: web.
  sec                SEC EDGAR full-text — what companies told their regulator
                     under penalty, not what their press release said.
  all                scholar + medical + crossref, deduplicated by DOI

Results tagged FREE LEGAL FULL TEXT cost nothing to read. Prefer them, and say
when a paper is purchase-only — never leave someone assuming they must pay while
an open copy exists.

There is no built-in Google/Bing/DuckDuckGo and there never will be.

If a search fails or returns nothing, SAY SO. A plausible citation that turns
out to be a different paper is worse than an empty result.

To read a page you already have the address of, use web_fetch.`
)

// webSearchSources is every value the `source` parameter accepts, in the order
// the description lists them. The schema enum and the refusal for an unknown
// source are both built from it.
var webSearchSources = []string{
	"web", "scholar", "medical", "preprints", "crossref", "openaccess", "books",
	"reference", "news", "worldbank", "humanitarian", "sec", "all",
}

// KeylessSearchSources is the sources that work with no key, no account and no
// configuration: everything except "web" (which needs SearXNG or lynx) and
// "all" (which is a combination of three of the others, not a source).
//
// GORILLA FIX (2026-10-05): audit finding S13. Three texts each typed this list
// or its length and all three disagreed with the dispatch below: the research
// tool said "seven keyless scholarly sources", the helper method and the
// refusal text named six. Whoever needs the list or the count asks here.
func KeylessSearchSources() []string {
	var out []string
	for _, s := range webSearchSources {
		if s != "web" && s != "all" {
			out = append(out, s)
		}
	}
	return out
}

// searxngSetup is what the model is told when web search is switched off. It
// is the highest-leverage string in this file: it is read at exactly the
// moment the model has been asked for something it cannot get, which is the
// moment that produced the 2026-08-07 fabrication. It must close the door
// firmly and point at the human, not leave a gap that invites improvisation.
func searxngSetup() string { return searxngSetupFor(runtime.GOOS) }

// searxngSetupFor builds that text for one operating system.
//
// GORILLA FIX (2026-10-05): audit finding S7. This was one constant, written
// on Debian. On Windows the model was told to run `sudo -n apt-get install -y
// lynx` and `/usr/share/gorilla-opencode/setup-searxng.sh`: a command that does
// not exist there and a path that cannot. Every research helper depends on this
// tool, so on Windows the moment a helper needed the open web it was handed
// instructions none of which could work, at the one point where the text exists
// to stop it improvising.
//
// The Windows branch uses scoop because that is this project's package manager
// convention there (internal/arsenal lists lynx under scoop). It offers no
// SearXNG installer because there is none for Windows: setup-searxng.sh is a
// Linux script, and saying "run it" would be inventing a route.
//
// The typed "about five seconds, 641 KB" and "a couple of minutes" are gone
// from both branches. Nobody measured them on the reader's machine or link.
func searxngSetupFor(goos string) string {
	const head = `General web search is NOT configured, so nothing was searched.

Do not answer from memory as though a search had happened, and do not guess URLs.

OFFER TO FIX IT. The user is not expected to know any of this - say plainly that
web search is off, that you can turn it on for them, and that it needs no
account, no API key and no card. Offer the QUICK option first:
`
	quick := `
QUICK - install the lynx text browser, which this tool drives directly:

  sudo -n apt-get install -y lynx

Use -n so it fails immediately instead of hanging on a password prompt you
cannot answer. If it fails for that reason, do NOT retry it and do NOT try to
type a password. Show the user this exact line and ask them to run it in their
own terminal, then tell them to ask you again:

  sudo apt install lynx

On a system without apt, use that system's own package manager for the package
named lynx, the same way: one attempt, and hand the line to the user if it
needs a password.
`
	better := `
BETTER - their own private SearXNG, which gives better results and reports
which search engines failed. If they want it, run EXACTLY:

  /usr/share/gorilla-opencode/setup-searxng.sh

DO NOT improvise either installation, and do not retype the script's steps from
memory. It encodes two failures that are easy to reproduce and hard to spot:
SearXNG's build needs msgspec and pyyaml present before "pip install -e ." will
work, and its JSON API is disabled by default so this tool gets 403 without one
line in settings.yml. It verifies itself with a live query and exits non-zero if
anything is wrong. Retyping the steps is how a half-built install gets reported
as a success.

If the script is not on disk (running from source rather than the .deb), it is at
packaging/setup-searxng.sh in the repository.
`
	if goos == "windows" {
		quick = `
QUICK - install the lynx text browser, which this tool drives directly. On
Windows this is done with scoop:

  scoop install lynx

Run it once. If scoop itself is not installed ("scoop" is not recognised), do
NOT install scoop yourself and do NOT download lynx from anywhere else: tell
the user that scoop is missing, that it is the package manager this program
uses on Windows, and that https://scoop.sh shows the one command that installs
it. When lynx is installed, tell them to ask you again. If the tool still says
web search is not configured, this program was started before lynx was on the
PATH: ask the user to close and reopen it.
`
		better = `
BETTER - their own private SearXNG, which gives better results and reports
which search engines failed. This program has NO SearXNG installer for Windows,
so do not try to install one and do not improvise the steps. If the user
ALREADY runs a SearXNG instance (on another machine, in WSL or in a container),
it can be used: its JSON output must be enabled (settings.yml, search.formats
must include json), and its address goes in the ` + searxngEnvVar + ` environment
variable or in "searxngURL" in this program's config.json. Ask the user for the
address; never guess one and never point this at a public instance.
`
	}
	return head + `
MISSING ON THIS MACHINE: a SearXNG address, the lynx program, and the built-in
reader's switch. Any one of the three turns web search on.
` + quick + builtinReaderSetup + better + `
If the user declines all three, that is the end of it: ask them for a URL and read it
with web_fetch. Do not go looking for another way to search - do not fetch a
search engine's results page, and do not substitute remembered facts for a search
you did not perform.

These sources need none of this and still work: ` + strings.Join(KeylessSearchSources(), ", ") + `.`
}

// builtinReaderSetup is the no-install option, the same on every system.
const builtinReaderSetup = `
NO INSTALL - the built-in reader. This program fetches the results pages of
Brave, Ecosia, Mojeek and Marginalia itself (the engines lynx would use) and
reads them as text. It is off until the user turns it on, because the search
terms go to those engines. Tell them that, and if they want it, they add
"webSearchBuiltin": true to this program's config.json, or set the environment
variable ` + webReaderEnvVar + `=builtin, and restart this program. Do not edit
the config file for them.
`

type WebSearchParams struct {
	Query      string `json:"query"`
	Source     string `json:"source,omitempty"`
	MaxResults int    `json:"max_results,omitempty"`
}

type searchHit struct {
	Title    string
	Authors  string
	Year     string
	Date     string // YYYY-MM-DD when the source dates to the day (see isoDate)
	Venue    string
	DOI      string
	URL      string
	Abstract string
	Backend  string
	FreePDF  string // a legal, open-access full text, when the index knows of one
}

type webSearchTool struct {
	permissions permission.Service
	client      *http.Client
	searxClient *http.Client
}

func NewWebSearchTool(permissions permission.Service) BaseTool {
	return &webSearchTool{
		permissions: permissions,
		// Reuses the SSRF-safe client: these are fixed public hosts, but the
		// guard costs nothing and stops a future edit pointing this at a
		// private address.
		client: newSafeClient(30 * time.Second),
		// GORILLA OVERRIDE: SearXNG deliberately does NOT use newSafeClient.
		//
		// It is meant to run on localhost or a LAN box, and blockedIP() refuses
		// loopback and RFC1918 — correctly, because that guard exists to stop a
		// MODEL-CHOSEN URL reaching the metadata service or an internal admin
		// page. The distinction that makes this exception safe is provenance,
		// not address: this host comes from the operator's config file or
		// environment, and the model can only fill in the query string, which is
		// URL-escaped. The model cannot move this address.
		//
		// Redirects are refused outright rather than followed, so a misconfigured
		// or hostile instance cannot bounce a request somewhere else and inherit
		// the exemption. That is the one hole this arrangement could have had.
		searxClient: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, _ []*http.Request) error {
				return fmt.Errorf("SearXNG endpoint redirected to %s; refusing to follow", req.URL)
			},
		},
	}
}

// searxngEndpoint resolves the configured instance: config.json first, then the
// environment. Empty means OFF, and OFF is reported as such — it is never quietly
// substituted with a public instance. Public SearXNG instances were measured
// returning 403 (json format disabled by the operator) and 429 (bot limiter) and
// would put this tool straight back to summarising block pages.
func searxngEndpoint() string {
	if cfg := config.Get(); cfg != nil && strings.TrimSpace(cfg.SearxNGURL) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.SearxNGURL), "/")
	}
	return strings.TrimRight(strings.TrimSpace(os.Getenv(searxngEnvVar)), "/")
}

// webSnippetNote goes above the results of a web search. On 2026-12-07 a model
// read "a temperature of 28" in a snippet, which was Fahrenheit, and told the
// user it was 28 C in Bucharest in December.
const webSnippetNote = "Abstracts are the search engine's excerpts: they can be old, and a number may have lost its unit " +
	"(US pages use Fahrenheit and mph). For a current value, web_fetch a page that states the unit and the time.\n"

// webSearchDescription tells the model the truth about THIS machine.
//
// GORILLA OVERRIDE: the old static text spent two paragraphs warning that
// source: web is probably not configured. A model that reads "probably
// unavailable" on every turn learns not to reach for the tool at all —
// measured 2026-08-17: TWO web searches in the entire session database, while
// the user's SearXNG sat configured and answering in 0.7s. The description is
// built at startup, so it can simply say which world it is in: when SearXNG
// is configured, searching is free, private and encouraged; when it is not,
// the honest refusal text stands.
//
// GORILLA FIX (2026-12-07): it asked about SearXNG only. With lynx installed and
// working, every model was told that the web is NOT configured, and a live one
// answered a weather question with papers about Bucharest.
func webSearchDescription() string {
	if webRouteAvailable() {
		route := "through public search engines, which see the query"
		if searxngEndpoint() != "" {
			route = "a private SearXNG"
		}
		return webSearchDescriptionBase + `

source: web IS CONFIGURED on this machine (` + route + `). Searches are
free, need no API key, and cost only their result tokens. USE THEM.
Search instead of guessing whenever the answer could have changed since your
training data or you are not certain: an unfamiliar error message, an exact
CLI flag, a library or API you half-remember, version numbers, release notes,
"what changed in X", current documentation. A wrong guess costs the user a
full round trip; a search costs a fraction of one.`
	}
	return webSearchDescriptionBase + `

source: web is NOT configured on this machine. If you need the open web, say
so and ask the user — the scholarly sources above all still work. Do not
invent a source, and do not fall back to remembered links.`
}

func (t *webSearchTool) Info() ToolInfo {
	return ToolInfo{
		Name:        WebSearchToolName,
		Description: webSearchDescription(),
		Parameters: map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "Keywords to search for.",
			},
			"source": map[string]any{
				"type":        "string",
				"description": "Which index to search. Defaults to web when this machine has it, else scholar.",
				"enum":        webSearchSources,
			},
			"max_results": map[string]any{
				"type":        "number",
				"description": "How many results to return (default 8, max 25).",
			},
		},
		Required: []string{"query"},
	}
}

func (t *webSearchTool) getJSON(ctx context.Context, raw string, into any) error {
	return t.getJSONUA(ctx, raw, politeContact, into)
}

// getJSONUA is getJSON with an explicit User-Agent, for APIs whose fair-access
// policy requires a specific identification format (SEC EDGAR wants an
// email-form contact and 403s anything else — measured live 2026-08-17).
func (t *webSearchTool) getJSONUA(ctx context.Context, raw, ua string, into any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 400))
		return fmt.Errorf("HTTP %d from %s: %s", resp.StatusCode,
			strings.SplitN(strings.TrimPrefix(raw, "https://"), "/", 2)[0],
			strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4*1024*1024)).Decode(into)
}

// openAlexAbstract rebuilds prose from OpenAlex's inverted index, which stores
// {word: [positions]} rather than the abstract itself.
func openAlexAbstract(idx map[string][]int) string {
	if len(idx) == 0 {
		return ""
	}
	type wp struct {
		pos  int
		word string
	}
	var words []wp
	for w, positions := range idx {
		for _, p := range positions {
			words = append(words, wp{p, w})
		}
	}
	sort.Slice(words, func(i, j int) bool { return words[i].pos < words[j].pos })
	parts := make([]string, 0, len(words))
	for _, w := range words {
		parts = append(parts, w.word)
	}
	return strings.Join(parts, " ")
}

func (t *webSearchTool) searchOpenAlex(ctx context.Context, q string, n int) ([]searchHit, error) {
	u := fmt.Sprintf("%s?search=%s&per-page=%d&mailto=%s",
		openAlexAPI, url.QueryEscape(q), n, url.QueryEscape("gorilla-opencode"))
	var out struct {
		Results []struct {
			Title           string           `json:"title"`
			PublicationYear int              `json:"publication_year"`
			DOI             string           `json:"doi"`
			AbstractIdx     map[string][]int `json:"abstract_inverted_index"`
			Authorships     []struct {
				Author struct {
					DisplayName string `json:"display_name"`
				} `json:"author"`
			} `json:"authorships"`
			PrimaryLocation struct {
				LandingPageURL string `json:"landing_page_url"`
				Source         struct {
					DisplayName string `json:"display_name"`
				} `json:"source"`
			} `json:"primary_location"`
			BestOA struct {
				PDFURL string `json:"pdf_url"`
				URL    string `json:"landing_page_url"`
			} `json:"best_oa_location"`
		} `json:"results"`
	}
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0, len(out.Results))
	for _, r := range out.Results {
		var names []string
		for i, a := range r.Authorships {
			if i == 4 {
				names = append(names, "et al.")
				break
			}
			names = append(names, a.Author.DisplayName)
		}
		link := r.PrimaryLocation.LandingPageURL
		if link == "" {
			link = r.DOI
		}
		hits = append(hits, searchHit{
			Title: r.Title, Authors: strings.Join(names, ", "),
			Year: fmt.Sprint(r.PublicationYear), Venue: r.PrimaryLocation.Source.DisplayName,
			DOI: r.DOI, URL: link,
			Abstract: openAlexAbstract(r.AbstractIdx), Backend: "OpenAlex",
			// GORILLA OVERRIDE: OpenAlex already tells us where a legal free
			// copy lives. Discarding it and letting the user hit a paywall was
			// a waste of a field we had already paid to fetch.
			FreePDF: firstNonEmpty(r.BestOA.PDFURL, r.BestOA.URL),
		})
	}
	return hits, nil
}

func (t *webSearchTool) searchEuropePMC(ctx context.Context, q string, n int) ([]searchHit, error) {
	u := fmt.Sprintf("%s?query=%s&format=json&pageSize=%d&resultType=core",
		europePMCAPI, url.QueryEscape(q), n)
	var out struct {
		ResultList struct {
			Result []struct {
				Title        string `json:"title"`
				AuthorString string `json:"authorString"`
				PubYear      string `json:"pubYear"`
				JournalTitle string `json:"journalTitle"`
				DOI          string `json:"doi"`
				PMID         string `json:"pmid"`
				PMCID        string `json:"pmcid"`
				AbstractText string `json:"abstractText"`
			} `json:"result"`
		} `json:"resultList"`
	}
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0)
	for _, r := range out.ResultList.Result {
		link := ""
		switch {
		case r.PMCID != "":
			link = "https://pmc.ncbi.nlm.nih.gov/articles/" + r.PMCID + "/"
		case r.PMID != "":
			link = "https://pubmed.ncbi.nlm.nih.gov/" + r.PMID + "/"
		case r.DOI != "":
			link = "https://doi.org/" + r.DOI
		}
		hits = append(hits, searchHit{
			Title: r.Title, Authors: r.AuthorString, Year: r.PubYear,
			Venue: r.JournalTitle, DOI: r.DOI, URL: link,
			Abstract: r.AbstractText, Backend: "Europe PMC",
		})
	}
	return hits, nil
}

// searchPreprints finds work that has not been through peer review yet:
// bioRxiv, medRxiv, arXiv-hosted preprints and the rest of what Europe PMC
// indexes under SRC:PPR.
//
// It goes through Europe PMC rather than bioRxiv's own API on purpose.
// api.biorxiv.org offers exactly two things -- list everything in a date
// range, and look up one DOI -- and no keyword search at all. A "search"
// built on it would have to pull whole days of postings and filter them
// here, which is slow, unbounded, and silently incomplete the moment the
// range is wrong. Europe PMC already indexes those same preprints and does
// support a query, so this asks the index that can answer.
//
// The results are LABELLED as preprints rather than blended into the
// scholarly hits, because "not peer reviewed" is the single most important
// thing about them and a model summarising a citation list will not infer it.
func (t *webSearchTool) searchPreprints(ctx context.Context, q string, n int) ([]searchHit, error) {
	u := fmt.Sprintf("%s?query=%s&format=json&pageSize=%d&resultType=core",
		europePMCAPI, url.QueryEscape("(SRC:PPR) AND ("+q+")"), n)
	var out struct {
		ResultList struct {
			Result []struct {
				Title        string `json:"title"`
				AuthorString string `json:"authorString"`
				PubYear      string `json:"pubYear"`
				DOI          string `json:"doi"`
				ID           string `json:"id"`
				AbstractText string `json:"abstractText"`
				Publisher    string `json:"publisher"`
			} `json:"result"`
		} `json:"resultList"`
	}
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0)
	for _, r := range out.ResultList.Result {
		link := ""
		if r.DOI != "" {
			link = "https://doi.org/" + r.DOI
		} else if r.ID != "" {
			link = "https://europepmc.org/article/PPR/" + r.ID
		}
		venue := r.Publisher
		if venue == "" {
			venue = "preprint"
		} else {
			venue += " (preprint)"
		}
		hits = append(hits, searchHit{
			Title: r.Title, Authors: r.AuthorString, Year: r.PubYear,
			Venue: venue, DOI: r.DOI, URL: link,
			Abstract: r.AbstractText, Backend: "Europe PMC preprints",
		})
	}
	return hits, nil
}

func (t *webSearchTool) searchCrossref(ctx context.Context, q string, n int) ([]searchHit, error) {
	u := fmt.Sprintf("%s?query=%s&rows=%d&mailto=%s",
		crossrefAPI, url.QueryEscape(q), n, url.QueryEscape("gorilla-opencode"))
	var out struct {
		Message struct {
			Items []struct {
				Title     []string `json:"title"`
				DOI       string   `json:"DOI"`
				URL       string   `json:"URL"`
				Container []string `json:"container-title"`
				Abstract  string   `json:"abstract"`
				Author    []struct {
					Given  string `json:"given"`
					Family string `json:"family"`
				} `json:"author"`
				Issued struct {
					DateParts [][]int `json:"date-parts"`
				} `json:"issued"`
			} `json:"items"`
		} `json:"message"`
	}
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0)
	for _, r := range out.Message.Items {
		title, venue := "", ""
		if len(r.Title) > 0 {
			title = r.Title[0]
		}
		if len(r.Container) > 0 {
			venue = r.Container[0]
		}
		year := ""
		if len(r.Issued.DateParts) > 0 && len(r.Issued.DateParts[0]) > 0 {
			year = fmt.Sprint(r.Issued.DateParts[0][0])
		}
		var names []string
		for i, a := range r.Author {
			if i == 4 {
				names = append(names, "et al.")
				break
			}
			names = append(names, strings.TrimSpace(a.Given+" "+a.Family))
		}
		hits = append(hits, searchHit{
			Title: title, Authors: strings.Join(names, ", "), Year: year,
			Venue: venue, DOI: r.DOI, URL: r.URL,
			Abstract: stripJATS(r.Abstract), Backend: "Crossref",
		})
	}
	return hits, nil
}

func firstNonEmpty(v ...string) string {
	for _, x := range v {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

// searchUnpaywall answers the question a student actually has: "I found a paper
// behind a paywall - is there a legal free copy?" Takes a DOI, not keywords.
func (t *webSearchTool) searchUnpaywall(ctx context.Context, q string, _ int) ([]searchHit, error) {
	doi := strings.TrimSpace(q)
	for _, pre := range []string{"https://doi.org/", "http://doi.org/", "doi:"} {
		doi = strings.TrimPrefix(doi, pre)
	}
	if !strings.HasPrefix(doi, "10.") {
		return nil, fmt.Errorf("unpaywall needs a DOI (e.g. 10.1038/nature12373), got %q", q)
	}
	var out struct {
		Title   string `json:"title"`
		Year    int    `json:"year"`
		Journal string `json:"journal_name"`
		IsOA    bool   `json:"is_oa"`
		BestOA  struct {
			URLForPDF string `json:"url_for_pdf"`
			URL       string `json:"url"`
			License   string `json:"license"`
			HostType  string `json:"host_type"`
		} `json:"best_oa_location"`
	}
	email := config.ResearchContactEmail()
	if email == "" {
		return nil, errors.New(config.ErrNoContactEmail)
	}
	u := unpaywallAPI + url.PathEscape(doi) + "?email=" + url.QueryEscape(email)
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	abs := "No open-access copy is known for this DOI. It may only be available by purchase or through a library."
	if out.IsOA {
		abs = fmt.Sprintf("OPEN ACCESS: a legal free full text exists (%s, licence %s).",
			firstNonEmpty(out.BestOA.HostType, "unknown host"), firstNonEmpty(out.BestOA.License, "unspecified"))
	}
	return []searchHit{{
		Title: out.Title, Year: fmt.Sprint(out.Year), Venue: out.Journal, DOI: doi,
		URL:      firstNonEmpty(out.BestOA.URL, "https://doi.org/"+doi),
		FreePDF:  firstNonEmpty(out.BestOA.URLForPDF, out.BestOA.URL),
		Abstract: abs, Backend: "Unpaywall",
	}}, nil
}

func (t *webSearchTool) searchDOAJ(ctx context.Context, q string, n int) ([]searchHit, error) {
	var out struct {
		Results []struct {
			Bibjson struct {
				Title    string `json:"title"`
				Abstract string `json:"abstract"`
				Year     string `json:"year"`
				Journal  struct {
					Title string `json:"title"`
				} `json:"journal"`
				Author []struct {
					Name string `json:"name"`
				} `json:"author"`
				Link []struct {
					URL  string `json:"url"`
					Type string `json:"type"`
				} `json:"link"`
				Identifier []struct {
					ID   string `json:"id"`
					Type string `json:"type"`
				} `json:"identifier"`
			} `json:"bibjson"`
		} `json:"results"`
	}
	u := fmt.Sprintf("%s%s?pageSize=%d", doajAPI, url.PathEscape(q), n)
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0, len(out.Results))
	for _, r := range out.Results {
		b := r.Bibjson
		var names []string
		for i, a := range b.Author {
			if i == 4 {
				names = append(names, "et al.")
				break
			}
			names = append(names, a.Name)
		}
		link, doi := "", ""
		for _, l := range b.Link {
			if l.URL != "" {
				link = l.URL
				break
			}
		}
		for _, id := range b.Identifier {
			if strings.EqualFold(id.Type, "doi") {
				doi = id.ID
			}
		}
		hits = append(hits, searchHit{
			Title: b.Title, Authors: strings.Join(names, ", "), Year: b.Year,
			Venue: b.Journal.Title, DOI: doi, URL: link, FreePDF: link,
			Abstract: b.Abstract, Backend: "DOAJ (all open access)",
		})
	}
	return hits, nil
}

func (t *webSearchTool) searchGutendex(ctx context.Context, q string, n int) ([]searchHit, error) {
	var out struct {
		Results []struct {
			Title   string            `json:"title"`
			Formats map[string]string `json:"formats"`
			Authors []struct {
				Name string `json:"name"`
			} `json:"authors"`
		} `json:"results"`
	}
	if err := t.getJSON(ctx, gutendexAPI+"?search="+url.QueryEscape(q), &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0)
	for i, r := range out.Results {
		if i >= n {
			break
		}
		var names []string
		for _, a := range r.Authors {
			names = append(names, a.Name)
		}
		txt := firstNonEmpty(r.Formats["text/plain; charset=utf-8"],
			r.Formats["text/plain"], r.Formats["text/html"])
		hits = append(hits, searchHit{
			Title: r.Title, Authors: strings.Join(names, ", "),
			URL: txt, FreePDF: txt, Venue: "Project Gutenberg",
			Abstract: "Public domain. Full text is free to read and download.",
			Backend:  "Gutenberg",
		})
	}
	return hits, nil
}

func (t *webSearchTool) searchOpenLibrary(ctx context.Context, q string, n int) ([]searchHit, error) {
	var out struct {
		Docs []struct {
			Title     string   `json:"title"`
			AuthorNam []string `json:"author_name"`
			FirstYear int      `json:"first_publish_year"`
			Key       string   `json:"key"`
			IA        []string `json:"ia"`
		} `json:"docs"`
	}
	u := fmt.Sprintf("%s?q=%s&limit=%d", openLibAPI, url.QueryEscape(q), n)
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0)
	for _, d := range out.Docs {
		free := ""
		if len(d.IA) > 0 {
			free = "https://archive.org/details/" + d.IA[0]
		}
		hits = append(hits, searchHit{
			Title: d.Title, Authors: strings.Join(d.AuthorNam, ", "),
			Year: fmt.Sprint(d.FirstYear), Venue: "Open Library",
			URL: "https://openlibrary.org" + d.Key, FreePDF: free,
			Backend: "Open Library",
		})
	}
	return hits, nil
}

func (t *webSearchTool) searchWikipedia(ctx context.Context, q string, n int) ([]searchHit, error) {
	var out struct {
		Query struct {
			Search []struct {
				Title   string `json:"title"`
				Snippet string `json:"snippet"`
			} `json:"search"`
		} `json:"query"`
	}
	u := fmt.Sprintf("%s?action=query&list=search&srsearch=%s&format=json&srlimit=%d",
		wikipediaAPI, url.QueryEscape(q), n)
	if err := t.getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	hits := make([]searchHit, 0)
	for _, r := range out.Query.Search {
		hits = append(hits, searchHit{
			Title: r.Title, Venue: "Wikipedia",
			URL:      "https://en.wikipedia.org/wiki/" + strings.ReplaceAll(r.Title, " ", "_"),
			Abstract: stripJATS(r.Snippet),
			Backend:  "Wikipedia",
		})
	}
	return hits, nil
}

// Crossref abstracts arrive as JATS XML fragments.
func stripJATS(s string) string {
	for {
		i := strings.Index(s, "<")
		if i < 0 {
			break
		}
		j := strings.Index(s[i:], ">")
		if j < 0 {
			break
		}
		s = s[:i] + " " + s[i+j+1:]
	}
	return strings.Join(strings.Fields(s), " ")
}

// ---------------------------------------------------------------------------
// SearXNG - general web search
// ---------------------------------------------------------------------------

// Backends report degradation, not just failure. A backend that answered with
// SOME of its upstreams dead has not failed - but the caller must still be told,
// because "3 results" and "3 results out of 9 engines, 6 of which were blocked"
// are different claims and only one of them is safe to summarise confidently.
type searchWarnKey struct{}

func withSearchWarnings(ctx context.Context) (context.Context, *[]string) {
	w := new([]string)
	return context.WithValue(ctx, searchWarnKey{}, w), w
}

func addSearchWarning(ctx context.Context, format string, a ...any) {
	if w, ok := ctx.Value(searchWarnKey{}).(*[]string); ok && w != nil {
		*w = append(*w, fmt.Sprintf(format, a...))
	}
}

// searxngDeadEngines flattens SearXNG's unresponsive_engines, which is an array
// of [name, reason] pairs. Decoded as []any rather than []string because the
// reason field has not always been a string across versions, and a decode error
// here would fail the whole search over a diagnostic field.
func searxngDeadEngines(raw [][]any) []string {
	var out []string
	for _, pair := range raw {
		switch len(pair) {
		case 0:
			continue
		case 1:
			out = append(out, fmt.Sprintf("%v", pair[0]))
		default:
			out = append(out, fmt.Sprintf("%v (%v)", pair[0], pair[1]))
		}
	}
	return out
}

func (t *webSearchTool) searchSearxNG(ctx context.Context, q string, n int) ([]searchHit, error) {
	endpoint := searxngEndpoint()
	if endpoint == "" {
		// Run() gates on this first; belt and braces so a future call site
		// cannot reach the network with an empty host.
		return nil, fmt.Errorf("no SearXNG endpoint configured")
	}

	raw := fmt.Sprintf("%s/search?q=%s&format=json", endpoint, url.QueryEscape(q))
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", politeContact)
	req.Header.Set("Accept", "application/json")

	resp, err := t.searxClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not reach SearXNG at %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		hint := ""
		switch resp.StatusCode {
		case http.StatusForbidden, http.StatusNotFound:
			hint = ` - the instance is probably refusing format=json. Add "json" under` +
				` search.formats in settings.yml and restart it`
		case http.StatusTooManyRequests:
			hint = " - the instance's bot limiter is rejecting us. Disable the limiter" +
				" for loopback, or lower the request rate"
		}
		return nil, fmt.Errorf("SearXNG returned HTTP %d%s: %s",
			resp.StatusCode, hint, strings.TrimSpace(string(body)))
	}

	// A SearXNG serving HTML here means format=json is off. Without this check
	// that arrives as a JSON syntax error, which reads like a bug in this tool
	// rather than a setting on their instance - and per this file's whole reason
	// for existing, a wrong-shaped 200 must never be parsed hopefully.
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(strings.ToLower(ct), "json") {
		return nil, fmt.Errorf(
			"SearXNG answered 200 with Content-Type %q, not JSON - format=json is not"+
				` enabled on that instance. Add "json" under search.formats in settings.yml`, ct)
	}

	var out struct {
		Results []struct {
			URL           string `json:"url"`
			Title         string `json:"title"`
			Content       string `json:"content"`
			Engine        string `json:"engine"`
			PublishedDate string `json:"publishedDate"`
		} `json:"results"`
		UnresponsiveEngines [][]any `json:"unresponsive_engines"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4*1024*1024)).Decode(&out); err != nil {
		return nil, fmt.Errorf("could not parse SearXNG response: %w", err)
	}

	dead := searxngDeadEngines(out.UnresponsiveEngines)

	// The distinction this whole backend was chosen for: zero results with every
	// engine dead is a FAILURE, not an absence. Reporting it as "no results"
	// would tell the model the thing does not exist, which is the lie that starts
	// a fabrication.
	if len(out.Results) == 0 && len(dead) > 0 {
		return nil, fmt.Errorf(
			"every upstream engine failed, so nothing was searched (%s). This is NOT"+
				" evidence that no results exist", strings.Join(dead, "; "))
	}
	if len(dead) > 0 {
		// GORILLA FIX (2026-08-23): report the PROPORTION, not just the failure.
		//
		// This used to say "%d engine(s) did not answer, results are
		// incomplete: %s". Measured on a live research run: one engine hit a
		// CAPTCHA, fifty-four searches returned results anyway, and the model
		// reading those warnings concluded and wrote into its final report that
		// "all web searches failed (SearXNG engines suspended)". It then
		// downgraded a claim to unverified on that basis.
		//
		// Wrong in the safe direction, and still wrong, and the wording invited
		// it: a bare count of failures with no denominator, followed by the
		// blanket phrase "results are incomplete", reads as total failure. The
		// tool knew better. It had the results in hand.
		//
		// So: lead with what WORKED, name what did not and why, and say
		// explicitly that this is reduced coverage rather than absence. The
		// hard-failure case above already draws the other half of this
		// distinction ("This is NOT evidence that no results exist") and this
		// is the same principle applied to the partial case.
		answered := map[string]bool{}
		for _, r := range out.Results {
			if r.Engine != "" {
				answered[r.Engine] = true
			}
		}
		addSearchWarning(ctx,
			"SearXNG: %d of %d engines answered and returned %d result(s). "+
				"These did not: %s. Coverage is REDUCED, not absent: the results below "+
				"are real and were searched for. Do not report this as a failed search.",
			len(answered), len(answered)+len(dead), len(out.Results),
			strings.Join(dead, "; "))
	}

	hits := make([]searchHit, 0, len(out.Results))
	for i, r := range out.Results {
		if i >= n {
			break
		}
		year := ""
		if len(r.PublishedDate) >= 4 {
			year = r.PublishedDate[:4]
		}
		backend := "SearXNG"
		if r.Engine != "" {
			backend = "SearXNG/" + r.Engine
		}
		hits = append(hits, searchHit{
			Title:    r.Title,
			URL:      r.URL,
			Abstract: r.Content,
			Year:     year,
			Backend:  backend,
		})
	}
	return hits, nil
}

func (t *webSearchTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params WebSearchParams
	if err := UnmarshalToolInput(call.Input, &params); err != nil {
		return NewTextErrorResponse("Failed to parse web_search parameters: " + err.Error()), nil
	}
	if strings.TrimSpace(params.Query) == "" {
		return NewTextErrorResponse("query parameter is required"), nil
	}
	source := strings.ToLower(strings.TrimSpace(params.Source))
	if source == "" {
		source = defaultSearchSource(webRouteAvailable())
	}
	n := params.MaxResults
	if n <= 0 {
		n = 8
	}
	if n > 25 {
		n = 25
	}

	// Refuse an unconfigured web search HERE, above the permission prompt, not in
	// the switch below. Asking someone to approve a search that cannot happen
	// trains them to approve without reading, and the answer would be the same
	// whichever button they pressed. §3: prefer refusing over inventing state.
	//
	// Only refuse when every route is gone (webRouteAvailable). lynx is a
	// Recommends of the package, so in practice this fires only for someone who
	// removed it.
	if source == "web" && !webRouteAvailable() {
		return NewTextErrorResponse(searxngSetup()), nil
	}

	sessionID, messageID := GetContextValues(ctx)
	if sessionID == "" || messageID == "" {
		return ToolResponse{}, fmt.Errorf("session ID and message ID are required for web_search")
	}
	if webSearchNeedsAsk(params.Query) && !t.permissions.Request(permission.CreatePermissionRequest{
		SessionID:   sessionID,
		Path:        config.WorkingDirectory(),
		ToolName:    WebSearchToolName,
		Action:      "search",
		Description: webSearchConsent(source, params.Query),
		// TOOL-WIDE ON PURPOSE. See permission.GrantWholeTool.
		//
		// This was params.Query, so "Allow for session" only ever covered a
		// byte-identical search. Nobody repeats a search word for word, so the
		// middle button did nothing and Allow-every-time was the only usable
		// answer. A ten-helper research run asked ten times and answering did
		// not help, because the eleventh query was a different question again.
		//
		// The owner, 2026-08-23: "in order to get a web search either i have to
		// click ten or twenty times if the search has to restart or what?"
		//
		// What the user gives up is real and is stated on the dialog: the model
		// writes the search terms as it works, so this approves the activity
		// rather than a list anyone can read in advance. web_fetch keeps its
		// per-host grain, so this does NOT widen what can be reached, only what
		// can be searched for.
		GrantKey: permission.GrantWholeTool,
		Egress:   true,
		Params:   params,
	}) {
		return ToolResponse{}, permission.ErrorPermissionDenied
	}

	reqCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	type backend struct {
		name string
		fn   func(context.Context, string, int) ([]searchHit, error)
	}
	var chosen []backend
	switch source {
	case "web":
		// The no-route-at-all case was already refused above the permission
		// prompt. SearXNG first when configured: it queries the same upstreams
		// but with real per-engine parsers and reports which of them failed,
		// where lynx can only tell that a page yielded nothing.
		// The built-in reader (gap #12) only when lynx is absent: both read
		// the same engines, and lynx is the one measured against them.
		if searxngEndpoint() != "" {
			chosen = []backend{{"SearXNG", t.searchSearxNG}}
			break
		}
		if lynxPath() != "" {
			chosen = []backend{{"lynx", t.searchLynx}}
		} else if builtinReaderEnabled() {
			chosen = []backend{{"built-in reader", t.searchBuiltin}}
		}
		// GORILLA (2026-12-07): never instead of a SearXNG. Someone who set one
		// up chose that the public engines do not see their address.
		if gorillaWebPath() != "" {
			older := backend{}
			if len(chosen) > 0 {
				older = chosen[0]
			}
			chosen = []backend{{"Gorilla.Web", gorillaWebThen(older.name, older.fn)}}
		}
		// GORILLA (G14.2): last, a headless browser through fieldkit, when the
		// routes above gave nothing. Not behind a SearXNG (that case broke out above).
		if fieldkitFound() {
			var last backend
			name := "headless browser"
			if len(chosen) > 0 {
				last = chosen[0]
				name = last.name + " + headless browser"
			}
			chosen = []backend{{name, t.browserSearchThen(last.name, last.fn)}}
		}
	case "scholar":
		chosen = []backend{{"OpenAlex", t.searchOpenAlex}}
	case "medical":
		chosen = []backend{{"Europe PMC", t.searchEuropePMC}}
	case "crossref":
		chosen = []backend{{"Crossref", t.searchCrossref}}
	case "preprints":
		chosen = []backend{{"Europe PMC preprints", t.searchPreprints}}
	case "openaccess":
		// A DOI routes to Unpaywall ("is there a legal free copy of THIS?"),
		// keywords to DOAJ ("find me things that are free by construction").
		if strings.HasPrefix(strings.TrimSpace(params.Query), "10.") ||
			strings.Contains(params.Query, "doi.org/") {
			chosen = []backend{{"Unpaywall", t.searchUnpaywall}}
		} else {
			chosen = []backend{{"DOAJ", t.searchDOAJ}}
		}
	case "books":
		chosen = []backend{{"Gutenberg", t.searchGutendex}, {"Open Library", t.searchOpenLibrary}}
	case "reference":
		chosen = []backend{{"Wikipedia", t.searchWikipedia}}
	case "news":
		chosen = []backend{{"GDELT", t.searchGDELT}}
	case "worldbank":
		chosen = []backend{{"World Bank", t.searchWorldBank}}
	case "humanitarian":
		chosen = []backend{{"HDX", t.searchHDX}}
	case "sec":
		chosen = []backend{{"SEC EDGAR", t.searchSECEDGAR}}
	case "all":
		chosen = []backend{{"OpenAlex", t.searchOpenAlex}, {"Europe PMC", t.searchEuropePMC}, {"Crossref", t.searchCrossref}}
	default:
		return NewTextErrorResponse(
			"source must be one of: " + strings.Join(webSearchSources, ", ")), nil
	}

	// Degradation short of failure is collected here and surfaced as PARTIAL
	// below, so a backend can say "I answered, but with half my upstreams down".
	reqCtx, warnings := withSearchWarnings(reqCtx)

	var hits []searchHit
	var failures []string
	seenDOI := map[string]bool{}
	for _, b := range chosen {
		got, err := b.fn(reqCtx, params.Query, n)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", b.name, err))
			continue
		}
		for _, h := range got {
			key := strings.ToLower(strings.TrimPrefix(h.DOI, "https://doi.org/"))
			if key != "" && seenDOI[key] {
				continue
			}
			if key != "" {
				seenDOI[key] = true
			}
			hits = append(hits, h)
		}
	}

	// Every backend failing must read as a failure, not as "no results".
	// Silence and success must never look alike.
	if len(hits) == 0 {
		msg := fmt.Sprintf("No results for %q.", params.Query)
		// "Nothing found" and "nothing found, but coverage was incomplete" must
		// not read the same. The second is not evidence of absence.
		if len(*warnings) > 0 {
			msg += fmt.Sprintf("\n\nCOVERAGE WAS INCOMPLETE, so this is not evidence that"+
				" nothing exists:\n  %s", strings.Join(*warnings, "\n  "))
		}
		if len(failures) > 0 {
			msg = fmt.Sprintf("Search FAILED for %q - no backend answered:\n  %s\n\n"+
				"Nothing was retrieved. Tell the user the search failed; do not "+
				"substitute remembered citations.", params.Query, strings.Join(failures, "\n  "))
		}
		return NewTextErrorResponse(msg), nil
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Searched %s for %q — %d result(s)\n", source, params.Query, len(hits))
	if len(failures) > 0 {
		fmt.Fprintf(&sb, "PARTIAL: some backends failed, results below are incomplete:\n  %s\n",
			strings.Join(failures, "\n  "))
	}
	if len(*warnings) > 0 {
		fmt.Fprintf(&sb, "PARTIAL: %s\n", strings.Join(*warnings, "\n  "))
	}
	if source == "web" {
		sb.WriteString(webSnippetNote)
	}
	for i, h := range hits {
		if i >= n && source != "all" {
			break
		}
		fmt.Fprintf(&sb, "\n%d. %s\n", i+1, strings.TrimSpace(h.Title))
		if h.Authors != "" {
			fmt.Fprintf(&sb, "   authors: %s\n", h.Authors)
		}
		meta := []string{}
		if h.Date != "" {
			meta = append(meta, h.Date)
		} else if h.Year != "" && h.Year != "0" {
			meta = append(meta, h.Year)
		}
		if h.Venue != "" {
			meta = append(meta, h.Venue)
		}
		if len(meta) > 0 {
			fmt.Fprintf(&sb, "   %s\n", strings.Join(meta, " · "))
		}
		if h.URL != "" {
			fmt.Fprintf(&sb, "   url: %s\n", h.URL)
		}
		if h.DOI != "" {
			fmt.Fprintf(&sb, "   doi: %s\n", h.DOI)
		}
		if h.FreePDF != "" {
			fmt.Fprintf(&sb, "   FREE LEGAL FULL TEXT: %s\n", h.FreePDF)
		}
		if a := strings.TrimSpace(h.Abstract); a != "" {
			if len(a) > 700 {
				a = cutAtRune(a, 700) + "... [abstract truncated; web_fetch the url for the full text]"
			}
			fmt.Fprintf(&sb, "   abstract: %s\n", a)
		}
		fmt.Fprintf(&sb, "   via: %s\n", h.Backend)
	}
	// GORILLA FIX (2026-08-19): search results are titles, abstracts and
	// snippets written by whoever published the page. They came back raw and
	// undelimited, sitting in the history looking exactly like the user's own
	// words. See untrusted.go.
	//
	// GORILLA OVERRIDE (2026-10-23, owner's order): the taint mark that stood here is gone; it only ever raised permission dialogs. The fence stays: it labels the text for the model and asks nothing.
	return NewUntrustedTextResponse("search results", source, "", sb.String()), nil
}

// webSearchConsent is the sentence shown on the permission dialog.
//
// It describes the OUTCOME, not the string. A search term tells a reader
// nothing they can act on: you cannot tell from `ath9k rfkill regression`
// whether allowing it is wise, and reading it more carefully will not help.
// That is why per-query prompts get clicked through. What a person can actually
// decide about is what leaves the machine, what can be reached, and what cannot
// be taken back, so those are what this says.
//
// Deliberately not funny. This is the one dialog we want read rather than
// dismissed, and a joke in it reads as decoration.
func webSearchConsent(source, query string) string {
	var b strings.Builder
	b.WriteString("**Allowing web search for this session.** Worth ten seconds now, and then you are not asked again.\n\n")
	if source == "web" && searxngEndpoint() == "" && gorillaWebPath() != "" {
		source = "public search engines (" + gorillaWebEngines + ", and those of the older route when these refuse)"
	}
	fmt.Fprintf(&b, "**What happens.** Search terms go to %s and the results come back as text.\n\n", source)
	b.WriteString("**What it can reach.** The open web, through that one search service. Nothing on this machine: no files, no commands, no keys, no history.\n\n")
	b.WriteString("**What you cannot take back.** A term that has left the machine has left it, and terms are written by the model from what it is working on, so they can carry details of your conversation.\n\n")
	b.WriteString("**There is no list to show you.** The model writes each search as it goes. That is what you are approving: the activity, not a set of words anybody can read in advance.\n\n")
	b.WriteString("Pages are separate. Opening one still asks you, per site.\n\n")
	fmt.Fprintf(&b, "This search: `%s`\n\n", query)
	b.WriteString("**Allow** covers this one. **Allow for session** covers every search until you close the session. **Deny** means no search, and the model carries on without it.")
	return b.String()
}
