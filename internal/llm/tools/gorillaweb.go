package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/osutil"
	"github.com/opencode-ai/opencode/internal/toolbox"
)

// GORILLA (2026-12-07): Gorilla.Web, the owner's own small browser, is asked
// first for pages and for source: web. It is optional. When it is missing, fails
// or finds nothing, the routes that were here before it do the work.
//
// Threat model: the program gets the address or the search terms as arguments
// and nothing else from here. It connects directly, to the page's site or to the
// search engines. It keeps the pages it read in its own cache folder. It runs the
// scripts of a page that has little text without them, inside its own process:
// that is not a sandbox. browserFallbackEnabled turns the scripts off.

const (
	// gorillaWebEnvVar is a path to the program, or "off".
	gorillaWebEnvVar  = "GORILLA_OPENCODE_GORILLA_WEB"
	gorillaWebTimeout = 20 // seconds; the older route still has to fit after it
	gorillaWebMaxOut  = 8 << 20
	// The most the program accepts. web_fetch applies its own budget after it.
	gorillaWebMaxTokens = 100000
	// Who receives the words of a search, for the person asked to allow it.
	gorillaWebEngines = "DuckDuckGo, Brave, Bing, Seznam, Wikipedia, Marginalia; for weather Open-Meteo"
)

type gorillaWebAnswer struct {
	Status string   `json:"status"`
	Detail string   `json:"detail"`
	URL    string   `json:"url"`
	Title  string   `json:"title"`
	Notes  []string `json:"notes"`
	Blocks []struct {
		Kind string `json:"kind"`
		Text string `json:"text"`
		Lang string `json:"lang"`
	} `json:"blocks"`
	Next *string `json:"next"`
}

// runGorillaWeb runs the program and returns stdout. A seam for tests.
var runGorillaWeb = func(ctx context.Context, path string, args ...string) ([]byte, error) {
	cmd := osutil.HideWindow(exec.CommandContext(ctx, path, args...))
	cmd.WaitDelay = time.Second
	var out bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &out, left: gorillaWebMaxOut}
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return out.Bytes(), err
}

// gorillaWebPath is the program, or "" when it is not here or switched off.
func gorillaWebPath() string {
	switch v := strings.TrimSpace(os.Getenv(gorillaWebEnvVar)); strings.ToLower(v) {
	case "":
	case "0", "off", "false", "no":
		return ""
	default:
		return v
	}
	// The copy inside this program first: it is the one this code was tried with.
	if p, err := toolbox.Path("gorilla-web"); err == nil {
		return p
	}
	if p, err := exec.LookPath("gorilla-web"); err == nil {
		return p
	}
	if base := os.Getenv("LOCALAPPDATA"); runtime.GOOS == "windows" && base != "" {
		p := filepath.Join(base, "Programs", "Gorilla.Web", "gorilla-web.exe")
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p
		}
	}
	return ""
}

// askGorillaWeb runs one command. An error says in one line why there is no answer.
func askGorillaWeb(ctx context.Context, args ...string) (*gorillaWebAnswer, error) {
	path := gorillaWebPath()
	if path == "" {
		return nil, errors.New("not installed")
	}
	ctx, cancel := context.WithTimeout(ctx, (gorillaWebTimeout+5)*time.Second)
	defer cancel()
	raw, runErr := runGorillaWeb(ctx, path, append(args, "--json", "--timeout", strconv.Itoa(gorillaWebTimeout))...)
	var a gorillaWebAnswer
	// A refusal is JSON too, with a non-zero exit code.
	if err := json.Unmarshal(raw, &a); err != nil {
		if runErr != nil {
			return nil, runErr
		}
		return nil, fmt.Errorf("unreadable output: %w", err)
	}
	if a.Status != "OK" && a.Status != "PARTIAL" {
		return nil, errors.New(strings.TrimSpace(a.Status + " " + a.Detail))
	}
	if runErr != nil {
		return nil, runErr
	}
	return &a, nil
}

