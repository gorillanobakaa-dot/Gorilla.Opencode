package tui

import (
	"context"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/helppages"
	"github.com/opencode-ai/opencode/internal/llm/tools/shell"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/sitrep"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
	"github.com/opencode-ai/opencode/internal/tui/util"
)

// sitrepCommand opens /sitrep: a report read from the recorded tool calls of
// this conversation, built now. No model is asked.
func (a *appModel) sitrepCommand() tea.Cmd {
	if a.app == nil || a.app.Messages == nil || a.selectedSession.ID == "" {
		return util.ReportWarn("Nothing has happened in this conversation yet, so there is nothing to report.")
	}
	id := a.selectedSession.ID
	msgs, err := a.app.Messages.List(context.Background(), id)
	if err != nil {
		return util.ReportError(err)
	}
	env := sitrep.Env{
		OS:             runtime.GOOS,
		Shell:          shell.ShellPath(),
		Roots:          config.Roots(),
		Trusted:        permission.TrustedFolders(id),
		PermissionMode: config.PermissionMode(),
	}
	a.infoPage = dialog.NewInfoPageCmp(helppages.SitrepPage(sitrep.Build(env, msgs).Lines()))
	a.infoPage.SetSize(a.width, a.height)
	a.showInfoPage = true
	return nil
}
