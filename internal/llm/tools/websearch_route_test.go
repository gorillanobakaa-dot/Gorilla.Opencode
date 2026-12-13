package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestASearchWithNoSourceGoesToTheWebWhenThereIsOne(t *testing.T) {
	if got := defaultSearchSource(true); got != "web" {
		t.Errorf("with a web route: got %s, want web", got)
	}
	if got := defaultSearchSource(false); got != "scholar" {
		t.Errorf("with no web route: got %s, want scholar", got)
	}
}

// Seen live on 2026-12-07: lynx worked, and the description said the web is off.
func TestTheDescriptionSaysTheWebWorksWithoutSearxNG(t *testing.T) {
	t.Setenv(searxngEnvVar, "")
	t.Setenv(webReaderEnvVar, "builtin")
	d := webSearchDescription()
	if !strings.Contains(d, "IS CONFIGURED") || strings.Contains(d, "NOT configured") {
		t.Errorf("a machine that can search must say so:\n%s", d)
	}
	if strings.Contains(d, "private SearXNG)") || !strings.Contains(d, "see the query") {
		t.Errorf("public engines must not be described as private:\n%s", d)
	}
}

func TestAPageLynxCannotOpenIsReadByTheBuiltInReader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(fakeResultsPage))
	}))
	defer srv.Close()
	tool := &webSearchTool{client: srv.Client()}
	noLynx := filepath.Join(t.TempDir(), "lynx-that-fails")
	text, err := tool.lynxOrReader(context.Background(), noLynx, srv.URL+"/search?q=x")
	if err != nil || len(parseLynxDump(text, "fake.invalid", 5)) == 0 {
		t.Fatalf("no results from the reader: %v\n%s", err, text)
	}
	srv.Close()
	if _, err := tool.lynxOrReader(context.Background(), noLynx, srv.URL); err == nil ||
		!strings.Contains(err.Error(), "lynx:") || !strings.Contains(err.Error(), "built-in reader:") {
		t.Errorf("both failures must be named: %v", err)
	}
}

// From a Brave page of 2026-12-07 as lynx prints it with lynxArgs.
const braveWide = `
   [14]
   🌐
   AccuWeather
   https://accuweather.com › en › ro › bucharest › 287430 › current-weather › 287430
   Bucharest, Bucharest, Romania Current Weather | AccuWeather
   Bucharest is currently Cloudy with a temperature of 28°.

References

  14. https://search.brave.com/go/v1/AAA
`

func TestALongAddressIsNotTheTitleAndTheDegreeSignSurvives(t *testing.T) {
	hits := parseLynxDump(braveWide, "brave.com", 5)
	if len(hits) != 1 || !strings.HasPrefix(hits[0].Title, "Bucharest, Bucharest, Romania Current Weather") ||
		!strings.Contains(hits[0].Abstract, "28°") || !strings.Contains(hits[0].Abstract, "current-weather › 287430") {
		t.Fatalf("hits = %+v", hits)
	}
	args := strings.Join(lynxArgs("https://example.org/"), " ")
	for _, want := range []string{"-width=1000", "-display_charset=utf-8", "-assume_charset=utf-8"} {
		if !strings.Contains(args, want) {
			t.Errorf("lynx is started without %s: %s", want, args)
		}
	}
	if !strings.HasSuffix(args, " https://example.org/") {
		t.Errorf("the address must come last: %s", args)
	}
}

// A whole Brave page of 2026-12-07 as lynx prints it with lynxArgs.
func TestAWholeBravePageGivesTitledResults(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("testdata", "brave-weather-20261207.txt"))
	if err != nil {
		t.Fatal(err)
	}
	hits := parseLynxDump(strings.ReplaceAll(string(page), "\r\n", "\n"), "brave.com", 8)
	if len(hits) != 8 {
		t.Fatalf("want 8 results, got %d: %+v", len(hits), hits)
	}
	for _, h := range hits {
		if strings.Contains(h.Title, "›") || !strings.Contains(strings.ToLower(h.Title), "weather") {
			t.Errorf("not a title: %q (%s)", h.Title, h.URL)
		}
	}
}

func TestACaptchaIsAnAnswerAndIsNotAskedAgain(t *testing.T) {
	failed := "\nLooking up www.ecosia.org\nMaking HTTPS connection to www.ecosia.org\nRetrying connection without TLS.\n"
	captcha := "\n   This page needs JavaScript. Brave Search decided to schedule a captcha for you.\n\nReferences\n\n   1. https://search.brave.com/\n"
	if !lynxNeverConnected(failed) || !lynxNeverConnected("") {
		t.Error("a failed connection must go to the built-in reader")
	}
	if lynxNeverConnected(captcha) {
		t.Error("a captcha page is a refusal, not a failed connection")
	}

	oldEngines, oldWait := lynxEngines, lynxWait
	lynxEngines, lynxWait = []lynxEngine{{"Brave", "https://search.brave.com/search?q=%s", "brave.com"}}, func(context.Context, string) error { return nil }
	t.Cleanup(func() { lynxEngines, lynxWait = oldEngines, oldWait })
	_, err := newTestTool().searchTextEngines(context.Background(), "x", 5, "lynx",
		func(context.Context, string) (string, error) { return captcha, nil })
	if err == nil || !strings.Contains(err.Error(), "asked for a captcha") {
		t.Errorf("the refusal must be named: %v", err)
	}
}

