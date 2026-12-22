# Every command, and what it does

Generated from `internal/commands/registry.go` by `go run ./cmd/commands-doc`.
Do not edit by hand — a test compares this file against the registry, so a
command cannot be added without appearing here.

You can read the same list inside the program with **`/help`**, where the
explanation for whichever command you have highlighted appears underneath it.
Type a command by starting a message with `/`.

**Nothing here costs money except where it says so.** Two commands spend real
tokens on your behalf — `/research` and `/osint` — and both say what they will
cost before they start. Everything else is local.

## At a glance

| Type this | What happens |
|---|---|
| `/rewind [step number]` · `/undo` | Put the files the AI changed back as they were. |
| `/clear` · `/new` | Start a fresh conversation. |
| `/plain` · `/copyable` | Switch to the interface you can select and copy. |
| `/expand [N]` · `/step` `/show-step` | Show the full output of a finished step. |
| `/fullview [on|off]` · `/verbose` | Switch between compact steps and full output. |
| `/resume` · `/continue` `/handoff` | Pick up work that stopped, or work another model started. |
| `/sessions` · `/history` | Every past conversation: search, reopen, save, erase. |
| `/copy` · `/clip` `/selectall` | Copy the whole conversation to the clipboard. |
| `/peers [name NEWNAME]` | See the other sessions on this computer; name this one. |
| `/message NAME text` | Send a short message to another session. |
| `/export` | Save this conversation to a file. |
| `/compact` · `/summarize` `/summarise` | Squeeze the conversation down so it keeps working. |
| `/plan` | Plan first. /plan off leaves it, /plan go runs it. |
| `/mode` · `/permissions` | How much the AI may do before asking. Shift+Tab cycles. |
| `/cd [folder]` | Switch to working in one folder. |
| `/add-dir` · `/adddir` `/dirs` `/roots` | Work in more than one folder at once. |
| `/init` | Write the project notes file the AI reads first. |
| `/model` · `/models` | Choose which AI answers you. |
| `/connect` · `/connections` | Add or manage your AI accounts and keys. |
| `/purge` · `/purgemodels` `/purge-models` | Empty the downloaded model lists and start clean. |
| `/update` · `/updatemodels` `/update-models` `/refresh` | Download fresh model lists from your providers. |
| `/connection` · `/conn` `/link` | Tell the app how fast your internet is. |
| `/providers` · `/provider` `/switch` | Switch to a different AI provider. |
| `/login` | Sign in (Google, or ChatGPT: /login chatgpt). |
| `/logout` | Sign out of your Google account. |
| `/usage` | Show your quota and balances — how many bananas are left. |
| `/find [what you want]` | Say what you want; see what this computer can do. |
| `/fieldkit [words | help NAME | run TOOL]` · `/fk` | Search Fieldkit's ready-made commands (short: /fk). |
| `/arsenal` · `/tools` | Built-in tools, what else you can add, and the cost. |
| `/context [usage|loadout]` · `/loadout` `/tokens` | Inspect context usage and turn features off to spend less. |
| `/tps` · `/speed` | Switch the speed line between short and detailed. |
| `/settings` · `/config` `/prefs` | Every option, what it accepts, and its default. |
| `/prompts` · `/prompt` | Read or change the AI's standing instructions. |
| `/reset` · `/defaults` | Put things back the way they shipped. |
| `/hooks` | Your own checks before and after the AI's actions. |
| `/research <question>` | Send helper agents to investigate, each on one angle. |
| `/osint <question>` · `/dossier` | The serious one. Professional dossier. Burns real money. |
| `/review [--quick|--security|--full] [--diff REF] [folder]` · `/audit` `/codereview` | Run real analysers over your code and report honestly. |
| `/port [operation] [--onto REF] [--series DIR] [--build CMD]` · `/patch` `/backport` `/forwardport` | Move patches to another version of the code. |
| `/work` | Pick Economy, Time-sensitive or Fast helper-agent limit. |
| `/yolo` · `/auto` `/autopilot` `/goal` | Approve everything for this conversation. No more prompts. |
| `/tasks` · `/task` `/agents` `/kill` | See and stop background helpers. |
| `/helpers` · `/roles` | The three kinds of helper and how to ask for each. |
| `/help` · `/commands` `/?` | This list. |
| `/editor` · `/acp` | Use this program inside Zed or a JetBrains editor. |
| `/sitrep` | A status report read from what was recorded. |

## Your conversation

### `/rewind [step number]`

*Also: `/undo`*

**Put the files the AI changed back as they were.**

*While the agent works:* queued; it runs when the turn ends.

Before the AI writes or edits a file, the program keeps the old content. /rewind alone lists the steps where files were changed. /rewind 4 puts every file touched from step 4 on back as it was before step 4, and says which files it changed; a file the AI created is removed. Only files changed through the AI's own write, edit and patch tools are kept (not what a shell command changed). The copies are size-capped; when the cap is reached the oldest are dropped first.

### `/clear`

*Also: `/new`*

**Start a fresh conversation.**

*While the agent works:* runs at once.

The AI forgets everything said so far. Use this when you move to a different task — a long conversation costs more on every message, because the whole history is sent each time.

It works while the agent is running: the running turn is stopped, anything you queued for it is dropped, and the screen is cleared. The old conversation stays in your history.

### `/plain`

*Also: `/copyable`*

**Switch to the interface you can select and copy.**

*While the agent works:* runs at once.

