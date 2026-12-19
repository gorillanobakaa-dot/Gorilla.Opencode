// Package fieldkit finds what Fieldkit has for a person's request, in-process,
// so the fitting names can be put in front of the model before it answers.
//
// GORILLA (2026-10-19). Measured that day with Gemma 4 E2B through the
// Fieldkit MCP server: asked about the TV, an Office file and the cooling
// profile, it read the server's ten entry points and answered "no such tool"
// without ever calling discover; a "START HERE, search first" description did
// not change that. A model that never takes the search path cannot be talked
// into it (see the note on DeferredCatalogueBlock in llm/tools/toolsearch.go).
// So the search is done for it: here, in milliseconds, with no server start.
//
// GORILLA (2026-12-07). The search is the one behind `fieldkit find`, not a
// second one written here: find.wasm is Fieldkit's rust/fieldkit-find, a module
// with no imports, so it can reach neither files nor the network. find.tsv is
// its list, catalogue.json what a model needs to call a reviewed tool. All
// three are generated from one Fieldkit commit (catalogue.json names it), never
// edited: fieldkit emerge run fieldkit-find-opencode --var opencode=CHECKOUT
package fieldkit

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

//go:embed catalogue.json
var catalogueJSON []byte

//go:embed find.wasm
var findWasm []byte

//go:embed find.tsv
var findList string

// Tool is one catalogue entry: what a model needs to pick and call a tool.
type Tool struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Harness is the job the tool belongs to (Fieldkit's fieldkit/desk/domains.yaml).
	Harness string `json:"harness"`
	Trust   string `json:"trust"`
	Safety  string `json:"safety"`
	// Online: the tool goes off the machine (its card has the network effect).
	Online bool `json:"online"`
	// Cost is quick, slow or heavy (the card's `cost`, absent = quick). A heavy
	// tool is offered only when the words ask for that job (see explicit).
	Cost   string `json:"cost,omitempty"`
	Inputs []struct {
		Name     string `json:"name"`
		Required bool   `json:"required"`
	} `json:"inputs"`
}

// Hit is one thing found: a tool, a command, a build recipe, a skill...
type Hit struct {
	Kind, Name, Summary string
	// Read is the shell command that explains it and changes nothing.
	Read string
	// Phrases are the requests the card names for itself ("audit this folder").
	Phrases []string
	// Tool is set for a tool, nil for everything else.
	Tool *Tool
}

// maxSummary keeps a hint small: it is sent again with every later call.
const maxSummary = 240

func short(s string) string {
	if len(s) <= maxSummary {
		return s
	}
	return strings.ToValidUTF8(s[:maxSummary], "") + "..."
}

type engine struct {
	mu   sync.Mutex // the module answers one caller at a time
	mod  api.Module
	hits map[string]Hit
}

// Load opens the search once. Later calls cost nothing.
var Load = sync.OnceValues(func() (*engine, error) { return open(findList) })