// Brave's captcha page of 2026-12-07 as lynx prints it.
const braveCaptcha = `
   #[1]Brave Search [2]Ask Brave

   [3]Brave logo Brave logo

This page needs JavaScript to function.

   Your request has been flagged as being suspicious and Brave Search decided to schedule a captcha for you. Unfortunately, your browser does not seem to have JavaScript enabled.
   Here are a few things you can do:
     * If you are using the Brave Browser with scripts blocked, you can enable scripts again for Brave Search then reload this page.
     * If you are using the Tor browser with its [4]safest security level, you can selectively enable JavaScript on Brave Search via the noscript extension toggle then reload this page.
     * If the above does not match your situation, make sure that your browser supports JavaScript and that no extension is currently disabling JavaScript on Brave Search.

References

   1. https://search.brave.com/opensearch.xml
   2. https://search.brave.com/opensearch.ask.xml
   3. https://search.brave.com/
   4. https://tb-manual.torproject.org/security-settings/#safest
`

func TestACaptchaPageGivesNoResultAndTheNextEngineIsTried(t *testing.T) {
	if len(parseLynxDump(braveCaptcha, "brave.com", 5)) == 0 {
		t.Fatal("the page no longer yields its stray link, so this test proves nothing")
	}
	oldEngines, oldWait := lynxEngines, lynxWait
	lynxEngines = []lynxEngine{
		{"Brave", "https://search.brave.com/search?q=%s", "brave.com"},
		{"Next", "https://next.invalid/search?q=%s", "next.invalid"},
	}
	lynxWait = func(context.Context, string) error { return nil }
	t.Cleanup(func() { lynxEngines, lynxWait = oldEngines, oldWait })
	ctx, warns := withSearchWarnings(context.Background())
	hits, err := newTestTool().searchTextEngines(ctx, "x", 5, "lynx", func(_ context.Context, target string) (string, error) {
		if strings.Contains(target, "brave") {
			return braveCaptcha, nil
		}
		return braveWide, nil
	})
	if err != nil || len(hits) == 0 || hits[0].Backend != "lynx/Next" {
		t.Fatalf("the next engine must answer: %v %+v", err, hits)
	}
	if w := strings.Join(*warns, " "); !strings.Contains(w, "Brave (asked for a captcha") {
		t.Errorf("the refusal must be named: %q", w)
	}
	if isCaptchaPage("ten results about captcha", 8) {
		t.Error("a search about captchas is not a refusal")
	}
}

func TestABusyEngineIsGivenTheWaitItAskedForOnce(t *testing.T) {
	const busy = "Error\nWait For A Moment\nThe search engine is currently barraged by queries from bots\nPlease wait for 1 seconds.\n"
	oldEngines, oldWait, oldPause := lynxEngines, lynxWait, pauseFor
	t.Cleanup(func() { lynxEngines, lynxWait, pauseFor = oldEngines, oldWait, oldPause })
	lynxEngines, lynxWait = []lynxEngine{{"Marginalia", "https://m.invalid/search?q=%s", "m.invalid"}}, func(context.Context, string) error { return nil }
	var waited []time.Duration
	pauseFor = func(_ context.Context, d time.Duration) bool { waited = append(waited, d); return true }

	calls := 0
	run := func(busyTimes int) ([]searchHit, error) {
		calls, waited = 0, nil
		return newTestTool().searchTextEngines(context.Background(), "x", 5, "lynx", func(context.Context, string) (string, error) {
			calls++
			if calls <= busyTimes {
				return busy, nil
			}
			return braveWide, nil
		})
	}
	if hits, err := run(1); err != nil || len(hits) == 0 || len(waited) != 1 || waited[0] != 2*time.Second {
		t.Errorf("one wait, then the results: %v %+v, waited %v", err, hits, waited)
	}
	if _, err := run(9); err == nil || calls != 2 {
		t.Errorf("an engine that stays busy is asked twice and no more: %d calls, %v", calls, err)
	}
	if askedToWait("Please wait for 600 seconds.") != 0 || askedToWait(braveWide) != 0 {
		t.Error("a long wait or a page of results is not waited for")
	}
}