This interface draws on a screen your terminal keeps no history of, which is one reason the terminal's own Select-All cannot reach it. Plain mode writes ordinary text instead, so you can select, copy and search the whole conversation with your terminal's own keys. It has fewer commands. This takes effect next time you start the program — the current screen is already running. Switch back in /settings, or right-click the desktop icon for a one-off.

### `/expand [N]`

*Also: `/step`, `/show-step`*

**Show the full output of a finished step.**

*While the agent works:* runs at once.

In the default clean layout, finished tool calls and thinking are summarised on one line so the conversation stays easy to read. Nothing is thrown away: /expand prints the full output of the last step, or /expand 2 for the one before it. Enter on an empty prompt does the same for the newest step. A background command shows one live line while it runs and one line when it ends; its whole output stays in /expand and in bash_output.

### `/fullview [on|off]`

*Also: `/verbose`*

**Switch between compact steps and full output.**

*While the agent works:* runs at once.

Turns the fullView setting on or off and saves your choice. When on, every tool call prints its full output and thinking streams in full, just like the older layout. When off (default), steps are compact one-line summaries and /expand shows any step in full.

### `/resume`

*Also: `/continue`, `/handoff`*

**Pick up work that stopped, or work another model started.**

*While the agent works:* queued; it runs when the turn ends.

For when the job is not finished: the power went, the connection dropped, the model ran out of room, or you want a different model to take over. It opens the same list as /sessions — press Ctrl+R on the one you want.

This is NOT the same as reopening the conversation. Reopening loads every message back in, which is right for a short chat and wrong for a long job — and a long job is exactly what gets interrupted. Putting a thousand messages back into a small model is what stopped the work in the first place.

Instead it writes a short brief and starts a FRESH conversation with just that: everything you asked for, word for word, in order; which files were changed and which commands were run; what went wrong; and where it stopped. The brief is built by the program itself, so it costs nothing and cannot fail the way the original did.

It also says plainly what it does NOT know — whether any of the work was correct, and whether it was finished. That matters most when you hand it to a different model, which has no way to tell a finished job from an abandoned one and would otherwise assume the best.

### `/sessions`

*Also: `/history`*

**Every past conversation: search, reopen, save, erase.**

*While the agent works:* runs at once.

The one to reach for when a session ended without you — the power went, the connection dropped, the machine was closed. It lists every conversation you have ever had, newest first, with the date, how many messages, and how much space it is taking up.

Type to search. It looks inside the messages as well as the titles, because titles are generated and are often useless weeks later — you remember the error you were chasing, not what the summary called that day.

Enter reopens a conversation exactly where it stopped. Ctrl+E saves it to a file — the whole thing: every message with its time, the model's reasoning, and every tool it ran with the result that came back, including the failures. That is what lets you work out afterwards how something ended up published, or deleted.

Ctrl+D erases one for good, along with the helper sessions it spawned, and returns the space to your disk — really returns it, and tells you how much came back. Deleting alone frees nothing on this kind of database; the file only shrinks when it is rebuilt, which is why this reports the actual before-and-after. Ctrl+S sorts by size, so the conversations worth deleting are the ones at the top.

### `/copy`

*Also: `/clip`, `/selectall`*

**Copy the whole conversation to the clipboard.**

*While the agent works:* runs at once.

Puts the entire session on your clipboard, ready to paste: every message with its date and time, which model answered, the model's reasoning, and every tool it ran with the result. Ctrl+A does the same thing.

This exists because Select-All is not something this program can leave to the terminal on Windows. On Linux your terminal window is a separate program and answers Ctrl+Shift+A itself, before this one sees the key. On Windows the keystroke is handed straight to this program, so the terminal cannot answer it and nothing happens. Copying from here works the same way on both.

It also copies MORE than selecting would: the stored conversation, not the glyphs on screen, so anything already scrolled out of the terminal is still included.

To copy only PART of it, drag over that part with the mouse and press Enter.

Use /export to write the same text to a file instead. On Linux the clipboard needs xclip or xsel installed; if it is missing, /export still works.

### `/peers [name NEWNAME]`

**See the other sessions on this computer; name this one.**

*While the agent works:* runs at once.

When Gorilla OpenCode runs in more than one window, each window is a session. This page lists the other sessions you started on this computer, with their folder and whether their AI is busy, and shows this session's own name. /peers name NEWNAME renames this one. A session is named after its folder until you rename it.

Nothing goes over the internet: only your own account on this computer can reach a session. Other sessions learn this one's name, folder, busy or idle, and version, never the conversation. Switch it off in /context (the Session messaging row); from the next start this session is then listed nowhere and cannot be reached.

### `/message NAME text`

**Send a short message to another session.**

*While the agent works:* runs at once.

Sends your text to the session called NAME (see /peers for the names) and says whether it arrived. It appears in that window at once, and its AI reads it at the start of its next answer, marked as text from another program rather than its own person's instruction.

A message cannot answer a permission question, switch on /yolo, change a setting or make the other AI start working; only the person at that window can. At most 16 KB, and at most 20 a minute from one session. The AI can send messages too, with your permission.

### `/export`

**Save this conversation to a file.**

*While the agent works:* runs at once.

Asks you which folder and what to call it, then writes the whole session out as text: every message with its date and time, how far into the session it happened, which model answered, the model's reasoning, and every tool it ran with the result that came back — including the ones that failed. Use it when you need to know exactly what happened and when.

This one saves the conversation you are in, and lets you name the file. To save a conversation you have LEFT — after a power cut, or from last week — use /sessions instead, which can also reach the helper sessions a research run spawned.

