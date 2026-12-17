package tools

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

func withFieldkitSearch(t *testing.T, found bool, run func(q string) ([]byte, error)) *int {
	t.Helper()
	calls := new(int)
	oldLook, oldRun := fieldkitLookPath, runFieldkitSearch
	fieldkitOnce = sync.Once{}
	fieldkitLookPath = func(string) (string, error) {
		if !found {
			return "", errors.New("not found")
		}
		return "fieldkit", nil
	}
	runFieldkitSearch = func(_ context.Context, _, q string, _ int) ([]byte, error) {
		*calls++
		return run(q)
	}
	t.Cleanup(func() { fieldkitLookPath, runFieldkitSearch = oldLook, oldRun; fieldkitOnce = sync.Once{} })
	return calls
}

const browserJSON = `{"ok":true,"engine":"brave","via":"browser","results":[
 {"title":"A page","url":"https://example.org/a","snippet":"about a"},
 {"title":"Bad","url":"javascript:alert(1)","snippet":"x"}],"tried":[]}`

func TestBrowserSearchRunsWhenTheOlderRouteIsEmpty(t *testing.T) {
	calls := withFieldkitSearch(t, true, func(string) ([]byte, error) { return []byte(browserJSON), nil })
	older := func(context.Context, string, int) ([]searchHit, error) { return nil, nil }
	ctx, warns := withSearchWarnings(context.Background())
	hits, err := (&webSearchTool{}).browserSearchThen("lynx", older)(ctx, "q", 5)
	if err != nil || len(hits) != 1 || hits[0].URL != "https://example.org/a" || *calls != 1 {
		t.Fatalf("hits=%v err=%v calls=%d", hits, err, *calls)
	}
	if len(*warns) == 0 {
		t.Error("the fallback must be said in a warning")
	}
}

func TestBrowserSearchIsNotAskedWhenTheOlderRouteAnswered(t *testing.T) {
	calls := withFieldkitSearch(t, true, func(string) ([]byte, error) { return []byte(browserJSON), nil })
	older := func(context.Context, string, int) ([]searchHit, error) {
		return []searchHit{{URL: "https://x.org"}}, nil
	}
	hits, err := (&webSearchTool{}).browserSearchThen("lynx", older)(context.Background(), "q", 5)
	if err != nil || len(hits) != 1 || *calls != 0 {
		t.Fatalf("hits=%v err=%v calls=%d", hits, err, *calls)
	}
}

func TestBrowserSearchFailureNamesBothRoutes(t *testing.T) {
	withFieldkitSearch(t, true, func(string) ([]byte, error) {
		return []byte(`{"ok":true,"results":[],"tried":["brave/http: blocked"]}`), errors.New("exit code 3")
	})
	older := func(context.Context, string, int) ([]searchHit, error) { return nil, errors.New("captcha") }
	_, err := (&webSearchTool{}).browserSearchThen("lynx", older)(context.Background(), "q", 5)
	if err == nil || !strings.Contains(err.Error(), "captcha") || !strings.Contains(err.Error(), "brave/http: blocked") {
		t.Fatalf("both failures must be named: %v", err)
	}
}

func TestBrowserSearchNeedsFieldkit(t *testing.T) {
	calls := withFieldkitSearch(t, false, nil)
	if fieldkitFound() {
		t.Fatal("fieldkit is absent")
	}
	_, err := (&webSearchTool{}).browserSearchThen("", nil)(context.Background(), "q", 5)
	if err == nil || !strings.Contains(err.Error(), "not installed") || *calls != 0 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
}
