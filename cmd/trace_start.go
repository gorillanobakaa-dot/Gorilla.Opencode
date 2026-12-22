package cmd

import (
	"fmt"
	"runtime"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/trace"
	"github.com/opencode-ai/opencode/internal/version"
)

// noteStart writes the run's header for the session export (P146): the app
// version, the system, the folder, the model it started on and its thinking
// level. The shell and its version are found when an export is written.
func noteStart(cfg *config.Config) {
	if cfg == nil {
		return
	}
	h := trace.Header{
		Version: version.Version,
		OS:      fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
		WorkDir: config.WorkingDirectory(),
		Shell:   cfg.Shell.Path,
	}
	if a, ok := cfg.Agents[config.AgentCoder]; ok {
		h.StartModel = string(a.Model)
		if m, known := models.SupportedModels[a.Model]; known {
			h.StartModel = m.Name + " (" + string(a.Model) + ")"
		}
		h.Thinking = a.ReasoningEffort
	}
	trace.SetHeader(h)
	trace.App("", "start_model", h.StartModel+", thinking "+h.Thinking)
}
