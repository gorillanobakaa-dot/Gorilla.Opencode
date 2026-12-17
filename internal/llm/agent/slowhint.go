package agent

// GORILLA (2026-12-12): when a model on this machine is slow, say why once, in
// plain words. Seen: a 35-billion-parameter model on a laptop ran at 5 tokens a
// second with the first word after 5 minutes, and nothing said that the model
// was simply too big for the machine. Slow is not broken, and the program does
// not change anyone's model: it shows the facts and the choices.

import (
	"fmt"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/message"
)

const (
	slowLocalTokPerSec = 10.0
	slowLocalFirstMS   = 60_000
)

var slowHinted sync.Map // session ID → struct{}

var paramsRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*b(?:[^a-z]|$)`)

// paramsBillions reads "35b" or "9B" out of a model name, 0 when absent.
func paramsBillions(name string) float64 {
	m := paramsRe.FindStringSubmatch(name)
	if m == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(m[1], 64)
	return f
}

// isSlowLocal is true when a call to a model on this machine was slow.
func isSlowLocal(s message.Speed) bool {
	if r := s.TokensPerSecond(); r > 0 && r < slowLocalTokPerSec {
		return true
	}
	return s.FirstMS >= slowLocalFirstMS
}

// slowLocalText builds the one plain hint.
func slowLocalText(modelName string, s message.Speed, ramBytes uint64, cpus int, cuts string) string {
	var b strings.Builder
	b.WriteString("This model is slow on this machine")
	if r := s.TokensPerSecond(); r > 0 {
		fmt.Fprintf(&b, " (%.1f tokens a second)", r)
	}
	b.WriteString(". It is not stuck: it is a big model on a small computer.")
	if p := paramsBillions(modelName); p > 0 {
		// A 4-bit file needs about half a byte per parameter, plus working room.
		needGB := p*0.55 + 2
		if ramBytes > 0 {
			fmt.Fprintf(&b, " %s needs roughly %.0f GB of memory; this machine has %.0f GB and %d processor threads.",
				modelName, needGB, float64(ramBytes)/(1<<30), cpus)
		} else {
			fmt.Fprintf(&b, " %s needs roughly %.0f GB of memory; this machine has %d processor threads.", modelName, needGB, cpus)
		}
	} else if ramBytes > 0 {
		fmt.Fprintf(&b, " This machine has %.0f GB of memory and %d processor threads.", float64(ramBytes)/(1<<30), cpus)
	}
	b.WriteString(" A smaller model on disk (for example Gemma 4 or Qwen3 9B) answers much faster; pick one with /model.")
	if cuts != "" {
		b.WriteString(strings.TrimSpace(" " + cuts))
	}
	b.WriteString(" Nothing was changed.")
	return b.String()
}

// slowLocalNotice is the hint for a finished call, "" when the model is not on
// this machine, the call was not slow, or this session was already told.
func slowLocalNotice(sessionID string, id models.ModelID, s message.Speed) string {
	m, ok := models.SupportedModels[id]
	if !ok || m.Provider != models.ProviderLocal || !isSlowLocal(s) {
		return ""
	}
	if _, _, routed := models.LocalRouteFor(id); !routed {
		return ""
	}
	if _, told := slowHinted.LoadOrStore(sessionID, struct{}{}); told {
		return ""
	}
	name := m.Name
	if name == "" {
		name = string(id)
	}
	return slowLocalText(name, s, machineRAMBytes(), runtime.NumCPU(), cutsText())
}
