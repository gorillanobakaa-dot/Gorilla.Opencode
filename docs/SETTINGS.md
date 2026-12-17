# Settings reference

Generated from `internal/config/settings.go` by `go run ./cmd/settings-doc`.
Do not edit by hand — a test compares this file against the registry.

Open the same list in the app with **`/settings`**, where every row shows its
current value, what it accepts, and its default.

## Conversation

### Auto-summarise long chats

What happens when a conversation grows too long to fit in the AI's memory.

- **ON:** the program automatically summarises the older part and carries on
- **OFF:** you get an error when the chat is full and must start a new one with /clear yourself
- **Setting:** `autoCompact`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `ON`

### Live token meter

A line at the very bottom that counts tokens (the small pieces of text the AI reads and writes) while it works: how fast it reads your prompt, how fast it writes, how much this turn and this chat used, and how long it took to say its first word.

- **ON:** the meter line is shown and keeps its last values until the next request
- **OFF:** no meter line; nothing else changes
- **Setting:** `tui.meter`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `ON`

### Token meter wording

How the live token meter is written. auto uses short labels (R, W, tok/s) on narrow windows and full words from 120 columns; compact always uses short labels; full always uses full words and drops the least useful figures when the window is narrow.

- **Setting:** `tui.meterStyle`
- **Type:** choice
- **Accepts:** auto / compact / full
- **Default:** `auto`

### Longest single AI reply

The most the AI may write in one reply. Higher lets it produce bigger files in one go, but each reply can cost more and take longer.

- **Setting:** `agents.coder.maxTokens`
- **Type:** number
- **Accepts:** 512-32768
- **Default:** `4096`
- **Unit:** tokens

### Summariser reply length

How much room the summariser gets when it compresses an old conversation.

- **Setting:** `agents.summarizer.maxTokens`
- **Type:** number
- **Accepts:** 512-32768
- **Default:** `4096`
- **Unit:** tokens

### Helper AI reply length

How much room a helper sub-agent gets for its answer.

- **Setting:** `agents.task.maxTokens`
- **Type:** number
- **Accepts:** 512-32768
- **Default:** `4096`
- **Unit:** tokens

### Session title length

How long a generated session name may be.

- **Setting:** `agents.title.maxTokens`
- **Type:** number
- **Accepts:** 80-80
- **Default:** `80`
- **Unit:** tokens
- **Read-only:** fixed at 80 — titles must be one short line, and the program overwrites this on every launch

### Thinking effort

How long the AI may think before answering. Only some models support this; on the rest it is ignored. Higher is slower but usually better on hard bugs.

- **Setting:** `agents.coder.reasoningEffort`
- **Type:** choice
- **Accepts:** low / medium / high
- **Default:** `medium`

### Permission mode

How much the AI may do before asking you. ask: every change asks. accept-edits: file edits in your project are approved, commands and the web still ask. plan: read-only, the AI describes instead of doing; it is never saved, the next start has the mode you had before it. auto: approved without asking, except an irreversible command, sudo or an install for the whole computer, or a path outside your workspace. Shift+Tab cycles through them; /mode sets one by name. Shown in the status bar whenever it is not "ask".

- **Setting:** `permissions.mode`
- **Type:** choice
- **Accepts:** ask / accept-edits / plan / auto
- **Default:** `ask`

### Web access without asking

allow (default): searching the web and reading a public web page never asks. ask: every search and every new site asks. Either way it still asks for a non-web address, a page on your own network or this computer, a very long query string, or anything that uploads. Plan mode always asks for web reads.

- **Setting:** `permissions.web`
- **Type:** choice
- **Accepts:** allow / ask
- **Default:** `allow`

## Show me the working

### Ask the model to think out loud

the model works through the problem step by step and you can read how it reached its answer.

