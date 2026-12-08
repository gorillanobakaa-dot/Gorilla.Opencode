// GORILLA OVERRIDE (2026-12-08, Stage B1.1 & B1.2):
// Single source of truth for the "Keys" and "Happens by itself" groups in /help.
//
// Held to the code by help_sections_test.go:
//   - Every real key.NewBinding in tui.go, page/chat.go, chat/editor.go and
//     chat/list.go must carry help text and appear in Keys().
//   - Every automatic behavior in AutomaticBehaviors() must name its real
//     setting or command in plain words.
package commands

// ExtraGroup names the non-command sections appended to /help.
const (
	GroupKeys Group = "Keys"
	GroupAuto Group = "Happens by itself"
)

// HelpItem is one entry in the "Keys" or "Happens by itself" /help groups.
type HelpItem struct {
	// Label is the key chord (e.g. "Ctrl+N") or behavior name.
	Label string
	// Setting names the config key or slash command that controls it, if any.
	Setting string
	// Summary is a single short line shown in the /help list.
	Summary string
	// Detail is the plain-language explanation shown underneath when selected.
	Detail string
	// BindingKeys lists the lowercase key.WithHelp first-arg strings matched by
	// help_sections_test.go against real key.NewBinding calls.
	BindingKeys []string
}

// Keys returns the keyboard shortcuts shown in the "Keys" group of /help.
var Keys = []HelpItem{
	{
		Label:       "Enter",
		Summary:     "Send your message",
		Detail:      "Submits the text in the input box to the model. Use Shift+Enter or Ctrl+J for a newline without sending.",
		BindingKeys: []string{"enter"},
	},
	{
		Label:       "Esc",
		Summary:     "Cancel the current run or close a dialog",
		Detail:      "Stops an in-flight reply or tool call, closes an open dialog, or cancels attachment delete mode.",
		BindingKeys: []string{"esc", "esc/q"},
	},
	{
		Label:       "Ctrl+N",
		Summary:     "Start a new session",
		Detail:      "Opens a fresh conversation in the current folder without closing the window.",
		BindingKeys: []string{"ctrl+n"},
	},
	{
		Label:       "Ctrl+S",
		Summary:     "Switch to another session",
		Detail:      "Opens the session picker so you can resume an earlier conversation.",
		BindingKeys: []string{"ctrl+s"},
	},
	{
		Label:       "Ctrl+O",
		Summary:     "Switch model",
		Detail:      "Opens the model picker (same as /model) so you can change provider or model mid-session.",
		BindingKeys: []string{"ctrl+o"},
	},
	{
		Label:       "Ctrl+K",
		Summary:     "Open the command palette",
		Detail:      "Lists available actions and custom commands you can run with Enter.",
		BindingKeys: []string{"ctrl+k"},
	},
	{
		Label:       "? / F1",
		Summary:     "Open or close /help",
		Detail:      "Press ? on an empty prompt or F1 anywhere to toggle this help reference.",
		BindingKeys: []string{"? / f1", "?"},
	},
	{
		Label:       "Shift+Tab",
		Summary:     "Cycle permission mode",
		Detail:      "Switches between ask, auto-edit, plan and yolo permission modes (same as /mode).",
		BindingKeys: []string{"shift+tab"},
	},
	{
		Label:       "Ctrl+A",
		Summary:     "Copy the whole conversation",
		Detail:      "Copies the entire transcript to your system clipboard.",
		BindingKeys: []string{"ctrl+a"},
	},
	{
		Label:       "Ctrl+F",
		Summary:     "Attach files to your message",
		Detail:      "Opens the file picker to attach images or files to the next prompt.",
		BindingKeys: []string{"ctrl+f"},
	},
	{
		Label:       "Ctrl+V",
		Summary:     "Attach a picture from the clipboard",
		Detail:      "Pastes an image from the system clipboard as an attachment (Windows, Linux Wayland/X11). Right-click never attaches a picture.",
		BindingKeys: []string{"ctrl+v"},
	},
	{
		Label:       "Ctrl+G",
		Summary:     "Open or close step details",
		Detail:      "Toggles a dedicated view showing full thoughts, commands, and errors for recent steps. Ctrl+O stays model choice; /expand stays available.",
		BindingKeys: []string{"ctrl+g"},
	},
	{
		Label:       "@",
		Summary:     "Complete a file path",
		Detail:      "Opens the file completion popup while typing a message.",
		BindingKeys: []string{"@"},
	},
	{
		Label:       "Ctrl+E",
		Summary:     "Compose in your external editor",
		Detail:      "Opens $EDITOR so you can write a long prompt and return it to the input box.",
		BindingKeys: []string{"ctrl+e"},
	},
	{
		Label:       "Ctrl+R",
		Summary:     "Delete an attachment (Ctrl+R+i or Ctrl+R+R)",
		Detail:      "Press Ctrl+R followed by an attachment number to remove one attachment, or Ctrl+R then R to remove all attachments.",
		BindingKeys: []string{"ctrl+r+{i}", "ctrl+r+r"},
	},
	{
		Label:       "Ctrl+L",
		Summary:     "View internal logs",
		Detail:      "Opens the log viewer to inspect recent errors, API calls and diagnostics.",
		BindingKeys: []string{"ctrl+l"},
	},
	{
		Label:       "Ctrl+T",
		Summary:     "Switch colour theme",
		Detail:      "Opens the colour theme picker so you can change the palette.",
		BindingKeys: []string{"ctrl+t"},
	},
	{
		Label:       "Ctrl+Y",
		Summary:     "Toggle text selection mode",
		Detail:      "Pauses mouse capture so you can select and copy text directly with the mouse.",
		BindingKeys: []string{"ctrl+y"},
	},
	{
		Label:       "PgUp / PgDn",
		Summary:     "Scroll conversation by page (or Ctrl+U / Ctrl+D for half page)",
		Detail:      "Scrolls the transcript up or down when viewing inside the alternate screen viewport.",
		BindingKeys: []string{"b/pgup", "f/pgdn", "ctrl+u", "ctrl+d"},
	},
	{
		Label:       "Ctrl+C",
		Summary:     "Quit Gorilla OpenCode",
		Detail:      "Opens the quit confirmation (or exits immediately on a second press).",
		BindingKeys: []string{"ctrl+c"},
	},
}

