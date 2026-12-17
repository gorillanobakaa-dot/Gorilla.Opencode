// Package agentscan records once which coding agents are on this computer
// (G14.68). The list of known agents is a data file (agents.yaml), so a new
// agent is one line, not code. Other tools read the profile instead of each
// probing the disk on its own.
package agentscan

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed agents.yaml
var agentsYAML []byte

// Agent is one known coding agent, from the data file.
type Agent struct {
	ID     string   `json:"id" yaml:"id"`
	Name   string   `json:"name" yaml:"name"`
	Exes   []string `json:"exes" yaml:"exes"`
	Dirs   []string `json:"dirs" yaml:"dirs"`
	Login  string   `json:"login" yaml:"login"`
	Logout string   `json:"logout" yaml:"logout"`
}

// Found is one agent seen on this computer.
type Found struct {
	Agent
	Path string `json:"path,omitempty"` // program found on PATH
	Dir  string `json:"dir,omitempty"`  // settings folder found
}

// Profile is what the scan saw, saved once.
type Profile struct {
	Scanned time.Time `json:"scanned"`
	Present []Found   `json:"present"`
}

// Known returns the agents listed in the data file.
func Known() ([]Agent, error) {
	var a []Agent
	err := yaml.Unmarshal(agentsYAML, &a)
	return a, err
}

// Probe is how the scan looks at the machine (replaceable in tests).
type Probe struct {
	LookPath func(string) (string, error)
	Stat     func(string) (os.FileInfo, error)
	Home     string
}

// SystemProbe looks at the real machine.
func SystemProbe() Probe {
	h, _ := os.UserHomeDir()
	return Probe{LookPath: exec.LookPath, Stat: os.Stat, Home: h}
}

// Scan reports every known agent that has a program or a settings folder.
func Scan(p Probe, now time.Time) (Profile, error) {
	known, err := Known()
	if err != nil {
		return Profile{}, err
	}
	out := Profile{Scanned: now.UTC(), Present: []Found{}}
	for _, a := range known {
		f := Found{Agent: a}
		for _, e := range a.Exes {
			if path, err := p.LookPath(e); err == nil {
				f.Path = path
				break
			}
		}
		for _, d := range a.Dirs {
			d = strings.Replace(d, "~", p.Home, 1)
			if fi, err := p.Stat(filepath.FromSlash(d)); err == nil && fi.IsDir() {
				f.Dir = d
				break
			}
		}
		if f.Path != "" || f.Dir != "" {
			out.Present = append(out.Present, f)
		}
	}
	return out, nil
}

// Load reads a saved profile; when none exists it scans and saves one.
// refresh forces a new scan.
func Load(file string, refresh bool, p Probe, now time.Time) (Profile, error) {
	if !refresh {
		if b, err := os.ReadFile(file); err == nil {
			var pr Profile
			if json.Unmarshal(b, &pr) == nil {
				return pr, nil
			}
		}
	}
	pr, err := Scan(p, now)
	if err != nil {
		return pr, err
	}
	b, _ := json.MarshalIndent(pr, "", "  ")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return pr, err
	}
	return pr, os.WriteFile(file, b, 0o644)
}