- **ON:** you can read how the model reached its answer — but it writes a lot more than the answer alone, so this uses more of your allowance (or more CPU on a local model) and every reply takes longer
- **OFF:** you only get the answer, and nothing extra is generated or spent
- **Setting:** `extras-reasoning-generate`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`

### Show that thinking on screen

the reasoning appears in the conversation instead of only in an export.

- **ON:** the reasoning appears in the conversation, at no extra cost
- **OFF:** the reasoning stays out of the conversation and is only in an export — this saves you NOTHING, because the work has already been done and paid for
- **Setting:** `extras-reasoning-show`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `ON`

### Show tool calls and their results

you see each command or file operation the agent runs, and what came back.

- **ON:** each command and file operation is listed with its result, at no extra cost
- **OFF:** commands and their results are not listed — this saves you NOTHING, because the work has already been done and paid for
- **Setting:** `extras-toolcalls-show`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `ON`

### Show a time on every message

you can tell exactly when something happened and build a timeline.

- **ON:** every message carries the time it happened, at no extra cost
- **OFF:** messages carry no time — this saves you NOTHING, because the work has already been done and paid for
- **Setting:** `extras-timestamps-show`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `ON`

### Which interface to start

"full" draws panels and dialogs on screen. "plain" writes ordinary text instead, so you can select and copy the whole conversation with your terminal's own keys — which the full interface cannot do, because it draws on a screen buffer your terminal keeps no history of.

- **Setting:** `interface`
- **Type:** choice
- **Accepts:** full / plain
- **Default:** `full`
- **Takes effect:** next launch

### Draw on a separate screen

Whether the interface takes over the screen on a scratch buffer your terminal keeps no history of. Leaving this OFF is what lets you scroll back through the whole conversation with the wheel, select it with Ctrl+A and copy it with Ctrl+Shift+C — because the text is really in your terminal, not painted over it.

- **ON:** panels stay put and streaming never flickers, but the conversation cannot be scrolled back to, selected or copied — the terminal keeps no history of this buffer
- **OFF:** finished messages go into your terminal's own scrollback, so the wheel, Select-All and copy all work; only the prompt and status line are redrawn in place
- **Setting:** `alternateScreen`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`
- **Takes effect:** next launch

### Keep the old text when /clear is typed

Whether /clear leaves the old conversation in your terminal's scroll-back. Leave OFF for a clean screen with one prompt; the old conversation stays in /sessions either way.

- **ON:** /clear erases only the visible screen; scrolling up still shows the old text
- **OFF:** /clear erases the screen and the terminal's scroll-back, so no old text or old status bar is left
- **Setting:** `keepHistoryOnClear`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`

### Show full tool output and reasoning (verbose view)

Whether every finished tool call prints its full output and thinking streams in full, instead of one-line step summaries. Leave OFF for a clean readable transcript; /expand still prints any step in full.

- **ON:** every tool call prints its full output and thinking streams line by line, matching the older verbose layout
- **OFF:** finished tool calls and thinking appear as compact one-line summaries (failures and edit diffs still show details), and /expand prints any step in full
- **Setting:** `fullView`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`

### Small-model profile (6 core tools only)

Sends only 6 core tools (view, write, edit, files, find, bash) and drops patch, tool_search, and all deferred/MCP tools to save context for small local models.

- **ON:** only the 6 core tools are sent; patch, tool_search, web search, review, and MCP tools are unavailable
- **OFF:** the full default tool set and deferred tool_search catalogue are available
- **Setting:** `smallProfile`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`

### Mouse wheel scrolling

Only does anything when "Draw on a separate screen" is ON. With that off, your terminal already scrolls the conversation with the wheel, and asking for mouse events would take that away for nothing. When it does apply, the cost is easy to miss: the terminal hands the mouse to this program, so click-and-drag stops selecting text unless you hold Shift.

- **ON:** on a separate screen, the wheel scrolls but selecting text needs Shift held, and a long drag can briefly stutter the display; ignored otherwise
- **OFF:** your mouse selects text exactly as it does anywhere else; scroll with your terminal's own wheel, or with PageUp and PageDown if you are drawing on a separate screen
- **Setting:** `mouseWheel`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`
- **Takes effect:** next launch

## Network and pace

### Connection profile

How patient this program is with your internet, and how much data one message is allowed to spend. Pick the row that matches your connection. A slower profile waits longer before deciding something is broken and uploads less; a faster one gives up quickly, because on a good line a long silence means a real fault. This changes waiting and spending only - it never changes what the AI can do.

- **Setting:** `connection.profile`
- **Type:** choice
- **Accepts:** Austere environment / Constrained / Modest / Broadband / Unconstrained
- **Default:** `Modest`