// gorillaWebFetch reads one page. rest is true when the page goes on after text.
func gorillaWebFetch(ctx context.Context, target string, links bool) (text string, notes []string, rest bool, err error) {
	args := []string{"fetch", target, "--max-tokens", strconv.Itoa(gorillaWebMaxTokens)}
	if links {
		args = append(args, "--links")
	}
	if !browserFallbackEnabled() {
		args = append(args, "--js", "off")
	}
	a, err := askGorillaWeb(ctx, args...)
	if err != nil {
		return "", nil, false, err
	}
	// It follows redirects without this program's address guard.
	if why := blockedFetchTarget(a.URL); why != "" {
		return "", nil, false, errors.New("it ended on a refused address: " + why)
	}
	var parts []string
	for _, b := range a.Blocks {
		if b.Kind == "code" {
			parts = append(parts, "```"+b.Lang+"\n"+b.Text+"\n```")
		} else {
			parts = append(parts, b.Text)
		}
	}
	text = strings.TrimSpace(strings.Join(parts, "\n\n"))
	if text == "" {
		return "", nil, false, errors.New("no readable text")
	}
	if a.Title != "" && !strings.HasPrefix(text, "# ") {
		text = "# " + a.Title + "\n\n" + text
	}
	notes = []string{"read by Gorilla.Web"}
	if a.URL != target {
		notes = append(notes, "final address "+a.URL)
	}
	return text, append(notes, a.Notes...), a.Next != nil, nil
}

// searchGorillaWeb returns the results and the engine that gave them. provider is
// one of the program's own, or "auto" for each in turn.
func searchGorillaWeb(ctx context.Context, q string, n int, provider string) ([]searchHit, string, error) {
	// No leading dash, so that the words cannot be read as an option.
	q = strings.TrimLeft(strings.Join(strings.Fields(q), " "), "- ")
	a, err := askGorillaWeb(ctx, "search", q, "--limit", strconv.Itoa(min(n, 20)), "--provider", provider, "--max-tokens", "20000")
	if err != nil {
		return nil, "", err
	}
	engine := strings.TrimPrefix(a.URL, "search:")
	var hits []searchHit
	for _, b := range a.Blocks {
		// "1. Title [site]", the address, the snippet.
		lines := strings.SplitN(b.Text, "\n", 3)
		if b.Kind != "link" || len(lines) < 2 || !strings.HasPrefix(lines[1], "http") {
			continue
		}
		h := searchHit{Title: lines[0], URL: lines[1], Backend: "Gorilla.Web/" + engine}
		if num, title, ok := strings.Cut(lines[0], ". "); ok {
			if _, err := strconv.Atoi(num); err == nil {
				h.Title = title
			}
		}
		if len(lines) == 3 {
			h.Abstract = lines[2]
		}
		hits = append(hits, h)
	}
	if len(hits) == 0 {
		return nil, engine, errors.New("no results")
	}
	for _, note := range a.Notes {
		if strings.HasPrefix(note, "failed:") {
			addSearchWarning(ctx, "Gorilla.Web answered from %s; %s", engine, note)
		}
	}
	return hits, engine, nil
}

type webSearchFunc func(context.Context, string, int) ([]searchHit, error)

// gorillaWebThen asks Gorilla.Web, then the older route when that gave nothing
// usable. older is nil on a machine that has no other route.
//
// Marginalia answers any words, also with pages that have nothing to do with
// them: measured 2026-12-07, "vremea maine Cluj" gave a poet's biography. When it
// is the only engine that answered, the older route is asked, then Bing (which the
// program asks last), and Marginalia's results are kept only when both have none.
func gorillaWebThen(olderName string, older webSearchFunc) webSearchFunc {
	return func(ctx context.Context, q string, n int) ([]searchHit, error) {
		hits, engine, err := searchGorillaWeb(ctx, q, n, "auto")
		if err == nil && engine != "marginalia" {
			return hits, nil
		}
		if older == nil {
			older = func(context.Context, string, int) ([]searchHit, error) { return nil, errors.New("not installed") }
			olderName = "older route"
		}
		more, olderErr := older(ctx, q, n)
		switch {
		case olderErr == nil && len(more) > 0:
			if err != nil {
				addSearchWarning(ctx, "Gorilla.Web gave nothing (%v); %s answered", err, olderName)
			} else {
				addSearchWarning(ctx, "the results below are from %s", olderName)
			}
			return more, nil
		case err == nil:
			if bing, _, bingErr := searchGorillaWeb(ctx, q, n, "bing"); bingErr == nil {
				addSearchWarning(ctx, "the results below are from bing")
				return bing, nil
			}
			return hits, nil
		case olderErr == nil:
			olderErr = errors.New("no results")
		}
		return nil, fmt.Errorf("Gorilla.Web: %v; %s: %w", err, olderName, olderErr)
	}
}