func open(list string) (*engine, error) {
	catalogue, err := readCatalogue()
	if err != nil {
		return nil, err
	}
	tools := map[string]*Tool{}
	for i := range catalogue.Tools {
		tools[catalogue.Tools[i].ID] = &catalogue.Tools[i]
	}
	e := &engine{hits: map[string]Hit{}}
	for _, line := range strings.Split(list, "\n") {
		// ID, kind, the name shown to a person, summary, other names, command, then what later formats add
		f := strings.Split(line, "\t")
		if len(f) < 6 {
			continue
		}
		_, name, _ := strings.Cut(f[0], ":")
		h := Hit{Kind: f[1], Name: name, Summary: short(f[3]), Read: f[5]}
		for _, p := range strings.Split(f[4], "|") {
			if p = normalize(p); p != "" {
				h.Phrases = append(h.Phrases, p)
			}
		}
		switch h.Kind {
		case "tool":
			h.Tool = tools[name]
			h.Read = "fieldkit find --read " + f[0] // the short page, not the whole card
		case "procedure":
			h.Summary = short(f[2]) // its title says what it does, the summary what went wrong
		}
		e.hits[f[0]] = h
	}
	ctx := context.Background()
	mod, err := wazero.NewRuntime(ctx).Instantiate(ctx, findWasm)
	if err != nil {
		return nil, fmt.Errorf("find.wasm: %w", err)
	}
	e.mod = mod
	refused, err := e.call("fieldkit_find_open", list)
	if err == nil && refused != "" {
		err = errors.New("find.tsv: " + refused)
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

// Harness is one job's group of tools: its id, what it is for, how many reviewed tools it holds.
type Harness struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Tools int    `json:"tools"`
}

type catalogueFile struct {
	Harnesses []Harness `json:"harnesses"`
	Tools     []Tool    `json:"tools"`
}

func readCatalogue() (catalogueFile, error) {
	var c catalogueFile
	if err := json.Unmarshal(catalogueJSON, &c); err != nil {
		return c, fmt.Errorf("catalogue.json: %w", err)
	}
	return c, nil
}

// Harnesses are the groups the catalogue names, one per job (github, windows, files...).
func Harnesses() ([]Harness, error) {
	c, err := readCatalogue()
	return c.Harnesses, err
}

// HarnessBlock is the short list put in the system prompt: one line per harness, so a model knows what Fieldkit has
// before it writes a script. The cards themselves come on demand (fieldkit_find, then fieldkit_describe NAME).
// Empty when the catalogue names no harness or no tool can be called (server and shell both false).
func HarnessBlock(server, shell bool) string {
	hs, err := Harnesses()
	if err != nil || len(hs) == 0 || (!server && !shell) {
		return ""
	}
	// P54: ONE constant line, however many harnesses and tools Fieldkit grows
	// to. The list of harnesses is behind discover, not in every request.
	if server {
		return "[Fieldkit: fieldkit_discover WORDS before scripting]\n"
	}
	return "[Fieldkit: before scripting, run `fieldkit find WORDS`]\n"
}

// shortTitle keeps a harness title to its first few words: this line ships every turn.
func shortTitle(t string) string {
	if i := strings.Index(t, " ("); i > 0 {
		t = t[:i]
	}
	if len(t) > 32 {
		if i := strings.LastIndex(t[:32], " "); i > 0 {
			t = t[:i]
		}
	}
	return t
}

// call hands text to one of the module's functions and returns the text it
// answers with (rust/fieldkit-find/src/wasm.rs).
func (e *engine) call(name, text string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ctx := context.Background()
	at, err := e.mod.ExportedFunction("fieldkit_find_input").Call(ctx, uint64(len(text)))
	if err != nil {
		return "", err
	}
	if !e.mod.Memory().WriteString(uint32(at[0]), text) {
		return "", errors.New("the search gave no room for its input")
	}
	out, err := e.mod.ExportedFunction(name).Call(ctx)
	if err != nil {
		return "", err
	}
	answer, ok := e.mod.Memory().Read(uint32(out[0]>>32), uint32(out[0]))
	if !ok {
		return "", errors.New("the search answered outside its memory")
	}
	return string(answer), nil
}

// Find returns at most three things that fit a message, best first. Most
// messages are not about Fieldkit and find nothing.
func Find(message string) ([]Hit, error) {
	e, err := Load()
	if err != nil {
		return nil, err
	}
	ids, err := e.call("fieldkit_find_offer", message)
	if err != nil {
		return nil, err
	}
	var hits []Hit
	for _, id := range strings.Split(ids, "\n") {
		if h, ok := e.hits[id]; ok {
			hits = append(hits, h)
		}
	}
	return hits, nil
}

// Hint is the short block put beside the person's message: what fits, by exact
// name, and how to use it. Empty when nothing fits. server: Fieldkit's MCP
// tools can be called. shell: the fieldkit command is on this computer.
func Hint(message string, server, shell bool) (string, error) {
	h, _, err := HintExcept(message, server, shell, nil)
	return h, err
}

// HintExcept is Hint without the things in seen (keys "kind:name"), which the
// model already got in this conversation; it also returns the keys it used.
// No hint at all unless the message has a task word (see hasTaskWord).
func HintExcept(message string, server, shell bool, seen map[string]bool) (string, []string, error) {
	if (!server && !shell) || !hasTaskWord(message) {
		return "", nil, nil
	}
	found, err := Find(message)
	if err != nil {
		return "", nil, err
	}
	var hits []Hit
	var used []string
	readQuestion := IsReadQuestion(message)
	// P148 (#5): "Do JOB 1" holds one word of content; the fuzzy search answered
	// it with an unrelated tool ("sessions-nested"). With so little to go on, only
	// a tool the person's own words name is offered.
	thin := contentWordCount(message) < 2
	for _, h := range found {
		if thin && !explicit(h, message) {
			continue
		}
		if h.Tool != nil && h.Tool.Cost == "heavy" && !explicit(h, message) {
			continue // P59: "what is in your work folder?" must never start an audit
		}
		// G3.8: a look/list/what-is question is answered by the built-in ls, view
		// and find (ReadHint). Nothing else is offered unless the words name it,
		// so no command, skill or recipe card (an audit, a scan, a build) rides
		// along with it.
		if readQuestion && !explicit(h, message) {
			continue
		}
		if k := h.Kind + ":" + h.Name; !seen[k] {
			hits = append(hits, h)
			used = append(used, k)
		}
	}
	var rows strings.Builder
	calls := false // a line that needs the server
	for _, h := range hits {
		switch {
		case h.Kind == "procedure" && server:
			calls = true
			fmt.Fprintf(&rows, "- %s [RECIPE: read it with fieldkit_describe, never run it] %s\n", h.Name, h.Summary)
		case h.Tool != nil && server:
			calls = true
			fmt.Fprintf(&rows, "- %s [%s] %s (inputs: %s)\n", h.Name, facts(h.Tool, ", goes online: run it with network=true"),
				h.Summary, inputs(h.Tool))
		case h.Tool != nil && shell:
			fmt.Fprintf(&rows, "- %s [%s] %s Read first: `%s`\n", h.Name, facts(h.Tool, ", goes online"), h.Summary, h.Read)
		case h.Kind != "tool" && shell:
			fmt.Fprintf(&rows, "- %s [%s] %s Read first: `%s`\n", h.Name, h.Kind, h.Summary, h.Read)
		}
	}
	if rows.Len() == 0 {
		return "", nil, nil
	}
	head := "[Gorilla: Fieldkit tools that match this request. Prefer one of these to guessing or doing it by hand"
	if calls {
		head += ": call fieldkit_describe with the exact name, then fieldkit_run. A read-only tool changes nothing. " +
			"A RECIPE is how this was done before on this computer: read it with fieldkit_describe and follow it; " +
			"never run it"
	}
	if strings.Contains(rows.String(), "Read first: `") {
		head += ". Where a line says Read first, run that command in the shell: it explains and changes nothing"
	}
	return head + ".]\n" + rows.String(), used, nil
}

// chatWords are words that carry no task: articles, pronouns, "to be", question
// words and the small talk of a conversation ("are you sure?"). A message made
// only of these names nothing to look up; the search's fuzzy match must not
// answer it with unrelated tools (owner, 2026-12-12).
var chatWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`a an the and or but so if then than that this these those it its is are was were be been being am do does did done have has had having can could will would shall should may might must i me my mine we us our you your he him his she her they them their what who whom whose which when where why how not no yes yeah yep ok okay sure really truly certain certainly right wrong correct just only also very too much many more most some any all of to in on at by for with from as about into out up down off over again once there here now still even ever never always maybe perhaps think thought mean means meant say said says tell told ask asked know knew thanks thank please hello hi hey yo sup bye good great nice fine well cool wow hmm huh oh ah lol da nu bine multumesc salut sunt esti este suntem sigur sigura chiar de la in pe cu si sau dar ce cine cum unde cand`) {
		m[w] = true
	}
	return m
}()

