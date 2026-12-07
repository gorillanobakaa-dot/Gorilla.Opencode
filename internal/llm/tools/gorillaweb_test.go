package tools

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// withGorillaWeb makes the program present and answer with out.
func withGorillaWeb(t *testing.T, out string, err error) *[][]string {
	t.Helper()
	t.Setenv(gorillaWebEnvVar, "gorilla-web-stub")
	calls := &[][]string{}
	old := runGorillaWeb
	runGorillaWeb = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		*calls = append(*calls, args)
		return []byte(out), err
	}
	t.Cleanup(func() { runGorillaWeb = old })
	return calls
}

func fetchWith(t *testing.T, input string) ToolResponse {
	t.Helper()
	ctx := context.WithValue(context.Background(), SessionIDContextKey, "s1")
	ctx = context.WithValue(ctx, MessageIDContextKey, "m1")
	resp, err := NewFetchTool(&recordingPermissions{grant: true}).Run(ctx, ToolCall{Name: FetchToolName, Input: input})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

const oldRoutePage = "<html><body><p>" + "The older route read this page. The older route read this page. " +
	"The older route read this page. The older route read this page. The older route read this page. " +
	"The older route read this page. The older route read this page.</p></body></html>"

func TestWebFetchReadsThroughGorillaWeb(t *testing.T) {
	serveHTML(t, oldRoutePage)
	calls := withGorillaWeb(t, `{"status":"PARTIAL","url":"http://example.com/b","title":"T","notes":["a note"],
		"blocks":[{"kind":"text","text":"new words"},{"kind":"code","lang":"go","text":"x := 1"}],"next":"abc:1.0"}`, nil)
	got := fetchWith(t, `{"url":"http://example.com/a"}`).Content
	for _, want := range []string{"# T\n\nnew words", "```go\nx := 1\n```", "read by Gorilla.Web", "final address http://example.com/b", "a note", "rest was NOT read"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "older route") || len(*calls) != 1 || !slices.Contains((*calls)[0], "--links") {
		t.Errorf("calls %v, answer:\n%s", *calls, got)
	}
	t.Setenv(browserFallbackEnvVar, "0")
	fetchWith(t, `{"url":"http://example.com/a","format":"text"}`)
	if last := strings.Join((*calls)[1], " "); !strings.Contains(last, "--js off") || strings.Contains(last, "--links") {
		t.Errorf("scripts switched off, text asked: %s", last)
	}
}

func TestWebFetchFallsBackFromGorillaWeb(t *testing.T) {
	for name, c := range map[string]struct {
		out, says string
		err       error
	}{
		"a refusal":            {`{"status":"HTTP_ERROR","detail":"503","retryable":true}`, "HTTP_ERROR 503", errors.New("exit status 1")},
		"a crash":              {"", "exit status 3", errors.New("exit status 3")},
		"not JSON":             {"hello", "unreadable output", nil},
		"no text":              {`{"status":"OK","url":"http://example.com/a","blocks":[]}`, "no readable text", nil},
		"a private address":    {`{"status":"OK","url":"http://127.0.0.1/x","blocks":[{"kind":"text","text":"secret"}]}`, "refused address", nil},
		"no address it was at": {`{"status":"OK","blocks":[{"kind":"text","text":"secret"}]}`, "refused address", nil},
	} {
		t.Run(name, func(t *testing.T) {
			serveHTML(t, oldRoutePage)
			withGorillaWeb(t, c.out, c.err)
			got := fetchWith(t, `{"url":"http://example.com/a"}`)
			if got.IsError || !strings.Contains(got.Content, "The older route read this page") ||
				!strings.Contains(got.Content, c.says) || strings.Contains(got.Content, "secret") {
				t.Errorf("answer:\n%s", got.Content)
			}
		})
	}
}

func TestWebFetchLeavesRawAndNarrowedPagesToTheOlderRoute(t *testing.T) {
	serveHTML(t, oldRoutePage)
	calls := withGorillaWeb(t, `{"status":"OK","url":"http://example.com/a","blocks":[{"kind":"text","text":"new"}]}`, nil)
	for _, in := range []string{`{"url":"http://example.com/a","format":"html"}`, `{"url":"http://example.com/a","selector":"p"}`} {
		if got := fetchWith(t, in); !strings.Contains(got.Content, "older route") {
			t.Errorf("%s:\n%s", in, got.Content)
		}
	}
	if len(*calls) != 0 {
		t.Errorf("it was asked: %v", *calls)
	}
}

func TestGorillaWebSearchThenTheOlderRoute(t *testing.T) {
	answer := func(engine string) string {
		return `{"status":"OK","url":"search:` + engine + `","notes":["3 results","failed: google JS_REQUIRED"],"blocks":[
			{"kind":"link","text":"1. Go 1.27. Notes [go.dev]\nhttps://go.dev/doc\nWhat is new"},{"kind":"text","text":"not a result"}]}`
	}
	older := func(hits []searchHit, err error) webSearchFunc {
		return func(context.Context, string, int) ([]searchHit, error) { return hits, err }
	}
	old := []searchHit{{Title: "old"}}
	for _, c := range []struct {
		name, out string
		older     webSearchFunc
		title     string
		fails     string
	}{
		{"a good engine is enough", answer("brave"), older(old, nil), "Go 1.27. Notes [go.dev]", ""},
		{"the older route before Marginalia", answer("marginalia"), older(old, nil), "old", ""},
		{"Marginalia when the older route has nothing", answer("marginalia"), older(nil, errors.New("blocked")), "Go 1.27. Notes [go.dev]", ""},
		{"it refuses", `{"status":"CAPTCHA_REQUIRED","detail":"d"}`, older(old, nil), "old", ""},
		{"it finds nothing", `{"status":"OK","url":"search:brave","blocks":[]}`, older(old, nil), "old", ""},
		{"both fail", `{"status":"CAPTCHA_REQUIRED","detail":"d"}`, older(nil, errors.New("blocked")), "", "CAPTCHA_REQUIRED d; lynx: blocked"},
		{"no older route", `{"status":"CAPTCHA_REQUIRED","detail":"d"}`, nil, "", "CAPTCHA_REQUIRED"},
	} {
		calls := withGorillaWeb(t, c.out, nil)
		ctx, warnings := withSearchWarnings(context.Background())
		hits, err := gorillaWebThen("lynx", c.older)(ctx, "--provider bing go", 25)
		if c.fails != "" {
			if err == nil || !strings.Contains(err.Error(), c.fails) || len(hits) != 0 {
				t.Errorf("%s: %v %v", c.name, hits, err)
			}
			continue
		}
		if err != nil || len(hits) != 1 || hits[0].Title != c.title {
			t.Errorf("%s: %v %v", c.name, hits, err)
		}
		if len(*warnings) == 0 {
			t.Errorf("%s: what failed is not said", c.name)
		}
		if a := (*calls)[0]; a[1] != "provider bing go" || a[3] != "20" {
			t.Errorf("%s: arguments %q", c.name, a)
		}
	}
}

// Marginalia answered, the older route is blocked or not there: Bing is asked.
func TestGorillaWebAsksBingBeforeItSettlesForMarginalia(t *testing.T) {
	for _, bingWorks := range []bool{true, false} {
		withGorillaWeb(t, "", nil)
		runGorillaWeb = func(_ context.Context, _ string, args ...string) ([]byte, error) {
			engine := "marginalia"
			if slices.Contains(args, "bing") {
				if engine = "bing"; !bingWorks {
					return []byte(`{"status":"RATE_LIMITED","detail":"d"}`), nil
				}
			}
			return []byte(`{"status":"OK","url":"search:` + engine + `","blocks":[{"kind":"link","text":"1. ` + engine + `\nhttps://a.b/"}]}`), nil
		}
		want := "marginalia"
		if bingWorks {
			want = "bing"
		}
		hits, err := gorillaWebThen("", nil)(context.Background(), "vremea", 8)
		if err != nil || len(hits) != 1 || hits[0].Title != want {
			t.Errorf("bing works %v: %v %v", bingWorks, hits, err)
		}
	}
}

func TestGorillaWebIsARouteOnItsOwn(t *testing.T) {
	t.Setenv(searxngEnvVar, "")
	t.Setenv("PATH", "")
	withGorillaWeb(t, "", nil)
	if !webRouteAvailable() || !strings.Contains(strings.Join(WebSearchStatus(), "\n"), "Gorilla.Web at gorilla-web-stub") {
		t.Error("the program is there and the web is called unavailable")
	}
	if c := webSearchConsent("web", "q"); !strings.Contains(c, gorillaWebEngines) {
		t.Errorf("the question does not name who gets the words:\n%s", c)
	}
	t.Setenv(gorillaWebEnvVar, "off")
	if gorillaWebPath() != "" {
		t.Error("off does not switch it off")
	}
}
