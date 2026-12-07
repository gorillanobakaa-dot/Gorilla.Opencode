package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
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