### `/compact`

*Also: `/summarize`, `/summarise`*

**Squeeze the conversation down so it keeps working.**

*While the agent works:* runs at once.

Every message you send carries the whole conversation with it, and each model has a limit on how much it can hold. Approach that limit and answers get worse, then stop. This writes a summary of everything so far and continues from that instead, so the thread survives while the bulk goes.

Works mid-session: if the agent is mid-turn, /compact queues itself and runs as soon as the turn finishes. If the dedicated summarizer fails or is unset, it falls back to your active model automatically. Models with small windows need this often — the status bar shows how full you are. It also runs by itself at 85% of the usable window if you leave that setting on in /settings.

### `/plan`

**Plan first. /plan off leaves it, /plan go runs it.**

*While the agent works:* /plan and /plan off / stop / exit / cancel run at once; the other forms run when the turn ends.

Switches to plan mode: the AI may read and inspect everything (files, screenshots and OCR, searches; shell commands ask first) and may write the plan file, but changes nothing else until you approve. Plan mode is never remembered: the next start has the mode you had before it. It tells the AI to inspect the codebase and output a concrete, numbered execution plan (goal, files, steps, verification, risks) before changing anything.

/plan          turn plan mode on (works mid-turn too)
  /plan <task>   turn plan mode on and generate a plan for <task>
  /plan go       approve the plan, restore your previous mode, and execute strictly
  /plan off      EXIT plan mode and restore your previous permission mode (also /mode ask, or Shift+Tab)

### `/mode`

*Also: `/permissions`*

**How much the AI may do before asking. Shift+Tab cycles.**

*While the agent works:* runs at once.

Four modes, saved so every conversation starts in the one you chose:

ask — every change asks once; "allow for session" and "allow family" stop the repeats.
accept-edits — file edits inside your project are approved; shell commands, the web and MCP servers still ask.
plan — read-only: nothing is changed or run, the AI describes what it would do and you decide.
auto — approved without asking, for every conversation, except an irreversible command, a request that leaves the machine after untrusted content was read, or a path outside your workspace. Those three still ask, in every mode, because they are the difference between an agent a web page can steer and one it cannot.

/mode shows the current one; /mode <name> sets it; Shift+Tab cycles. The status bar shows the mode whenever it is not "ask".

## Which files the AI can see

### `/cd [folder]`

**Switch to working in one folder.**

*While the agent works:* queued; it runs when the turn ends.

This is the important one. The AI searches and reads inside your working folder, so pointing it at one project instead of your whole home folder is the difference between a handful of files and a million. Fewer files means faster answers and far less of your quota spent. Typing it with no folder opens a chooser.

### `/add-dir`

*Also: `/adddir`, `/dirs`, `/roots`*

**Work in more than one folder at once.**

*While the agent works:* runs at once.

Adds a second (or third) folder alongside your main one — useful when a change spans two projects. Each folder you add is more for the AI to search, so add only what you need. To move to a single folder instead of adding one, use /cd.

Type /add-dir followed by a path to add it at once. It works while the AI is busy: the folder is usable from its next tool call and the AI is told about it; the turn is not stopped or queued.

### `/init`

**Write the project notes file the AI reads first.**

*While the agent works:* queued; it runs when the turn ends.

Looks through the project and writes a short file describing how to build, test and work in it, in the house style of this codebase. Every future conversation in this folder reads that file before anything else, so the AI starts knowing your conventions instead of guessing at them. Run it once per project, and again after big changes.

## Models and accounts

### `/model`

*Also: `/models`*

**Choose which AI answers you.**

*While the agent works:* queued; it runs when the turn ends.

Use Up and Down to browse models and Left and Right to choose their reasoning effort when available. Press Enter to apply or Esc to close. Use / to search enabled providers, Ctrl+Left or Ctrl+Right to change provider, and Tab for model and connection details.

### `/connect`

*Also: `/connections`*

**Add or manage your AI accounts and keys.**

*While the agent works:* queued; it runs when the turn ends.

Where you paste an API key, add a local server such as Ollama or NVIDIA, or turn a connection off without deleting it. Adding a connection makes its models appear in /model. The list shows the servers you have added as well as the ones on offer; press d to remove one of yours for good, or space to just switch it off.

### `/purge`

*Also: `/purgemodels`, `/purge-models`*

**Empty the downloaded model lists and start clean.**

*While the agent works:* queued; it runs when the turn ends.

Providers like OpenRouter offer hundreds of models, and the list gets long enough to be useless. This clears the downloaded lists so the picker only shows the models that come with the app. Your own bookmarked list is NOT touched, and neither is anything you hid. Run /update afterwards to fetch the lists again.

### `/update`

*Also: `/updatemodels`, `/update-models`, `/refresh`*

**Download fresh model lists from your providers.**

*While the agent works:* queued; it runs when the turn ends.

Asks each provider what it serves today and rebuilds the list, so retired models stop appearing and new ones show up. Models you hid stay hidden - refreshing does not undo that. Pair it with /purge for a clean slate: purge, then update.

### `/connection`

*Also: `/conn`, `/link`*

**Tell the app how fast your internet is.**

*While the agent works:* queued; it runs when the turn ends.

Picks how patient the app is with your connection and how much data one message may spend. Shows a speed measured from traffic it already sent - it never downloads anything just to test your line. Pick the row that matches your connection; a slower one waits longer and uploads less. It changes waiting and data only, never what the AI can do.

### `/providers`

