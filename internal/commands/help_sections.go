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
	GroupKeys  Group = "Keys"
	GroupAuto  Group = "Happens by itself"
	GroupTools Group = "Tools the AI can use"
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
		Label:   "Helper programs",
		Setting: "/arsenal, /settings",
		Summary: "Shows which helper programs are here and offers to install a missing one",
		Detail:  "/arsenal lists helper programs (OCR, video, images, search) and the command for each missing one. A missing one can be offered once as 'install now? y / n / never'; nothing is installed without your y. /settings changes how Gorilla behaves.",
	},
	{
		Label:   "Small question, small answer",
		Setting: "/find, /settings (always on; nothing to switch)",
		Summary: "A look, list or what-is question gets one quick look and an answer, never a heavy job",
		Detail:  "\"What's in this folder?\" is answered with the built-in ls or view in about a second. An audit, scan or build starts only when you name it or confirm it, and the Fieldkit suggestions shown beside your message leave out everything you did not ask for. Slash suggestions while you type list only commands that match the typed words.",
	},
	{
		Label:   "Live token meter",
		Setting: "tui.meter, tui.meterStyle (/settings)",
		Summary: "Counts tokens on a line of its own under the status bar while the AI works",
		Detail:  "Shows prompt tokens read so far and the reading speed, tokens written and the writing speed, tokens used this turn and this session, time to the first word and time elapsed, also while a tool runs. The words \"about\" mark an estimate. The last values stay until the next request. Narrow windows drop the last figures, never letters. Turn it off or choose compact or full in /settings.",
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

// AITools is the "Tools the AI can use" group of /help (Stage B1.3): every tool
// the model may call, in plain words. Setting says when it asks first.
// internal/featurecheck (rules.yaml, kind "tool") fails when a tool in
// internal/llm/tools or internal/llm/agent has no entry here.
var AITools = []HelpItem{
	{Label: "bash", Setting: "asks first (/mode)", Summary: "Runs a shell command on Linux and macOS",
		Detail: "Runs one command in your project folder and shows its output. Asks before running unless the mode allows it (/mode, Shift+Tab)."},
	{Label: "powershell", Setting: "asks first (/mode)", Summary: "Runs a PowerShell command on Windows",
		Detail: "The Windows form of bash: one command in your project folder, with its output. Asks before running unless the mode allows it."},
	{Label: "view", Setting: "read-only", Summary: "Reads a file with line numbers",
		Detail: "Reads a text file (or part of a long one) so the AI can quote and change exact lines. Never changes anything."},
	{Label: "find", Setting: "read-only", Summary: "Searches code and finds files",
		Detail: "One tool for searching text, finding files by name and listing folders; it replaces grep, glob and ls."},
	{Label: "edit", Setting: "asks first (/mode)", Summary: "Changes part of a file",
		Detail: "Replaces exact text in a file, creates a new file or removes content. You see the change before it is made unless the mode allows edits."},
	{Label: "write", Setting: "asks first (/mode)", Summary: "Writes a whole file",
		Detail: "Creates a file or replaces its whole content. You see it before it is written unless the mode allows edits."},
	{Label: "patch", Setting: "asks first (/mode)", Summary: "Changes several files at once",
		Detail: "Applies one coordinated change across several files, so related edits land together."},
	{Label: "files", Setting: "asks first for changes", Summary: "Copies, moves, renames, deletes and archives files",
		Detail: "File-manager work: copy, mirror, move, rename, delete, zip/7z/tar.xz archives, and details such as owner, permissions and hidden files."},
	{Label: "diagnostics", Setting: "read-only", Summary: "Shows errors and warnings in your code",
		Detail: "Asks the language servers for the errors and warnings in a file or the whole project."},
	{Label: "web_fetch", Setting: "asks first (/mode)", Summary: "Opens a web page or document from the internet",
		Detail: "Fetches one address you gave or the AI needs (documentation, a changelog, an API answer) and reads it as text."},
	{Label: "web_search", Setting: "asks first (/mode)", Summary: "Searches the web and scholarly sources",
		Detail: "Searches by keyword before guessing an address or a fact, and returns the results with their addresses."},
	{Label: "convert", Setting: "asks first only to save (out=)", Summary: "Turns a document into Markdown",
		Detail: "Reads a local PDF, Word, Excel, PowerPoint, EPUB, HTML, CSV or zip file as Markdown; out= saves it as a new .md file."},
	{Label: "repomap", Setting: "read-only", Summary: "Lists the code: files with their functions and types",
		Detail: "Gives the AI a short map of the source files (names only, cut to a size limit) so it finds where something lives without opening whole files."},
	{Label: "review", Setting: "asks first (/mode)", Summary: "Runs static analysis and security checks over a folder",
		Detail: "Runs the code-review and security scanners that are installed over a folder and reports what they find (same as /review)."},
	{Label: "binary_inspect", Setting: "read-only", Summary: "Looks inside a program without running it",
		Detail: "Reads an executable or library (ELF, PE, Mach-O): its sections, imports, strings and signatures, never running it."},
	{Label: "archive", Setting: "asks first to unpack", Summary: "Lists or unpacks what is inside an archive",
		Detail: "Lists the files inside a zip, tar or similar archive, or unpacks it inside the project after asking; nothing is overwritten."},
	{Label: "patch_port", Setting: "asks first (/mode)", Summary: "Moves patches between versions of a codebase",
		Detail: "Forward-ports or back-ports patches from one version of a git tree to another and reports what applied (same as /port)."},
	{Label: "sparse", Setting: "asks first (/mode)", Summary: "Checks Linux kernel C code with sparse",
		Detail: "Runs the kernel's semantic checker on one C file and reports what a compiler misses (user/kernel pointers, endianness)."},
	{Label: "bio_lookup", Setting: "does not ask (public records only)", Summary: "Looks up biology and chemistry records",
		Detail: "Reads structured records (genes, proteins, compounds) from public databases, not papers about them."},
	{Label: "windows", Setting: "read-only", Summary: "Reads Windows system facts",
		Detail: "Reads registry values, services, the event log, scheduled tasks and hardware facts on Windows. Read-only, so it does not ask."},
	{Label: "peers", Setting: "read-only", Summary: "Lists the other Gorilla OpenCode sessions on this computer",
		Detail: "Shows the other sessions running under your user on this computer (same as /peers)."},
	{Label: "send_message", Setting: "asks first", Summary: "Sends a short note to another session on this computer",
		Detail: "Sends a short text to another Gorilla OpenCode session named by peers (same as /message). You see it before it goes."},
	{Label: "usage", Setting: "read-only", Summary: "Says what this session has cost so far",
		Detail: "Reports the cost of this session and how much allowance or balance is left (same as /usage)."},
	{Label: "arsenal", Setting: "read-only", Summary: "Says which helper programs are installed and offers a missing one",
		Detail: "Lists the helper programs (for example for reading scans or video). When one is missing it can ask you whether to install it; nothing is installed without your yes."},
	{Label: "tool_search", Setting: "read-only", Summary: "Loads a tool the AI does not have yet",
		Detail: "Some tools are listed by name only to save tokens; this loads one when it is needed (see /context)."},
	{Label: "bash_output", Setting: "read-only", Summary: "Shows a long command running in the background",
		Detail: "Lists the commands the AI started with background, or shows one's output so far and its exit code. Loaded on demand."},
	{Label: "bash_stop", Setting: "only on request", Summary: "Ends a background command",
		Detail: "Stops a background command and what it started. The AI uses it only when you ask; a command is never stopped because it has run long."},
	{Label: "agent", Setting: "helpers (/helpers)", Summary: "Starts a helper AI in its own session",
		Detail: "Hands one part of the job to a helper with its own role and tools; its answer comes back to the main conversation (see /helpers)."},
	{Label: "research", Setting: "costs tokens; says so first", Summary: "Investigates a question with several helpers",
		Detail: "Sends several helpers at one question from fixed angles and merges what they find (same as /research)."},
}
