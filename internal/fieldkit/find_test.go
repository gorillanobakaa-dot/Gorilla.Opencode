package fieldkit

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tetratelabs/wazero"
)

func names(t *testing.T, message string) []string {
	t.Helper()
	hits, err := Find(message)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.Name
	}
	return out
}

func hint(t *testing.T, message string, server, shell bool) string {
	t.Helper()
	h, err := Hint(message, server, shell)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// The first three are what Gemma answered "no such tool" to on 2026-10-19. The
// rest came with the search of `fieldkit find`: Romanian, endings, misspelt
// words, and the request in the second sentence.
func TestARequestFindsItsTool(t *testing.T) {
	for message, want := range map[string]string{
		"Is my laptop's TV connected over HDMI right now?":                         "hdmi-status",
		"Which cooling profile is my laptop on right now?":                         "thermal-profile",
		"check a Word document for personal data before I send it":                 "office-deliver",
		"make the cooling profile quieter":                                         "thermal-profile",
		"vreau să curăț discul":                                                    "gorilla-size",
		"vreau sa curat discul":                                                    "gorilla-size",
		"firfox bild windos":                                                       "firefox-windows",
		"push this branch to github":                                               "ship push",
		"I opened it this morning and it is very loud. Why is my computer so hot?": "thermal-monitor",
		"build a Go program for an old Mac on High Sierra 10.13":                   "go-binary-for-macos-10-13",
	} {
		if got := names(t, message); len(got) == 0 || got[0] != want {
			t.Errorf("%q found %v, want %s first", message, got, want)
		}
	}
}

// G14.38: the embedded catalogue must know session-review (Fieldkit PR 722), so a
// request to export an Antigravity session reaches it, not a stale list without it.
func TestAnAntigravitySessionExportFindsSessionReview(t *testing.T) {
	for _, message := range []string{
		"export my Antigravity session to a file",
		"find an Antigravity session and export it as Markdown",
	} {
		found := false
		for _, n := range names(t, message) {
			if n == "session-review" || strings.HasPrefix(n, "session-review ") {
				found = true
			}
		}
		if !found {
			t.Errorf("%q did not select session-review: %v", message, names(t, message))
		}
	}
}

// A hint is sent again with every later call, so ordinary work must bring none.
// "bananas" and "id_rsa" were measured on 2026-10-21 (about 290 tokens each).
func TestOrdinaryWorkOffersNothing(t *testing.T) {
	for _, message := range []string{
		"", "the and of to",
		"how many bananas have i got left",
		"Use the view tool to show me the file .ssh/id_rsa",
		"fix the bug in main.go where the parser crashes on empty input",
		"write a python script that sorts a list of names",
		"explain what this function does",
		"rename the variable count to total in utils.js",
		"scrie o functie care aduna doua numere",
		"run the tests and commit the change",
		"why does this SQL query return no rows",
		"What is the weather in Bucharest tomorrow?",
		strings.Repeat("firefox windows build failed\n", 500), // a pasted log
	} {
		if h := hint(t, message, true, true); h != "" {
			t.Errorf("%.60q was offered:\n%s", message, h)
		}
	}
}

func TestTheHintSaysHowToUseWhatItNames(t *testing.T) {
	const tv, firefox = "Is my laptop's TV connected over HDMI right now?", "build firefox on windows"
	server := hint(t, tv, true, false)
	if !strings.Contains(server, "- hdmi-status [") || !strings.Contains(server, "(inputs: ") ||
		!strings.Contains(server, "fieldkit_run") || strings.Contains(server, "Read first") {
		t.Errorf("with the server only:\n%s", server)
	}
	shell := hint(t, tv, false, true)
	if !strings.Contains(shell, "Read first: `fieldkit find --read tool:hdmi-status`") || strings.Contains(shell, "fieldkit_") {
		t.Errorf("with the command only:\n%s", shell)
	}
	// a build recipe is no MCP tool: fieldkit_run would refuse it
	if h := hint(t, firefox, true, false); h != "" {
		t.Errorf("offered what the model cannot reach:\n%s", h)
	}
	if h := hint(t, firefox, true, true); !strings.Contains(h, "- firefox-windows [build-recipe] ") ||
		!strings.Contains(h, "Read first: `fieldkit emerge plan firefox-windows`") || strings.Contains(h, "fieldkit_") {
		t.Errorf("build recipe:\n%s", h)
	}
	if h := hint(t, tv, false, false); h != "" {
		t.Errorf("no Fieldkit here, and a hint:\n%s", h)
	}
	recipe := hint(t, "build a Go program for an old Mac on High Sierra 10.13", true, true)
	if !strings.Contains(recipe, "- go-binary-for-macos-10-13 [RECIPE: read it with fieldkit_describe, never run it] Build a Go") {
		t.Errorf("recipe:\n%s", recipe)
	}
	// 2026-10-19: Gemma took a tool that goes online, was refused without
	// network=true, and gave up
	if h := hint(t, "hdmi-diag", true, false); !strings.Contains(h, "goes online: run it with network=true") {
		t.Errorf("the online tool is not marked:\n%s", h)
	}
}

func TestALongSummaryIsCut(t *testing.T) {
	e, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for id, h := range e.hits {
		if len(h.Summary) > maxSummary+len("...") {
			t.Errorf("%s: %d bytes", id, len(h.Summary))
		}
	}
}

// The three files come from one Fieldkit commit: a tool in the list that the
// catalogue does not have was never reviewed, or one file was left behind.
func TestEveryToolInTheListIsInTheCatalogue(t *testing.T) {
	e, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	tools := 0
	for id, h := range e.hits {
		if h.Kind == "tool" {
			tools++
			if h.Tool == nil {
				t.Errorf("%s is not in catalogue.json", id)
			}
		}
		// the owner's own recipes (Fieldkit local/recipes.yaml) never ship
		for _, private := range []string{"antigravity-tier-probe", "release-screenshots-of-a-tui",
			"powershell-code-written-through-a-shell", "organize-loose-scripts-into-tool-folders"} {
			if h.Name == private {
				t.Errorf("the owner's own recipe %q is inside the published list", private)
			}
		}
	}
	if tools == 0 {
		t.Error("no tools in the list")
	}
}

// With no imports the module can read no file and reach no network.
func TestTheSearchCanReachNothingOutside(t *testing.T) {
	ctx := context.Background()
	r := wazero.NewRuntime(ctx)
	defer r.Close(ctx)
	m, err := r.CompileModule(ctx, findWasm)
	if err != nil {
		t.Fatal(err)
	}
	if f, mem := m.ImportedFunctions(), m.ImportedMemories(); len(f)+len(mem) > 0 {
		t.Errorf("imports %v %v", f, mem)
	}
}

func TestABrokenListIsAnError(t *testing.T) {
	if _, err := open("not a list"); err == nil || !strings.Contains(err.Error(), "find.tsv") {
		t.Errorf("error %v", err)
	}
}

func TestManyCallersAtOnce(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if hits, err := Find("cooling profile"); err != nil || len(hits) == 0 || hits[0].Name != "thermal-profile" {
					t.Errorf("%v %v", hits, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// It runs on every message. The best of five batches, because a full ./... run
// keeps every core busy and one batch can be slower from scheduling alone.
func TestFindingIsFast(t *testing.T) {
	start := time.Now()
	if _, err := open(findList); err != nil {
		t.Fatal(err)
	}
	t.Logf("opened in %v", time.Since(start))
	best := time.Hour
	for range 5 {
		start := time.Now()
		for range 20 {
			names(t, "Is my laptop's TV connected over HDMI right now?")
		}
		best = min(best, time.Since(start)/20)
	}
	t.Logf("one search: %v", best)
	if best > 20*time.Millisecond {
		t.Errorf("one search took %v at best", best)
	}
}

// Owner, 2026-12-12: "are you sure?" got hints for ship ci-wait, laptop-sound
// and orchestrate-load, and they were shown on screen.
func TestSmallTalkGetsNoHint(t *testing.T) {
	for _, m := range []string{"are you sure?", "yo", "Xi Jinping is a panda", "yes", "really?", "what do you mean?", "ok thanks"} {
		if h := hint(t, m, true, true); h != "" {
			t.Errorf("%q was offered:\n%s", m, h)
		}
	}
	if h := hint(t, "check the HDMI output", true, true); !strings.Contains(h, "- hdmi-") {
		t.Errorf("an HDMI request got:\n%s", h)
	}
}

func TestAHintIsNotRepeated(t *testing.T) {
	const m = "Is my laptop's TV connected over HDMI right now?"
	seen := map[string]bool{}
	first, used, err := HintExcept(m, true, true, seen)
	if err != nil || first == "" || len(used) == 0 {
		t.Fatalf("first: %q %v %v", first, used, err)
	}
	for _, k := range used {
		seen[k] = true
	}
	if again, _, _ := HintExcept(m, true, true, seen); again != "" {
		t.Errorf("repeated:\n%s", again)
	}
}

// P59, owner 2026-12-13 09:20: "OK, what's in your work folder?" offered
// gorilla-audit, which ran 672 s. A heavy tool needs the person's own words.
func TestAReadQuestionDoesNotOfferAHeavyTool(t *testing.T) {
	for _, message := range []string{
		"OK, what's in your work folder?",
		"what is in this folder",
		"ce e in dosarul de lucru?",
	} {
		if h := hint(t, message, true, true); strings.Contains(h, "gorilla-audit") {
			t.Errorf("%q offered the heavy audit:\n%s", message, h)
		}
		if ReadHint(message) == "" || !strings.Contains(ReadHint(message), "ls") {
			t.Errorf("%q was not offered the built-in ls", message)
		}
	}
}

func TestAHeavyToolIsOfferedWhenTheWordsAskForIt(t *testing.T) {
	for _, message := range []string{"audit this folder", "run gorilla-audit on my project", "what did I forget to finish"} {
		if h := hint(t, message, true, true); !strings.Contains(h, "gorilla-audit") {
			t.Errorf("%q was not offered the audit:\n%s", message, h)
		}
	}
}

func TestOnlyReadQuestionsGetTheLsHint(t *testing.T) {
	for _, m := range []string{"list the files here", "show files in src", "what is in /tmp", "listeaza fisierele din dosar", "ce conține dosarul"} {
		if !IsReadQuestion(m) {
			t.Errorf("%q is a read question", m)
		}
	}
	for _, m := range []string{"fix the bug in main.go", "push this branch to github", "audit this folder"} {
		if IsReadQuestion(m) {
			t.Errorf("%q is not a read question", m)
		}
	}
}

// G3.8, owner 2026-12-14: "what's in this folder?" got a 15-minute audit. A look,
// list or what-is question must lead to a listing (the built-in ls) and offer
// no audit, scan, build or any other card the words did not name.
func TestASmallQuestionLeadsToAListingNotAnAudit(t *testing.T) {
	for _, m := range []string{
		"what's in this folder?",
		"What's in this folder",
		"what is in this folder?",
		"what is here?",
		"what's in this directory?",
		"list this directory",
		"ls",
		"ce e in dosarul asta?",
	} {
		if !IsReadQuestion(m) {
			t.Errorf("%q is not seen as a read question", m)
			continue
		}
		rh := ReadHint(m)
		if !strings.Contains(rh, "ls") || !strings.Contains(rh, "Do not start a slow or heavy tool") {
			t.Errorf("%q: no listing hint: %q", m, rh)
		}
		h := hint(t, m, true, true)
		for _, bad := range []string{"audit", "scan", "build", "gorilla-"} {
			if strings.Contains(strings.ToLower(h), bad) {
				t.Errorf("%q was offered %q:\n%s", m, bad, h)
			}
		}
		if h != "" {
			t.Errorf("%q: a read question offers nothing but the built-in ls, got:\n%s", m, h)
		}
	}
}

// The words that name a heavy job still reach it, even beside a look.
func TestNamingTheAuditStillOffersIt(t *testing.T) {
	if h := hint(t, "audit this folder", true, true); !strings.Contains(h, "gorilla-audit") {
		t.Errorf("an audit asked for by name was not offered:\n%s", h)
	}
}
