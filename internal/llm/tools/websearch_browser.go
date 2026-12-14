package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/osutil"
)

// GORILLA OVERRIDE (G14.2, owner idea I-02, approved 2026-12-14): the last
// route of a web search. When every route before it (lynx, the built-in
// reader, Gorilla.Web) fails or finds nothing, `fieldkit web search` is asked:
// it reads the engines through a headless browser with a throwaway profile
// (Gorilla Firefox, or Edge on Windows), which gets past engines that refuse a
// plain HTTP client, and it reaches more engines (Brave, Ecosia, Mojeek,
// Marginalia).
//
// Threat model: the subprocess gets the search words as one argv element after
// "--" and nothing else. The same switch as the page fallback turns it off
// (browserFallbackEnabled). It is never used behind a SearXNG the user set up:
// that route is chosen alone and never falls through to here.

const browserSearchTimeout = 40 // seconds, passed to fieldkit and enforced here

type browserSearchResult struct {
	OK      bool   `json:"ok"`
	Engine  string `json:"engine"`
	Via     string `json:"via"`
	Error   string `json:"error"`
	Results []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Snippet string `json:"snippet"`
	} `json:"results"`
	Tried []string `json:"tried"`
}

// runFieldkitSearch runs the fieldkit binary at path and returns stdout. A seam for tests.
var runFieldkitSearch = func(ctx context.Context, path, q string, n int) ([]byte, error) {
	cmd := osutil.HideWindow(exec.CommandContext(ctx, path, "web", "search", "--json",
		"--timeout", strconv.Itoa(browserSearchTimeout), "-n", strconv.Itoa(n), "--", q))
	var out bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &out, left: browserFallbackMaxOut}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return out.Bytes(), fmt.Errorf("exit code %d", ee.ExitCode())
		}
		return nil, err
	}
	return out.Bytes(), nil
}

// fieldkitFound reports whether the headless-browser search route can be used.
func fieldkitFound() bool {
	if !browserFallbackEnabled() {
		return false
	}
	_, err := fieldkitBinary()
	return err == nil
}

// searchBrowser asks fieldkit for the results of q. An error is one line saying why there are none.
func (t *webSearchTool) searchBrowser(ctx context.Context, q string, n int) ([]searchHit, error) {
	if !browserFallbackEnabled() {
		return nil, errors.New("switched off")
	}
	path, err := fieldkitBinary()
	if err != nil {
		return nil, errors.New("fieldkit is not installed")
	}
	if n <= 0 {
		n = 10
	}
	ctx, cancel := context.WithTimeout(ctx, browserSearchTimeout*time.Second+browserFallbackGrace)
	defer cancel()
	raw, runErr := runFieldkitSearch(ctx, path, q, n)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var res browserSearchResult
	if err := json.Unmarshal(raw, &res); err != nil {
		if runErr != nil {
			return nil, runErr
		}
		return nil, fmt.Errorf("unreadable output: %w", err)
	}
	var hits []searchHit
	for _, r := range res.Results {
		if !strings.HasPrefix(r.URL, "http://") && !strings.HasPrefix(r.URL, "https://") {
			continue
		}
		hits = append(hits, searchHit{Title: r.Title, URL: r.URL, Abstract: r.Snippet,
			Backend: "browser/" + res.Engine})
	}
	if len(hits) == 0 {
		why := strings.TrimSpace(res.Error + " " + strings.Join(res.Tried, "; "))
		if why == "" && runErr != nil {
			why = runErr.Error()
		}
		if why == "" {
			why = "no results"
		}
		return nil, errors.New(why)
	}
	return hits, nil
}

// browserSearchThen runs older, and the headless browser when older fails or is
// empty. older may be nil (a machine with no other route).
func (t *webSearchTool) browserSearchThen(olderName string, older webSearchFunc) webSearchFunc {
	return func(ctx context.Context, q string, n int) ([]searchHit, error) {
		var olderErr error
		if older != nil {
			hits, err := older(ctx, q, n)
			if err == nil && len(hits) > 0 {
				return hits, nil
			}
			olderErr = err
			if err == nil {
				olderErr = errors.New("no results")
			}
		}
		hits, err := t.searchBrowser(ctx, q, n)
		if err == nil {
			if olderErr != nil {
				addSearchWarning(ctx, "%s gave nothing (%v); a headless browser answered", olderName, olderErr)
			}
			return hits, nil
		}
		if olderErr == nil {
			return nil, fmt.Errorf("headless browser: %v", err)
		}
		return nil, fmt.Errorf("%s: %v; headless browser: %v", olderName, olderErr, err)
	}
}