*Also: `/provider`, `/switch`*

**Switch to a different AI provider.**

*While the agent works:* queued; it runs when the turn ends.

Reopens the same picker you saw when the app started, with the free options marked. Use it when the provider you chose does not work — a key refused, a model not included in your plan — instead of quitting and starting again. Esc leaves everything as it is.

### `/login`

**Sign in (Google, or ChatGPT: /login chatgpt).**

*While the agent works:* queued; it runs when the turn ends.

Opens your browser. Lets you use Google's or ChatGPT's models through your account instead of pasting an API key. With no word it signs in to the provider in use; /login chatgpt or /login gemini chooses. The browser asks which account every time.

### `/logout`

**Sign out of your Google account.**

*While the agent works:* queued; it runs when the turn ends.

Removes the stored sign-in. Any API keys you typed are untouched.

### `/usage`

**Show your quota and balances — how many bananas are left.**

*While the agent works:* runs at once.

Shows the current provider's quota and this conversation's cost. ChatGPT sign-in reads the current account's limits and credits on demand, including the 5-hour and weekly windows when supplied. Antigravity names the model families sharing each reported meter and lists routes whose group is unavailable. Configured DeepSeek and OpenRouter keys can also show balances. The session ledger shows cost and how much of your conversation was sent again.

## Cost, speed and behaviour

### `/find [what you want]`

**Say what you want; see what this computer can do.**

*While the agent works:* runs at once.

Opens Fieldkit's search in this terminal. Write what you want in everyday words, for example /find my computer is slow, or only /find to choose from a list. It uses no model and sends nothing anywhere. Nothing that changes your computer runs without asking you first. It needs Fieldkit on this computer.

### `/fieldkit [words | help NAME | run TOOL]`

*Also: `/fk`*

**Search Fieldkit's ready-made commands (short: /fk).**

*While the agent works:* runs at once.

/fieldkit alone says what Fieldkit is, whether it is installed and what areas it covers. /fieldkit WORDS shows matching cards, /fieldkit help NAME its manual, /fieldkit run TOOL runs a tool that changes nothing. No model is used.

### `/arsenal`

*Also: `/tools`*

**Built-in tools, what else you can add, and the cost.**

*While the agent works:* runs at once.

Opens on what is BUILT IN and ready now (file tools, search, archives, video and picture converters), each with its version and what it is for, then the tools you can add, with the exact command for your system.

A map of capabilities, not a chat answer. It checks THIS machine for the tools behind each one — reading PDFs and scanned pages, taking audio and video apart, opening firmware and disk images, inspecting Android apps, looking up who owns a domain — and shows what is already here, what is not, and the exact command to get the rest. The screen counts them itself. Tools that cannot exist on your operating system are left off the list rather than shown as missing.

It exists because a capability was found sitting unused: a model reported that it could not read a screenshot while the tool that reads screenshots was already installed on the same machine. Nobody stumbles onto binwalk or sleuthkit or ssdeep unaided, and you cannot ask for a thing you do not know exists. The barrier was never bandwidth — it was the map.

Slackware style: take a whole group, walk it item by item, or pick single tools. Every entry says in plain words what it is FOR, what the agent gains, and — the part most documentation leaves out — what will disappoint you about it. On Linux (apt or pacman) the cost is measured against your own machine by your own package manager, allowing for everything already installed, and is shown in minutes as well as megabytes. On Windows (Scoop) the size cannot be known before installing, and the screen says so instead of showing a figure.

It never installs anything and never asks for your password. It shows the exact command on its own install plan and you decide whether to run it. Nothing is sent to the model unless you press ? there, which hands your selection to the model to talk over, costs one model turn, and tells it not to run anything. Everything listed is free and needs no account.

### `/context [usage|loadout]`

*Also: `/loadout`, `/tokens`*

**Inspect context usage and turn features off to spend less.**

*While the agent works:* runs at once.

Everything the AI can do is described to it on every single message, and you pay for that description each time. Switching off what you are not using makes every message cheaper. This is also where you turn language servers off — press L for all of them at once, or pick them one by one. By default only a one-line pointer for most tools (MCP server tools included) is sent; the AI loads a tool's full description with tool_search only when it needs it. New sessions start at low reasoning effort, and helpers run on the cheapest model of the provider.

### `/tps`

*Also: `/speed`*

**Switch the speed line between short and detailed.**

*While the agent works:* runs at once.

The line at the bottom shows how many tokens (small pieces of text) the AI writes each second (writing speed) and how full its memory is. /tps adds the wait before the first word and the time tools took; /tps again goes back.

### `/settings`

*Also: `/config`, `/prefs`*

**Every option, what it accepts, and its default.**

*While the agent works:* runs at once.

One list of every setting with a plain-language description, the range it accepts and what it shipped as, so you can always get back to a known state.

### `/prompts`

*Also: `/prompt`*

**Read or change the AI's standing instructions.**

*While the agent works:* runs at once.

The instructions the AI is given before it sees your message — how careful to be, how to report what it did. You can switch sections off or rewrite them. Advanced: changing these changes how the AI behaves everywhere.

### `/reset`

*Also: `/defaults`*

**Put things back the way they shipped.**

*While the agent works:* runs at once.

Undoes your changes, in whichever area you pick — settings, instructions, or feature switches. Use this when something is behaving oddly and you no longer remember what you changed.

### `/hooks`

**Your own checks before and after the AI's actions.**

*While the agent works:* runs at once.

