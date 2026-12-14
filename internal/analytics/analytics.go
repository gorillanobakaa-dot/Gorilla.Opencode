// Package analytics (G14.55): mines failed GitHub Actions runs of the owner's
// repos, sorts them into classes with plain rules from a data file, groups
// them into clusters, and reports only clusters not seen before. No model is
// involved; the API is paced and uses ETag so unchanged answers cost nothing.
package analytics

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed rules.json
var rulesJSON []byte

type Rule struct {
	Class string `json:"class"`
	Match string `json:"match"`
}

type Config struct {
	Repos []string `json:"repos"`
	Rules []Rule   `json:"rules"`
}

// LoadConfig reads the embedded rules, or the file at path when it exists.
func LoadConfig(path string) (Config, error) {
	data := rulesJSON
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			data = b
		}
	}
	var c Config
	err := json.Unmarshal(data, &c)
	return c, err
}

// Failure is one failed run, with the text used to classify it.
type Failure struct {
	Repo, Workflow, Title, Text string
}

type Cluster struct {
	Key, Class, Repo, Workflow string
	Count                      int
	Example                    string
}

var digits = regexp.MustCompile(`\d+`)

// Classify returns the first matching class, or "unknown".
func Classify(rules []Rule, text string) string {
	for _, r := range rules {
		if re, err := regexp.Compile(r.Match); err == nil && re.MatchString(text) {
			return r.Class
		}
	}
	return "unknown"
}

// Group classifies failures and groups them by repo, workflow and class.
func Group(rules []Rule, fs []Failure) []Cluster {
	m := map[string]*Cluster{}
	for _, f := range fs {
		cl := Classify(rules, f.Title+"\n"+f.Text)
		wf := strings.TrimSpace(digits.ReplaceAllString(f.Workflow, "#"))
		key := f.Repo + "|" + wf + "|" + cl
		c := m[key]
		if c == nil {
			c = &Cluster{Key: key, Class: cl, Repo: f.Repo, Workflow: wf, Example: f.Title}
			m[key] = c
		}
		c.Count++
	}
	out := make([]Cluster, 0, len(m))
	for _, c := range m {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// State remembers clusters already handed on and the ETag cache.
type State struct {
	Seen  map[string]bool   `json:"seen"`
	ETags map[string]string `json:"etags"`
	Cache map[string]string `json:"cache"`
}

func LoadState(path string) State {
	s := State{}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	if s.Seen == nil {
		s.Seen = map[string]bool{}
	}
	if s.ETags == nil {
		s.ETags = map[string]string{}
	}
	if s.Cache == nil {
		s.Cache = map[string]string{}
	}
	return s
}

func (s State) Save(path string) error {
	b, _ := json.MarshalIndent(s, "", " ")
	return os.WriteFile(path, b, 0o644)
}

// NewClusters returns clusters not seen before and marks them seen.
func (s *State) NewClusters(cs []Cluster) []Cluster {
	var out []Cluster
	for _, c := range cs {
		if !s.Seen[c.Key] {
			s.Seen[c.Key] = true
			out = append(out, c)
		}
	}
	return out
}

// Client talks to the GitHub API, paced, with an ETag cache.
type Client struct {
	HTTP  *http.Client
	Base  string
	Token string
	Pace  time.Duration
	State *State
	mu    sync.Mutex
	last  time.Time
}

// Get returns the body for url; a 304 answer returns the cached body.
func (c *Client) Get(url string) (string, error) {
	c.mu.Lock()
	if w := c.Pace - time.Since(c.last); w > 0 {
		time.Sleep(w)
	}
	c.last = time.Now()
	etag := c.State.ETags[url]
	c.mu.Unlock()
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case resp.StatusCode == http.StatusNotModified:
		return c.State.Cache[url], nil
	case resp.StatusCode == 200:
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		c.State.ETags[url] = resp.Header.Get("ETag")
		c.State.Cache[url] = string(b)
		return string(b), nil
	}
	return "", fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
}

// FailedRuns lists recent failed runs of one repo.
func (c *Client) FailedRuns(repo string) ([]Failure, error) {
	body, err := c.Get(c.Base + "/repos/" + repo + "/actions/runs?status=failure&per_page=50")
	if err != nil {
		return nil, err
	}
	var r struct {
		Runs []struct {
			Name         string `json:"name"`
			DisplayTitle string `json:"display_title"`
			HeadBranch   string `json:"head_branch"`
		} `json:"workflow_runs"`
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		return nil, err
	}
	var out []Failure
	for _, x := range r.Runs {
		out = append(out, Failure{Repo: repo, Workflow: x.Name, Title: x.DisplayTitle, Text: x.HeadBranch})
	}
	return out, nil
}
