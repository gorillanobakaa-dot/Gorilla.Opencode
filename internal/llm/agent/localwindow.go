package agent

import (
	"fmt"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/logging"
)

// refreshLocalWindow asks a local runtime what it has loaded before a turn
// starts, and rebuilds the provider when the window changed, so the context
// preflight judges this turn against the real figure.
func (a *agent) refreshLocalWindow() {
	current := a.prov()
	if current == nil || current.Model().Provider != models.ProviderLocal {
		return
	}
	model, changed := models.RefreshLoadedWindow(current.Model().ID)
	// A change recorded by another agent or the picker counts too.
	if !changed && (model.ContextWindow <= 0 || model.ContextWindow == current.Model().ContextWindow) {
		return
	}
	rebuilt, err := createAgentProviderFor(a.agentName, current.Model().ID)
	if err != nil {
		logging.Debug("could not rebuild the provider for a new context window", "error", err)
		return
	}
	a.setProv(rebuilt)
	logging.WarnPersist(fmt.Sprintf("%s is now loaded with a %d token context window.", model.Name, model.ContextWindow))
}