A hook is a command you write in your settings file. It runs before the AI uses a tool (and can stop it), after a tool has run, or when an answer is finished. The page lists the hooks loaded now, or says there are none; shows where the settings file is on this computer; gives an example ready to copy for your system; and states the rules. None ships with the program. Opening the page changes nothing.

## Background helpers

### `/research <question>`

**Send helper agents to investigate, each on one angle.**

*While the agent works:* /research and /research help / --help / -h run at once; the other forms run when the turn ends.

The everyday investigation tool, for questions about code and this machine: 4 to 10 helpers, each working ONE fixed lane (what already exists here, prior art, the primary sources, what the target actually demands; from 5 helpers up a verifier attacks the others' conclusions). Each helper is a full model session, so the dialog shows the cost before anything starts. Worth it when being wrong is expensive; waste when a single search would answer.

Every run saves each helper's report to a file in your Gorilla-OSINT-Dossiers folder (in Documents, or in your home folder if there is no Documents), outside the working folder and readable by your account only, before the answer is written. If the answer never gets written, /osint --recover writes it up from that file.

/research help shows this page and starts nothing. If the research helpers are switched off in /context the command says so instead of opening the cost dialog. For questions about the world rather than this machine — graded sources, the official record against the reporting — see /osint.

### `/osint <question>`

*Also: `/dossier`*

**The serious one. Professional dossier. Burns real money.**

*While the agent works:* /osint and /osint --recover / help / --help / -h run at once; the other forms run when the turn ends.

A professional intelligence assessment, not a chat answer. The model in charge first breaks the question into up to 7 ranked parts, which every helper is given; then it works the question in fixed lanes, one helper per lane: the official record, the scholarly literature and data, the reporting, and the strongest case against, with more lanes as you add helpers. No lane searches your own machine. Helpers start from a built-in atlas of free sources (scholarly indexes, official statistics, filings, humanitarian data, news) and the open web, are told to grade every claim on two axes like a real intelligence shop, and the dossier states plainly what could NOT be established. The model may ask for ONE follow-up to close a gap; the program refuses a second. OFF by default — arm it in /context; it also needs the research helpers switched on there. Every run starts with a warning showing the burn rate in money, because 4-10 helpers is 4-10 full model sessions. Your question and the search terms go to your model provider and to the search services; the dossier file stays on this machine. Type /osint alone, or /osint help, for the full explanation page.

/osint --recover writes up a run that collected its findings but never produced the dossier — the usual outcome when a connection drops or the model runs out of room at the very last step. It costs nothing to look: the findings are already on disk and in the local store, and it lists every past run so you can pick one. The write-up happens in a fresh conversation carrying only those findings, which is exactly why it succeeds where the original run ran out of room. Nothing is collected again and no helpers are sent out.

### `/review [--quick|--security|--full] [--diff REF] [folder]`

*Also: `/audit`, `/codereview`*

**Run real analysers over your code and report honestly.**

*While the agent works:* /review help / --help / -h run at once; otherwise it is queued and runs when the turn ends.

A professional static-analysis and security review, built in. Point it at a folder, a file, or your changes and it runs the real analysers installed on your machine — the ones that find memory errors, injection, leaked secrets, unchecked errors — picking whichever suit the languages actually present. C, C++, Go, Python, JavaScript, TypeScript, Rust, shell and more.

With no arguments it reviews your current folder. Add a path for somewhere else; put it in quotes if it has spaces.

**What it needs.** Python 3, and the analysers themselves. The part that drives them and reads their output lives inside this program; the analysers do not, and it tells you which are missing and how to get them.

**What leaves your machine.** Most analysers read your files and nothing else. A few fetch something when they run: semgrep downloads its rule packs (its usage reporting is switched off), cargo audit downloads a list of known vulnerabilities, and the Go and Rust tools download any dependency of your project that is not already on disk. Before anything runs you are shown exactly which of these are installed and apply to your code, and asked.

**Where the results go.** Every tool's full output is kept in this program's own cache folder, and the answer gives you the path. Nothing is written into the folder being reviewed.

**How deep:**
  /review                    the normal pass — fast checks and static analysis, and it escalates to the deep security tools ON ITS OWN for any file that looks security-shaped. This is usually the one you want.
  /review --quick            linters and formatters only. No static analysis, no security tools, no search for leaked secrets — and the answer names every analyser it left out.
  /review --security         only the security analysers — the search for leaked secrets, the security tools and the static analysers — with the deep pass forced over every file. No linters, no formatters; the answer names the ones it left out, and lists only security findings.
  /review --full             every analyser of every kind, with the deep pass forced over every file. The slowest, and the only one that leaves nothing out.
  /review --diff HEAD        only what you changed. Add a ref for something else: --diff origin/main. If nothing has changed it says so; that is not a clean report.

These combine, and the order does not matter: /review --security --diff HEAD internal/auth

**It tells you what did NOT run.** That is the part that matters. The analysers have to be installed on your machine, and if they are missing they simply find nothing — which looks exactly like a clean report. So the answer always starts with which tools ran, which are missing, and which failed; and if none of them are installed it refuses to run at all rather than hand you a reassuring blank.

It also flags every line that two or more DIFFERENT tools complained about independently. Those are the ones worth reading first.

What it cannot do: find wrong logic, a broken assumption, or an error quietly ignored. No static tool can. This is half a review and it says so — the AI still has to read the code, and should tell you it did.

### `/port [operation] [--onto REF] [--series DIR] [--build CMD]`

*Also: `/patch`, `/backport`, `/forwardport`*

**Move patches to another version of the code.**

*While the agent works:* /port help / --help / -h run at once; otherwise it is queued and runs when the turn ends.

For work written against one version of a tree that has to live on another. The kernel and Firefox loop: old tree, existing patches, new upstream version, rebase, conflicts, resolve, build, test.

**What it does:**
  /port inspect                  read the tree and patches, change NOTHING. Start here.
  /port forward-port --onto REF  carry patches onto a NEWER base
  /port backport --onto REF      carry them onto an OLDER base
  /port rebase --onto REF        move this branch's own commits
  /port refresh --patch FILE     regenerate a patch so it applies again
  /port series --series DIR      a whole numbered series, in order

**Why the answer is longer than yes or no.** A patch can land four different ways and they are not equivalent. Applied clean means it matched exactly. Applied three-way means the context had moved and git merged it using real history. Applied WITH FUZZ means the hunk was relocated by searching for the lines around it — and if those lines appear twice in the file, the change can land in the wrong place and still report success. Already-present means upstream has it and the patch should be dropped, not forced in twice.

So it tells you which of those happened for every patch, and shows you the diff for anything fuzzed.

**Add --build to actually verify.** Without a build command nothing is compiled: the patches applying is not evidence the result works, and it will say so rather than let you think otherwise.
  /port forward-port --onto v6.12 --build "make -j8"

Anything that changes your tree asks first. /port inspect never does, because it only reads.

Type /port help to read this again at any time.

### `/work`

**Pick Economy, Time-sensitive or Fast helper-agent limit.**

*While the agent works:* runs at once.

Three modes, saved so every conversation starts in the one you chose:

economy — solo, no helper agents. The default. It limits helpers only: model, effort and tokens are unchanged.
time-sensitive — up to 6 helper agents at once, for a deadline.
fast — up to 1000 helper agents. Spends the most; use it on purpose.

HOW TO PICK: type /work followed by the name, e.g. /work time-sensitive. /work alone shows the current one. It is the same dial as the helper limit in /context, which can also set any number in between.

SPENDING LIMITS (off until you set them): /work tokens 200000 stops a turn at that many tokens; /work budget 5 stops the session at $5; /work reader cheap runs read-only helpers on the cheapest priced model of your provider. 0 or off removes each one.

### `/yolo`

*Also: `/auto`, `/autopilot`, `/goal`*

**Approve everything for this conversation. No more prompts.**

*While the agent works:* /yolo and /yolo off run at once; the other forms run when the turn ends.

Normally the program stops and asks before it edits a file, runs a command, or reaches the internet. This turns that off for the conversation you are in: every tool call is approved automatically, including every research helper — which is the point, because a ten-helper run otherwise asks you the same question ten times.

What you are handing over: file edits, shell commands and web access, unattended. Use it when you have told the agent to get on with a job and you do not want to babysit it. Do not use it in a folder you cannot afford to have changed.

It lasts only as long as this conversation and is never written to disk, so it cannot silently follow you into tomorrow.

It works while the agent is running. Forgot to turn it on? Type /yolo now: the turn is not cancelled, and any question already waiting is approved. Typing /yolo again changes nothing; /yolo off turns it off, and the next tool call asks again. Things that can never be undone, and paths outside your project, are still asked. /tasks still stops helpers at any time.

### `/tasks`

*Also: `/task`, `/agents`, `/kill`*

**See and stop background helpers.**

*While the agent works:* runs at once.

The AI can start helpers to work on parts of a job. Each one costs quota of its own, so this is where you check what is running and stop anything you do not want.

### `/helpers`

*Also: `/roles`*

**The three kinds of helper and how to ask for each.**

*While the agent works:* runs at once.

The AI can send out helpers: short side conversations that each do one job. There are three kinds. explore only looks; plan writes a step-by-step plan; coder changes files and runs commands, and still asks you before every change. You ask in ordinary words, such as "use a plan helper to work out how to ...". The page explains each kind, where to watch them (/tasks) and how many are allowed (/context). Opening it changes nothing.

## Help

### `/help`

*Also: `/commands`, `/?`*

**This list.**

*While the agent works:* runs at once.

Every command, what it does, and what it costs or changes.

### `/editor`

*Also: `/acp`*

**Use this program inside Zed or a JetBrains editor.**

*While the agent works:* runs at once.

Explains editor mode: Gorilla OpenCode working inside a code editor that speaks the Agent Client Protocol, such as Zed or a JetBrains editor, instead of in this window. The page has the exact lines to put in Zed's settings, says what the editor shows (each action, each permission question, the record of what ran) and what does not work there yet. Choose a provider here first; the editor uses it. Opening the page changes nothing.

### `/sitrep`

**A status report read from what was recorded.**

*While the agent works:* runs at once.

Shows where this conversation stands: the last thing that worked, the last thing that failed and why, the files written, whether a build or test was attempted and how it ended, the folders and permission mode in force, and the next action. Every line is read from the recorded tool calls and their results, so it cannot claim work that was never run. Opening it changes nothing.

## Keys

Keyboard shortcuts, the same list as the Keys group of `/help`.

| | What it does | Setting |
|---|---|---|
| `Enter` | Send your message. Submits the text in the input box to the model. Use Shift+Enter or Ctrl+J for a newline without sending. | - |
| `Esc` | Cancel the current run or close a dialog. Stops an in-flight reply or tool call, closes an open dialog, or cancels attachment delete mode. | - |
| `Ctrl+N` | Start a new session. Opens a fresh conversation in the current folder without closing the window. | - |
| `Ctrl+S` | Switch to another session. Opens the session picker so you can resume an earlier conversation. | - |
| `Ctrl+O` | Switch model. Opens the model picker (same as /model) so you can change provider or model mid-session. | - |
| `Ctrl+K` | Open the command palette. Lists available actions and custom commands you can run with Enter. | - |
| `? / F1` | Open or close /help. Press ? on an empty prompt or F1 anywhere to toggle this help reference. | - |
| `Shift+Tab` | Cycle permission mode. Switches between ask, auto-edit, plan and yolo permission modes (same as /mode). | - |
| `Ctrl+A` | Copy the whole conversation. Copies the entire transcript to your system clipboard. | - |
| `Ctrl+F` | Attach files to your message. Opens the file picker to attach images or files to the next prompt. | - |
| `Ctrl+V` | Attach a picture from the clipboard. Pastes an image from the system clipboard as an attachment (Windows, Linux Wayland/X11). Right-click never attaches a picture. | - |
| `Ctrl+G` | Open or close step details. Toggles a dedicated view showing full thoughts, commands, and errors for recent steps. Ctrl+O stays model choice; /expand stays available. | - |
| `@` | Complete a file path. Opens the file completion popup while typing a message. | - |
| `Ctrl+E` | Compose in your external editor. Opens $EDITOR so you can write a long prompt and return it to the input box. | - |
| `Ctrl+R` | Delete an attachment (Ctrl+R+i or Ctrl+R+R). Press Ctrl+R followed by an attachment number to remove one attachment, or Ctrl+R then R to remove all attachments. | - |
| `Ctrl+L` | View internal logs. Opens the log viewer to inspect recent errors, API calls and diagnostics. | - |
| `Ctrl+T` | Switch colour theme. Opens the colour theme picker so you can change the palette. | - |
| `Ctrl+Y` | Toggle text selection mode. Pauses mouse capture so you can select and copy text directly with the mouse. | - |
| `PgUp / PgDn` | Scroll conversation by page (or Ctrl+U / Ctrl+D for half page). Scrolls the transcript up or down when viewing inside the alternate screen viewport. | - |
| `Ctrl+C` | Quit Gorilla OpenCode. Opens the quit confirmation (or exits immediately on a second press). | - |

## Happens by itself

What Gorilla OpenCode does without being asked, and the setting that controls each.

| | What it does | Setting |
|---|---|---|
| `Automatic summary` | Summarizes a long conversation (including between tool steps) and keeps the same session. When the conversation reaches the lower of 85% of the usable window and autoCompactMaxTokens (default: 150,000), Gorilla OpenCode summarizes it between tool steps or after a reply, prints 'summarized from X to Y tokens, same session, work continues', and continues working in the same session. Controlled by autoCompact (default: on) and autoCompactMaxTokens in config.json; run /compact to trigger it early. | autoCompact, autoCompactMaxTokens (config.json) / /compact |
| `Old tool output left out` | Trims stale tool results from older turns to save tokens. Large outputs from earlier tool calls are pruned from what is re-sent to the model while keeping your transcript intact on disk. Adjust context components and limits in /context. | loadout / /context |
| `Compact two-column layout` | Groups finished steps into single lines and hides succeeded tool bodies. Prints a clean two-column scrollback with prose capped around 100 columns. Use /expand [N] to inspect any hidden step output, or /fullview on (fullView in config.json) to restore the verbose view. | fullView (config.json) / /fullview |
| `Helper programs` | Shows which helper programs are here and offers to install a missing one. /arsenal lists helper programs (OCR, video, images, search) and the command for each missing one. A missing one can be offered once as 'install now? y / n / never'; nothing is installed without your y. /settings changes how Gorilla behaves. | /arsenal, /settings |
| `Small question, small answer` | A look, list or what-is question gets one quick look and an answer, never a heavy job. "What's in this folder?" is answered with the built-in ls or view in about a second. An audit, scan or build starts only when you name it or confirm it, and the Fieldkit suggestions shown beside your message leave out everything you did not ask for. Slash suggestions while you type list only commands that match the typed words. | /find, /settings (always on; nothing to switch) |
| `Live token meter` | Counts tokens on a line of its own under the status bar while the AI works. Shows prompt tokens read so far and the reading speed, tokens written and the writing speed, tokens used this turn and this session, time to the first word and time elapsed, also while a tool runs. The words "about" mark an estimate. The last values stay until the next request. Narrow windows drop the last figures, never letters. Turn it off or choose compact or full in /settings. | tui.meter, tui.meterStyle (/settings) |
| `Scrollback vs alternate screen` | Writes finished turns into your terminal's real scrollback. By default alternateScreen is off so mouse wheel, Select-All and terminal search work natively. Turn alternateScreen on in /settings to use the full-screen viewport. | alternateScreen (config.json) / /settings |
| `Project instructions auto-load` | Reads project instruction files in your own repositories. Automatically loads trusted instruction files listed in contextPaths when working in a repository owned by you. Untrusted repositories are skipped for safety. | contextPaths (config.json) |
| `Session cost warnings` | Warns in the status bar each time session spend crosses the threshold. Highlights the cost chip and warns once per multiple of costWarnUSD (default: $5; set costWarnUSD to 0 in config.json to disable). | costWarnUSD (config.json) |
| `Show thinking & tool calls` | Controls what is displayed in the transcript without extra API cost. Reasoning display, tool-call lines and per-message timestamps are on by default (cost: free). Asking the model to generate extra reasoning (extras-reasoning-generate) is off by default because it spends tokens. | extras-reasoning-show, extras-toolcalls-show, extras-timestamps-show (/settings) |
| `Local fallback models (headless)` | Falls back to an available local model when a headless run's model is unreachable. In non-interactive (-p / ACP) runs, if the configured model cannot be reached, Gorilla OpenCode tries the local models listed in preferredLocalModels before failing. | preferredLocalModels (config.json) |

## Tools the AI can use

Every tool the AI may call. You do not type these: the AI picks them, and the Setting column says when it asks you first.

| | What it does | Setting |
|---|---|---|
| `bash` | Runs a shell command on Linux and macOS. Runs one command in your project folder and shows its output. Asks before running unless the mode allows it (/mode, Shift+Tab). | asks first (/mode) |
| `powershell` | Runs a PowerShell command on Windows. The Windows form of bash: one command in your project folder, with its output. Asks before running unless the mode allows it. | asks first (/mode) |
| `view` | Reads a file with line numbers. Reads a text file (or part of a long one) so the AI can quote and change exact lines. Never changes anything. | read-only |
| `find` | Searches code and finds files. One tool for searching text, finding files by name and listing folders; it replaces grep, glob and ls. | read-only |
| `edit` | Changes part of a file. Replaces exact text in a file, creates a new file or removes content. You see the change before it is made unless the mode allows edits. | asks first (/mode) |
| `write` | Writes a whole file. Creates a file or replaces its whole content. You see it before it is written unless the mode allows edits. | asks first (/mode) |
| `patch` | Changes several files at once. Applies one coordinated change across several files, so related edits land together. | asks first (/mode) |
| `files` | Copies, moves, renames, deletes and archives files. File-manager work: copy, mirror, move, rename, delete, zip/7z/tar.xz archives, and details such as owner, permissions and hidden files. | asks first for changes |
| `diagnostics` | Shows errors and warnings in your code. Asks the language servers for the errors and warnings in a file or the whole project. | read-only |
| `web_fetch` | Opens a web page or document from the internet. Fetches one address you gave or the AI needs (documentation, a changelog, an API answer) and reads it as text. | asks first (/mode) |
| `web_search` | Searches the web and scholarly sources. Searches by keyword before guessing an address or a fact, and returns the results with their addresses. | asks first (/mode) |
| `convert` | Turns a document into Markdown. Reads a local PDF, Word, Excel, PowerPoint, EPUB, HTML, CSV or zip file as Markdown; out= saves it as a new .md file. | asks first only to save (out=) |
| `repomap` | Lists the code: files with their functions and types. Gives the AI a short map of the source files (names only, cut to a size limit) so it finds where something lives without opening whole files. | read-only |
| `review` | Runs static analysis and security checks over a folder. Runs the code-review and security scanners that are installed over a folder and reports what they find (same as /review). | asks first (/mode) |
| `binary_inspect` | Looks inside a program without running it. Reads an executable or library (ELF, PE, Mach-O): its sections, imports, strings and signatures, never running it. | read-only |
| `archive` | Lists or unpacks what is inside an archive. Lists the files inside a zip, tar or similar archive, or unpacks it inside the project after asking; nothing is overwritten. | asks first to unpack |
| `patch_port` | Moves patches between versions of a codebase. Forward-ports or back-ports patches from one version of a git tree to another and reports what applied (same as /port). | asks first (/mode) |
| `sparse` | Checks Linux kernel C code with sparse. Runs the kernel's semantic checker on one C file and reports what a compiler misses (user/kernel pointers, endianness). | asks first (/mode) |
| `bio_lookup` | Looks up biology and chemistry records. Reads structured records (genes, proteins, compounds) from public databases, not papers about them. | does not ask (public records only) |
| `windows` | Reads Windows system facts. Reads registry values, services, the event log, scheduled tasks and hardware facts on Windows. Read-only, so it does not ask. | read-only |
| `peers` | Lists the other Gorilla OpenCode sessions on this computer. Shows the other sessions running under your user on this computer (same as /peers). | read-only |
| `send_message` | Sends a short note to another session on this computer. Sends a short text to another Gorilla OpenCode session named by peers (same as /message). You see it before it goes. | asks first |
| `usage` | Says what this session has cost so far. Reports the cost of this session and how much allowance or balance is left (same as /usage). | read-only |
| `arsenal` | Says which helper programs are installed and offers a missing one. Lists the helper programs (for example for reading scans or video). When one is missing it can ask you whether to install it; nothing is installed without your yes. | read-only |
| `tool_search` | Loads a tool the AI does not have yet. Some tools are listed by name only to save tokens; this loads one when it is needed (see /context). | read-only |
| `bash_output` | Shows a long command running in the background. Lists the commands the AI started with background, or shows one's output so far and its exit code. Loaded on demand. | read-only |
| `bash_stop` | Ends a background command. Stops a background command and what it started. The AI uses it only when you ask; a command is never stopped because it has run long. | only on request |
| `agent` | Starts a helper AI in its own session. Hands one part of the job to a helper with its own role and tools; its answer comes back to the main conversation (see /helpers). | helpers (/helpers) |
| `research` | Investigates a question with several helpers. Sends several helpers at one question from fixed angles and merges what they find (same as /research). | costs tokens; says so first |

---

*This page is generated. If a command is missing from it, that is a bug in
the program rather than in the documentation — the registry and this file are
held together by a test.*
