package chat

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/tui/theme"
)

// TaskStepStatus is the live state of one step in the agent's task list.
type TaskStepStatus string

const (
	TaskStepPending    TaskStepStatus = "pending"
	TaskStepInProgress TaskStepStatus = "in_progress"
	TaskStepDone       TaskStepStatus = "done"
)

// TaskStep is one item in the live task checklist shown while the agent works.
type TaskStep struct {
	Title  string
	Status TaskStepStatus
}

// RenderTaskChecklist renders a compact live progress checklist:
//
//	1/6 steps
//	  ✓ Done step
//	  ● Current step
//	  ○ Later step
//
// Falls back to ASCII ([x], [*], [ ]) when color is disabled (--plain / Ascii).
func RenderTaskChecklist(steps []TaskStep, width int) string {
	if len(steps) == 0 || width <= 0 {
		return ""
	}
	done := 0
	for _, s := range steps {
		if s.Status == TaskStepDone {
			done++
		}
	}
	t := theme.CurrentTheme()
	muted := lipgloss.NewStyle().Foreground(t.TextMuted())
	green := lipgloss.NewStyle().Foreground(t.Success())
	yellow := lipgloss.NewStyle().Foreground(t.Warning()).Bold(true)
	text := lipgloss.NewStyle().Foreground(t.Text())
	ascii := lipgloss.ColorProfile() == termenv.Ascii

	lines := make([]string, 0, len(steps)+1)
	lines = append(lines, muted.Render(fmt.Sprintf("%d/%d steps", done, len(steps))))

	for _, s := range steps {
		var marker, label string
		switch s.Status {
		case TaskStepDone:
			if ascii {
				marker = "[x]"
			} else {
				marker = green.Render("√")
			}
			label = muted.Render(s.Title)
		case TaskStepInProgress:
			if ascii {
				marker = "[*]"
			} else {
				marker = yellow.Render("●")
			}
			label = yellow.Render(s.Title)
		default:
			if ascii {
				marker = "[ ]"
			} else {
				marker = muted.Render("○")
			}
			label = text.Render(s.Title)
		}
		line := "  " + marker + " " + label
		if lipgloss.Width(line) > width {
			line = ansi.Truncate(line, width, "...")
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// TaskStepsFromMessages derives the live step checklist for the active turn
// (all tool calls after the most recent user message). Completed tool calls
// with a matching ToolResult are TaskStepDone; tool calls still waiting for a
// result are TaskStepInProgress.
func TaskStepsFromMessages(msgs []message.Message) []TaskStep {
	if len(msgs) == 0 {
		return nil
	}
	start := 0
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == message.User {
			start = i + 1
			break
		}
	}
	var steps []TaskStep
	for i := start; i < len(msgs); i++ {
		if msgs[i].Role != message.Assistant {
			continue
		}
		for _, tc := range msgs[i].ToolCalls() {
			verb := liveToolVerb(tc.Name)
			det := toolStepDetail(tc)
			title := verb
			if det != "" {
				title = verb + ": " + det
			}
			if title == "" {
				title = tc.Name
			}
			status := TaskStepInProgress
			if findToolResponse(tc.ID, msgs) != nil {
				status = TaskStepDone
			}
			steps = append(steps, TaskStep{
				Title:  title,
				Status: status,
			})
		}
	}
	if len(steps) > 6 {
		steps = steps[len(steps)-6:]
	}
	return steps
}
