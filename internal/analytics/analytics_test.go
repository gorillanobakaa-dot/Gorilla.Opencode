package analytics

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestClassifyAndGroup(t *testing.T) {
	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if got := Classify(cfg.Rules, "golangci-lint failed"); got != "lint" {
		t.Fatalf("lint: %s", got)
	}
	if got := Classify(cfg.Rules, "nothing known"); got != "unknown" {
		t.Fatalf("unknown: %s", got)
	}
	cs := Group(cfg.Rules, []Failure{
		{Repo: "a/b", Workflow: "CI 1", Title: "lint x"},
		{Repo: "a/b", Workflow: "CI 2", Title: "lint y"},
	})
	if len(cs) != 1 || cs[0].Count != 2 {
		t.Fatalf("group: %+v", cs)
	}
}

func TestOnlyNewClusters(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.json")
	s := LoadState(p)
	cs := []Cluster{{Key: "k1"}, {Key: "k2"}}
	if n := s.NewClusters(cs); len(n) != 2 {
		t.Fatal("first run")
	}
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	s2 := LoadState(p)
	if n := s2.NewClusters(append(cs, Cluster{Key: "k3"})); len(n) != 1 || n[0].Key != "k3" {
		t.Fatalf("second run: %+v", n)
	}
}

func TestETag304UsesCache(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"e1"` {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("ETag", `"e1"`)
		w.Write([]byte(`{"workflow_runs":[{"name":"CI","display_title":"go test --- FAIL"}]}`))
	}))
	defer srv.Close()
	st := LoadState("")
	c := &Client{HTTP: srv.Client(), Base: srv.URL, Pace: time.Millisecond, State: &st}
	for i := 0; i < 2; i++ {
		fs, err := c.FailedRuns("a/b")
		if err != nil || len(fs) != 1 {
			t.Fatalf("round %d: %v %v", i, fs, err)
		}
	}
	if st.ETags[srv.URL+"/repos/a/b/actions/runs?status=failure&per_page=50"] != `"e1"` {
		t.Fatal("etag not stored")
	}
}