// AutomaticBehaviors returns the background/automatic behaviors shown in the
// "Happens by itself" group of /help. Every entry names its real setting.
var AutomaticBehaviors = []HelpItem{
	{
		Label:   "Automatic summary",
		Setting: "autoCompact, autoCompactMaxTokens (config.json) / /compact",
		Summary: "Summarizes a long conversation (including between tool steps) and keeps the same session",
		Detail:  "When the conversation reaches the lower of 85% of the usable window and autoCompactMaxTokens (default: 150,000), Gorilla OpenCode summarizes it between tool steps or after a reply, prints 'summarized from X to Y tokens, same session, work continues', and continues working in the same session. Controlled by autoCompact (default: on) and autoCompactMaxTokens in config.json; run /compact to trigger it early.",
	},
	{
		Label:   "Old tool output left out",
		Setting: "loadout / /context",
		Summary: "Trims stale tool results from older turns to save tokens",
		Detail:  "Large outputs from earlier tool calls are pruned from what is re-sent to the model while keeping your transcript intact on disk. Adjust context components and limits in /context.",
	},
	{
		Label:   "Compact two-column layout",
		Setting: "fullView (config.json) / /fullview",
		Summary: "Groups finished steps into single lines and hides succeeded tool bodies",
		Detail:  "Prints a clean two-column scrollback with prose capped around 100 columns. Use /expand [N] to inspect any hidden step output, or /fullview on (fullView in config.json) to restore the verbose view.",
	},
	{
		Label:   "Scrollback vs alternate screen",
		Setting: "alternateScreen (config.json) / /settings",
		Summary: "Writes finished turns into your terminal's real scrollback",
		Detail:  "By default alternateScreen is off so mouse wheel, Select-All and terminal search work natively. Turn alternateScreen on in /settings to use the full-screen viewport.",
	},
	{
		Label:   "Project instructions auto-load",
		Setting: "contextPaths (config.json)",
		Summary: "Reads project instruction files in your own repositories",
		Detail:  "Automatically loads trusted instruction files listed in contextPaths when working in a repository owned by you. Untrusted repositories are skipped for safety.",
	},
	{
		Label:   "Session cost warnings",
		Setting: "costWarnUSD (config.json)",
		Summary: "Warns in the status bar each time session spend crosses the threshold",
		Detail:  "Highlights the cost chip and warns once per multiple of costWarnUSD (default: $5; set costWarnUSD to 0 in config.json to disable).",
	},
	{
		Label:   "Show thinking & tool calls",
		Setting: "extras-reasoning-show, extras-toolcalls-show, extras-timestamps-show (/settings)",
		Summary: "Controls what is displayed in the transcript without extra API cost",
		Detail:  "Reasoning display, tool-call lines and per-message timestamps are on by default (cost: free). Asking the model to generate extra reasoning (extras-reasoning-generate) is off by default because it spends tokens.",
	},
	{
		Label:   "Local fallback models (headless)",
		Setting: "preferredLocalModels (config.json)",
		Summary: "Falls back to an available local model when a headless run's model is unreachable",
		Detail:  "In non-interactive (-p / ACP) runs, if the configured model cannot be reached, Gorilla OpenCode tries the local models listed in preferredLocalModels before failing.",
	},
}
