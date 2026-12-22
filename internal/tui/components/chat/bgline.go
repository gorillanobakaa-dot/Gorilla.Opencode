package chat

// P148: the quiet terminal and background commands.
//
// A running background command shows ONE live status line ("running: go test
// ./... 2m14s"), replaced in place when it ends ("done: go test ./... exit 0,
// 3m02s"). Its output is never streamed into the chat: it stays in the log, in
// bash_output, in /expand and in the session export.

import (
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/llm/tools/bgjob"
	"github.com/opencode-ai/opencode/internal/tui/styles"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

// bgTickMsg redraws the live line once a second while a background command runs.
type bgTickMsg struct{}

func bgTick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return bgTickMsg{} })
}

// bgDoneShown is how long the "done:" line replaces the running line.
const bgDoneShown = 15 * time.Second

// bgStatusText is the one live line, "" when nothing runs and nothing just ended.
func bgStatusText(now time.Time) string {
	all := bgjob.List()
	var running []bgjob.Job
	var justEnded *bgjob.Job
	for i := range all {
		j := all[i]
		if j.Running {
			running = append(running, j)
		} else if !j.Ended.IsZero() && now.Sub(j.Ended) < bgDoneShown {
			justEnded = &all[i]
		}
	}
	switch {
	case len(running) == 1:
		return running[0].Short()
	case len(running) > 1:
		first := running[0].Short()
		return first + " (+" + strconv.Itoa(len(running)-1) + " more)"
	case justEnded != nil:
		return justEnded.Short()
	}
	return ""
}

// bgStatusLine is bgStatusText styled and cut to the width: one row.
func bgStatusLine(now time.Time, width int) string {
	text := bgStatusText(now)
	if text == "" {
		return ""
	}
	t := theme.CurrentTheme()
	if width > 2 {
		text = ansi.Truncate(text, width-2, "...")
	}
	return styles.BaseStyle().Foreground(t.Primary()).Bold(true).Render(stepMarker("run") + " " + text)
}

// backgroundNoticeLine is the one line a finished-job notice shows. The model
// got the whole message; the screen shows only its first line.
func backgroundNoticeLine(text string) (string, bool) {
	if !strings.HasPrefix(text, bgjob.NoticePrefix) {
		return "", false
	}
	// the rest of the notice is for the model; nothing to handle here
	first, _, _ := strings.Cut(strings.TrimPrefix(text, bgjob.NoticePrefix), "\n")
	return strings.TrimSpace(first), true
}

// renderNoticeLine draws a job's end as a step line: marker, short text. The
// marker is a shape, never colour alone.
func renderNoticeLine(line string, width int) string {
	kind := "ok"
	if strings.HasPrefix(line, "failed:") || strings.HasPrefix(line, "lost:") {
		kind = "fail"
	}
	if width > 2 {
		line = ansi.Truncate(line, width-2, "...")
	}
	t := theme.CurrentTheme()
	return styles.BaseStyle().Foreground(t.TextMuted()).Render(stepMarker(kind) + " " + line)
}

// Update draws the live line on a one-second beat while a background command
// runs; with none running it asks for no beat at all (an old laptop's fan).
func (m *messagesCmp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	model, cmd := m.update(msg)
	_, isTick := msg.(bgTickMsg)
	if isTick {
		m.bgTicking = false
	}
	if !m.bgTicking && (bgjob.Running() > 0 || (isTick && bgStatusText(time.Now()) != "")) {
		m.bgTicking = true
		return model, tea.Batch(cmd, bgTick())
	}
	return model, cmd
}