// hasTaskWord is true when the message holds a word that is not small talk.
// Names, nouns and verbs of a task pass; "are you sure?" does not.
func hasTaskWord(message string) bool {
	words := strings.FieldsFunc(strings.ToLower(message), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, w := range words {
		if len(w) >= 3 && !chatWords[w] {
			return true
		}
	}
	return false
}

// contentWordCount counts the words of a message that carry a task: three
// letters or more, and not small talk or a bare instruction word.
func contentWordCount(message string) int {
	n := 0
	for _, w := range strings.FieldsFunc(strings.ToLower(message), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(w) >= 3 && !chatWords[w] {
			n++
		}
	}
	return n
}

func facts(t *Tool, online string) string {
	s := t.Trust + ", " + t.Safety
	if t.Online {
		s += online
	}
	return s
}

func inputs(t *Tool) string {
	var names []string
	for _, i := range t.Inputs {
		n := i.Name
		if !i.Required {
			n += "?"
		}
		names = append(names, n)
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// normalize lowercases and keeps single spaces between letters and digits.
func normalize(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-'
	}), " ")
}

// explicit is true when the message holds the tool's name or one of the
// phrases its card names for itself, word for word. The fuzzy search finds
// candidates; for a heavy tool only the person's own words may choose it.
func explicit(h Hit, message string) bool {
	m := " " + normalize(message) + " "
	if strings.Contains(m, " "+normalize(h.Name)+" ") {
		return true
	}
	for _, p := range h.Phrases {
		if strings.Contains(m, " "+p+" ") {
			return true
		}
	}
	return false
}

// readWords start a question about what a folder or file holds. English and
// Romanian; the matcher knows no other language yet.
var readPhrases = []string{
	"what is in", "what s in", "whats in", "what are in", "what do you have in", "what is inside", "what s inside",
	"what is here", "what s here", "whats here", "what do i have here", "what is in here", "what is this folder", "what s this folder",
	"what is this directory", "what s this directory", "what is in this directory", "list the directory", "list this directory", "list directory",
	"list the files", "list files", "list the folder", "list folder", "ls", "show files", "show me the files", "show the files", "show folder", "files in", "contents of", "content of",
	"what files", "which files", "see the files", "look in", "look at the folder",
	"ce este in", "ce e in", "ce am in", "ce ai in", "ce fisiere", "ce contine", "listeaza", "arata fisierele", "arata-mi fisierele",
	"afiseaza fisierele", "continutul", "fisierele din", "lista de fisiere",
}

// IsReadQuestion is true for "what is in your work folder?", "list the files",
// "ce e in dosar?": a question one built-in call answers in a second.
func IsReadQuestion(message string) bool {
	m := " " + strings.NewReplacer("ă", "a", "â", "a", "î", "i", "ș", "s", "ş", "s", "ț", "t", "ţ", "t").Replace(normalize(message)) + " "
	for _, p := range readPhrases {
		if strings.Contains(m, " "+p+" ") {
			return true
		}
	}
	return false
}

// ReadHint tells the model to use the cheap built-in tools first for a read
// question, "" for any other message.
func ReadHint(message string) string {
	if !IsReadQuestion(message) {
		return ""
	}
	return "[Gorilla: a question about what a folder or file holds: use the built-in ls, view and find tools first. " +
		"They answer in a second. Do not start a slow or heavy tool for it.]\n"
}