### Requests per minute

How fast this program is allowed to talk to the AI provider. Free accounts cut you off if you go too fast. Lower is slower but avoids cut-offs. 0 means no limit at all.

- **Setting:** `ratelimit.rpm`
- **Type:** preset
- **Accepts:** 0=unlimited 40 35 30 25 20 15 12 10 8 6 5 4 3 2
- **Default:** `25`
- **Unit:** requests/min

### Helper AIs allowed

How many helper AIs the main AI may start. Each helper is a whole extra conversation you pay for. 0 switches helpers off completely; -1 means no limit.

- **Setting:** `subagents.max`
- **Type:** preset
- **Accepts:** -1=unlimited 100 50 25 12 6 3 1 0=off
- **Default:** `-1`

## Files and shell

### Shell used for commands

Which shell runs the commands the AI asks for. Change this only if your shell lives somewhere unusual — a wrong value breaks every command the AI tries to run.

- **Setting:** `shell.path`
- **Type:** text
- **Accepts:** text
- **Default:** `/bin/bash`

### Shell flags

Extra flags for that shell. -l makes it a login shell, so your PATH and aliases are loaded.

- **Setting:** `shell.args`
- **Type:** list
- **Accepts:** comma-separated list
- **Default:** `-l`

### Project instruction files

Filenames the program looks for in each of your folders and feeds to the AI as project instructions. Removing entries means less is sent every turn, but the AI then knows less about your conventions.

- **Setting:** `contextPaths`
- **Type:** list
- **Accepts:** comma-separated list
- **Default:** `AGENTS.md, .github/copilot-instructions.md, .cursorrules, .cursor/rules/, CLAUDE.md, CLAUDE.local.md, opencode.md, opencode.local.md, OpenCode.md, OpenCode.local.md, OPENCODE.md, OPENCODE.local.md`

### Ask which folder to work in at startup

Whether the program asks you to pick a working folder each time it starts.

- **ON:** you pick the folder on launch, so clicking the desktop icon does not scope the AI to your whole home folder
- **OFF:** it starts silently in the folder you last used, and you change it with /cd
- **Setting:** `askWorkspaceOnStartup`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `ON`

### Program data folder

Where this program keeps its database and logs. One folder for the whole machine, not one per project.

- **Setting:** `data.directory`
- **Type:** text
- **Accepts:** text
- **Default:** `~/.gorilla-opencode`
- **Takes effect:** next launch

## Appearance

### Text size

How big the letters are in the window. Set it once with the GORILLA_FONT_SIZE environment variable (10 to 48).

- **Setting:** `display.fontSize`
- **Type:** number
- **Accepts:** 10-48
- **Default:** `22`
- **Unit:** points
- **Read-only:** set with GORILLA_FONT_SIZE before starting; in Windows Terminal it comes from the Gorilla OpenCode profile, which the program refreshes at each start


### Colour scheme

How the program looks. Cosmetic only — changes nothing about what the AI does or costs.

- **Setting:** `tui.theme`
- **Type:** choice
- **Accepts:** (no options registered)
- **Default:** `opencode`

## Diagnostics

### Debug logging

Extra logging to help diagnose problems with this program itself.

- **ON:** writes a detailed log; it can get large
- **OFF:** normal logging only
- **Setting:** `debug`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`
- **Takes effect:** next launch

### Language-server logging

Whether the raw chatter from language servers is shown live in your terminal.

- **ON:** very noisy, and it will interleave with the interface — only for chasing a language-server bug
- **OFF:** that chatter goes to the log file instead of over the top of the interface
- **Setting:** `debugLSP`
- **Type:** on/off
- **Accepts:** on or off
- **Default:** `OFF`

## Owned by other commands

These are deliberately not in `/settings`, so there is one owner per setting:

- **AI model** — which model each agent uses. Use `/model`.
- **Provider keys and endpoints** — API keys, local endpoints, Google login. Use `/connect`.
- **Tools and prompt sections** — what rides every turn, with token costs. Use `/context`.
- **System prompt text** — edit or reset the prompts themselves. Use `/prompts`.
- **Workspace roots** — which directories are part of the workspace. Use `/add-dir`.

