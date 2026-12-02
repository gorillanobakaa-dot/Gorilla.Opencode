package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// GORILLA (2026-11-29): a prompt profile per model. A small local model reads
// the whole prompt before it answers, while a large hosted one does not mind.
// The profile is a FILTER applied when the prompt is assembled: it never writes
// to the loadout, so going back to full restores exactly the rows the owner had.
const (
	ProfileFull    = "full"
	ProfileCompact = "compact"
	ProfileMinimal = "minimal"
)

var promptProfiles = []string{ProfileMinimal, ProfileCompact, ProfileFull}

// profileDrops lists what each profile leaves out: prompt section slugs and the
// optional blocks "lsp" and "tooltable". Preamble, precedence, scope, tools,
// honesty and the working-directory block are always sent.
var profileDrops = map[string]map[string]bool{
	ProfileCompact: partSet("method", "build-discipline", "delegation", "memory", "change-reporting", "lsp"),
	ProfileMinimal: partSet("method", "build-discipline", "delegation", "memory", "change-reporting", "lsp",
		"verification", "output", "conduct", "tooltable"),
}

func partSet(keys ...string) map[string]bool {
	m := map[string]bool{}
	for _, k := range keys {
		m[k] = true
	}
	return m
}

var promptProfileMu sync.Mutex

func promptProfilePath() string { return filepath.Join(ConfigBase(), "prompt_profile.json") }

func savedProfiles() map[string]string {
	saved := map[string]string{}
	if data, err := os.ReadFile(promptProfilePath()); err == nil {
		if json.Unmarshal(data, &saved) != nil {
			return map[string]string{}
		}
	}
	return saved
}

// PromptProfile is the profile of one model; full unless the owner chose.
func PromptProfile(modelID string) string {
	promptProfileMu.Lock()
	defer promptProfileMu.Unlock()
	if p := savedProfiles()[modelID]; profileDrops[p] != nil {
		return p
	}
	return ProfileFull
}

// ProfileKeeps reports whether a model's profile sends this section or block.
func ProfileKeeps(modelID, part string) bool {
	return !profileDrops[PromptProfile(modelID)][part]
}

// StepPromptProfile moves a model one step smaller (dir<0) or larger (dir>0),
// stops at the ends, saves, and returns the profile now in force.
func StepPromptProfile(modelID string, dir int) (string, error) {
	current := PromptProfile(modelID)
	i := 0
	for j, p := range promptProfiles {
		if p == current {
			i = j
		}
	}
	i = min(max(i+dir, 0), len(promptProfiles)-1)
	promptProfileMu.Lock()
	defer promptProfileMu.Unlock()
	saved := savedProfiles()
	if promptProfiles[i] == ProfileFull {
		delete(saved, modelID)
	} else {
		saved[modelID] = promptProfiles[i]
	}
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return current, err
	}
	if err := os.MkdirAll(ConfigBase(), 0o700); err != nil {
		return current, err
	}
	if err := os.WriteFile(promptProfilePath(), data, 0o600); err != nil {
		return current, err
	}
	return promptProfiles[i], nil
}

// CoderModelID is the configured coder model, "" before configuration.
func CoderModelID() string {
	if cfg := Get(); cfg != nil {
		return string(cfg.Agents[AgentCoder].Model)
	}
	return ""
}
