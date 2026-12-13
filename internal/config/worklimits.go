package config

// GORILLA OVERRIDE (2026-12-13, plan G2.4): /work economy only limits helper
// agents. These are the levers that do limit what is spent: a token ceiling per
// turn, a spending stop per session, and a cheaper model for read-only helpers.
// All are off until the user sets them, so a long unattended run is never
// stopped by a figure nobody chose.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/opencode-ai/opencode/internal/llm/models"
)

// WorkLimits are the opt-in spending limits. Zero and false mean off.
type WorkLimits struct {
	TurnTokens   int64   `json:"turn_tokens,omitempty"`
	SessionUSD   float64 `json:"session_usd,omitempty"`
	CheapReaders bool    `json:"cheap_readers,omitempty"`
}

var workLimitsMu sync.Mutex

func workLimitsPath() string { return filepath.Join(ConfigBase(), "work_limits.json") }

// CurrentWorkLimits reads the limits; an absent or unreadable file is all off.
func CurrentWorkLimits() WorkLimits {
	workLimitsMu.Lock()
	defer workLimitsMu.Unlock()
	var l WorkLimits
	if data, err := os.ReadFile(workLimitsPath()); err == nil {
		if json.Unmarshal(data, &l) != nil {
			return WorkLimits{}
		}
	}
	return l
}

// SetWorkLimits saves the limits.
func SetWorkLimits(l WorkLimits) error {
	workLimitsMu.Lock()
	defer workLimitsMu.Unlock()
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(ConfigBase(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(workLimitsPath(), data, 0o600)
}

// CheapestReader is the lowest-priced model of the coder's provider that costs
// less than the coder's model, or "" when there is none or no price is known.
func CheapestReader() models.ModelID {
	if cfg == nil {
		return ""
	}
	coder, ok := models.SupportedModels[cfg.Agents[AgentCoder].Model]
	if !ok || coder.CostPer1MIn <= 0 {
		return ""
	}
	var best models.ModelID
	cost := coder.CostPer1MIn
	for id, m := range models.SupportedModels {
		if m.Provider != coder.Provider || m.CostPer1MIn <= 0 || !remoteUsable(id) {
			continue
		}
		if m.CostPer1MIn < cost || (best != "" && m.CostPer1MIn == cost && id < best) {
			best, cost = id, m.CostPer1MIn
		}
	}
	return best
}

// HighEffort reports whether the coder's reasoning effort is one of the
// expensive ones, and which.
func HighEffort() (string, bool) {
	if cfg == nil {
		return "", false
	}
	e := strings.ToLower(cfg.Agents[AgentCoder].ReasoningEffort)
	return e, e == "high" || e == "xhigh" || e == "max"
}

// WorkLimitsLine is what /work shows about the levers beside the helper limit.
func WorkLimitsLine() string {
	l := CurrentWorkLimits()
	tokens, budget, reader := "off", "off", "off"
	if l.TurnTokens > 0 {
		tokens = fmt.Sprintf("%d", l.TurnTokens)
	}
	if l.SessionUSD > 0 {
		budget = fmt.Sprintf("$%.2f", l.SessionUSD)
	}
	if l.CheapReaders {
		reader = "no cheaper priced model known"
		if id := CheapestReader(); id != "" {
			reader = string(id)
		}
	}
	line := fmt.Sprintf("Spending limits: tokens per turn %s (/work tokens N), session budget %s (/work budget $N), cheap read-only helper %s (/work reader cheap|off).", tokens, budget, reader)
	if e, high := HighEffort(); high {
		line += fmt.Sprintf(" Warning: reasoning effort is %s, which spends the most; lower it in /model.", e)
	}
	return line
}

// SetWorkLimitFromArgs handles "tokens N", "budget N" and "reader cheap|off".
// handled is false for any other argument.
func SetWorkLimitFromArgs(args string) (handled bool, reply string, err error) {
	f := strings.Fields(strings.ToLower(args))
	if len(f) != 2 {
		return false, "", nil
	}
	l := CurrentWorkLimits()
	switch f[0] {
	case "tokens":
		n, perr := strconv.ParseInt(f[1], 10, 64)
		if perr != nil || n < 0 {
			return true, "", fmt.Errorf("/work tokens needs a whole number, 0 to remove the ceiling")
		}
		l.TurnTokens = n
	case "budget":
		n, perr := strconv.ParseFloat(strings.TrimPrefix(f[1], "$"), 64)
		if perr != nil || n < 0 || math.IsNaN(n) {
			return true, "", fmt.Errorf("/work budget needs an amount in dollars, 0 to remove it")
		}
		l.SessionUSD = n
	case "reader":
		if f[1] != "cheap" && f[1] != "off" {
			return true, "", fmt.Errorf("/work reader takes cheap or off")
		}
		l.CheapReaders = f[1] == "cheap"
	default:
		return false, "", nil
	}
	if err := SetWorkLimits(l); err != nil {
		return true, "", err
	}
	return true, WorkLimitsLine(), nil
}
