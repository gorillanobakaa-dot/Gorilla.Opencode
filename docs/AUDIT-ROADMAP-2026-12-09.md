# Audit roadmap — qwen.4 trial (2026-12-09)

Status: PLAN ONLY. Nothing here was built or tested locally (tests run in GitHub CI, builds only through `fieldkit emerge`).
Source of the problem list: the owner's 54-line task list (sections 1-10). Evidence below is `file:line` in this repo unless a path says otherwise.

**Screenshots: now reviewed.** 19 of 23 files in `C:\Users\gorilla1\Pictures\Screenshots` (2026-12-09) were read by a Haiku reader; 080455, 082241, 082418 and 083011 were refused by the tool router when read and 081542 is an unreadable crop, so those 5 are NOT reviewed (owner: re-send or tell me to run the router command). `100346` is the teleport attempt and was skipped. Findings are in "Screenshot evidence" below.

How the audit was done: economy mode. Two read-only Haiku explorers summarised the 112 KB bug report and the 1.9 MB LM Studio log (summaries in the session notes folder, `audit-artifact-summaries.md`); a third audited Fieldkit. Source evidence was read directly.

Priority: P0 = data/answer loss or money burn, P1 = daily friction, P2 = polish.

## Key finding (explains section 1 as a whole)

The session did not "disconnect" mysteriously. Two separate causes stack:

1. **The client kills local-model requests at ~60 s.** LM Studio log: from 05:32:49 every chat request is cancelled ~60 s after it starts ("Client disconnected. Stopping generation", 8 times), while the model was still processing a 1-5K-token prompt at ~25 tok/s (50-170 s). So the answer was never generated (`content:""`). The 60 s is `ProfileUnconstrained.FirstByte = 60s` (`internal/config/connprofile.go:169`) fed into `ResponseHeaderTimeout` (`internal/llm/provider/httpclient.go:75`, `internal/config/loadout.go:1610-1617`). A loopback model's "first byte" is prompt-processing time, which that profile assumes is near zero.
2. **The model killed its own host.** Bug report: `Stop-Process -Id 44812 -Force` on the installed `gorilla-opencode.exe` while the session ran inside it; the call "never returned" and a 33-minute silence followed.

## Screenshot evidence (19 of 23 reviewed)

| Time | Screen | What it shows | Maps to |
|---|---|---|---|
| 04:02 | /context | 27,489/32,768 tokens; tool lines cut with "..."; red "Refused by the user's before_tool hook ... tests run in GitHub CI" for `go test` | 1.5, 5.5 |
| 08:09 | /context | **`Post "http://127.0.0.1:1234/v1/chat/completions": net/http: timeout awaiting response headers`** — the exact Go error of the `ResponseHeaderTimeout`, confirming the Key finding (1.1, 1.4, X5); also advice lines/paths truncated | 1.1, 1.4, 5.5 |
| 08:13-08:16 | Details: System prompt / MCP tools / Program and hook messages | Lists with no explanation; "[OWNER STEER] The user sent this while you worked. Do what it..." cut off | 6.4, 5.5 |
| 08:18 | Details: Your messages | Several questions truncated with "..." despite free width | 5.5 |
| 08:21 | Details: Model answers | Raw markdown shown literally (`**What you asked:**`, `**18**`); English answer truncated | 5.5, **new X9** |
| 08:48 | /arsenal | "This build carries no built-in helpers (a plain developer build)", only a `winget` command | 2.6 |
| 08:52 | /settings (2-19 of 40) | Long descriptions clipped with "..." at the right edge; bold orange header | 5.2, 5.5, 2.6 |
| 08:59-09:05 | /find | English heading over a Romanian menu; "Explicatiile de mai jos sunt in engleza" then English help; "1" returns "Calculatorul merge greu" and the menu repeats; "Fa asta acum" prints the process list with no blank line after "O clipa..." | 7.1-7.3, 5.3 |
| 09:05 | quota block | Unlabelled red-yellow-green bar, "62.00%", English status above a Romanian menu | 6.5, 7.1 |
| 09:07 | /clear | `> /clear` and the status bar repeated several times: **duplication confirmed** | 5.1, 4.4 |
| 09:14 | chat | Model answers "Nu inteleg ce doresti sa fac" to input "0"; helper request fails: "Sub-agents are OFF (helper leash is 0, the default Economy mode)" followed by a Romanian reply | 3.1, **new X10** |
| 09:25 | model picker | List truncated ("... +33"); language list in English names | 7.2 |

New findings from the screenshots:
- **X9** Model-answer pages show raw markdown instead of rendering it (P2; renderer for the Details page).
- **X10** The model answers in Romanian to an English UI, and the sub-agent refusal text reaches the user in English while the reply is Romanian: language of the model answer follows the owner's history, not the UI setting (P2, document or add a response-language rule).
- 5.1 is now **confirmed** (duplicated prompt and status bar after `/clear`); 5.4 (Tool calls overlap) is not in the 19 reviewed files, so it is still a hypothesis.

## Second pass: what the pictures show beyond the first summary (all 20 pasted screenshots read directly)

The first pass used a Haiku reader for the screenshots and missed these. Evidence is from the screenshots the owner pasted.

**Compaction and re-reading (section 1): confirmed with numbers**
- Compaction error text, verbatim: "failed to summarize: the server took the request and sent nothing back, twice ... (waited 1m0s each time; GORILLA_OPENCODE_FIRST_BYTE_TIMEOUT changes that): Post http://127.0.0.1:1234/v1/chat/completions: net/http: timeout awaiting response headers" (05:36:50 and 05:42:39). The 60 s `FirstByte` of the Unconstrained profile (`connprofile.go:169`) is proven. The message names the env var but not the real cause: a local model reading a long prompt is not "idle and starting up", so the "shared endpoints" hint is wrong for localhost.
- Status bar: "first word 17m18s, 4.3 tok/s, 414 tokens". The exported report (read directly) lists first words of 16m25s for 42 tokens, 13m56s for 129 tokens, 8m39s for 66 tokens. The wait is prompt re-reading, not generation.
- Quota block: "96% of this session's input (562.6K of 585.1K tokens) was the conversation sent again"; status bar "Context: 23.9K, Cost: $0.00 (96% re-sent)". The program measures the re-send but only warns ("Run /compact or start a new session", 05:08:45); it does not act, and `/compact` itself fails (above). **Fix:** when the re-sent share is high and the server shows no prefix cache, trim old tool results before the next request (cheap, no model call); make `/compact` work on local models (1.1).
- /context at 04:02: window 32,768, auto-summary at 27,852 (83.9% used). At 08:09: window 65,536, auto-summary at 55,705. The line beside it says "autoCompactMaxTokens=150,000 in config.json", larger than either window and meaningless to the reader. "Space kept for the answer: 8,192 (25%)" holds a quarter of a 32K window back. **Fix:** show the effective threshold, explain the reserve, clamp the reserve on small windows.
- Cost of the plan file: three `edit` calls on `master.plan.md` cost 987 + 945 + 945 output tokens and the `write` 642: about 3,500 tokens at 4.3 tok/s is roughly 13 minutes of generation spent rewriting the same file. **Fix:** prompt rule and `edit` guidance: append to a plan file with one small edit per step.
- Wasted search: 36 of 42 tool calls in "Details: Tool calls" are `files {"action":"list", path: C:\Users\gorilla1...}` and `find` over the whole home directory; one `find` result is 2,866 tokens, the biggest item in the session. The task named one file. **Fix:** refuse or cap `files list`/`find` on a home or drive root (ask for a narrower path), cap results (existing output-cap rule, `full=true` for more), and add "start from the file the user named" to the small-model prompt.

**Chat rendering (section 5)**
- The `files` tool is labelled "Edited" in the transcript, with raw JSON as the title: `Edited ({"action":"list","path":"C:\\Users\\gorilla1\\Desktop\\qw...)`, `Edited 2 files ({"action":"list"...}, +1)`. A read-only listing shown as a file edit is a real bug in the tool-call label mapping. **Fix:** map `files` actions to Listed/Read/Searched with only the path; test per tool.
- Toast wall: each message is wrapped in a gorilla/warning emoji frame and they pile up: "Agent is working. esc cancels it. These work now: ..." appears 3 times (04:16:42, 04:17:40, 04:36:28), plus "The standing mode is already auto ... Shift+Tab cycles" and "Queued (1): the agent gets it at its next step". Each compaction error is a 3-line red block, shown twice. **Fix:** one-line toasts, no emoji frame, merge identical toasts into a count, cap the stack, put errors in a dismissible block.
- The whole status bar has a solid red background ("AUTO - approving without asking"), which reads as a permanent alarm. **Fix:** red only for a real error.
- "Details: Tool calls" and "Details: Tool results": the dialog is taller than the terminal, so its header is cut off and error text from above sits against the border (confirms 5.4). The Tool-results page uses a different column layout from Tool calls (label, then `~ 2,866 tok Q#3` at the end). **Fix:** compute dialog height from terminal rows and use one column layout for all Details pages.
- Diffs: side-by-side lines cut mid-comment ("EnsureConsoleFont configures a crisp TrueType monospa...") and "... +3 more lines (/expand to view)" between hunks; no blank line around blocks (confirms 5.3).
- `/clear` (last picture): after `/clear` the suggestion popup ("/clear Start a fresh conversation. / /purge"), the prompt and the status bar appear **three times** stacked: confirms 5.1/4.4, and shows the popup is not dismissed when the command runs. That run was on GPT-6-Luna (ChatGPT sign-in), so the bug is not specific to the local model.
- `/find` output is printed **below the status line** of the main program ("tokens 23.5K in ... fieldkit find: say what you want to do"): the child process writes into the same scrollback area as the status bar, so they interleave. **Fix:** run `/find` in an alternate screen or a proper dialog, then restore the status bar.

**/settings**
- The heading says "10 of 28 differ from the shipped defaults"; the footer says "(2-19 of 40)": two different totals. Names are cut in the name column ("Ask the model to think out ...", "Show tool calls and their r...", "Small-model profile (6 core...") although the screen is wide; descriptions end in "...". Three different settings show the identical OFF text ("it is hidden - but this saves you NOTHING..."), which looks like a copy-paste bug. "Show me the working" is a bold section header with no explanation. **Fix:** one total, a name column as wide as the longest name, wrap descriptions, give each setting its own ON/OFF text, test.

**/find**
- Gorilla prints an English line ("fieldkit find: say what you want to do ...") above a Romanian Fieldkit menu; the language row reads "Limba (Language): Română". After "Citește cum se folosește", Fieldkit itself says "Explicațiile de mai jos sunt în engleză" and prints English flag descriptions: the card text for `fieldkit size find` has no Romanian version. **Fix:** per-language completeness test for card text, and one language decision made by Gorilla (7.1).
- "Fă asta acum" prints a process table with no blank line after "O clipă...", and the same card is printed twice in a row.

**/arsenal**
- Confirmed: "This build carries no built-in helpers (a plain developer build). Release builds do."; tesseract and imagemagick show "installed" but nothing tells the model or the user what to do with them (2.6).

**Quota block**
- A red-to-green gradient bar is filled to 62% under "62% left, 38% used": the filled end is red, so it reads as nearly empty while the text says the opposite. "You're halfway through your bananas..." with 62% left is not a plain statement. **Fix:** one colour scale (green = plenty) and a plain sentence ("62% of your allowance is left; it resets in 16 days 18 hours").

### F1: default font 22 (owner decision, replaces the 20 job)
- What: `defaultWinSize` 18 to **22** in `internal/tui/consolefont_windows.go:23`, the two doc comments that say "18 by default", and `consolefont_windows_test.go` (expected default and the out-of-range comment; the override test uses a value that is neither the old nor the new default, e.g. 24, so it still proves the override). One constant drives Cascadia Mono, Cascadia Code, Consolas and Lucida Console (`preferredWindowsFontSize()`).
- Build only through `fieldkit emerge`; do not copy `gorilla-opencode-new.exe` over the installed program by hand (X2). The 20-point exe on the Desktop is reference only.
- Check: CI runs `TestWindowsFontPreferencesRespectDefaultsAndEnv`. On screen, check that the `/context` dialog and the diff view still fit at 22; the cut-off dialogs above get worse at a larger font, so 5.4 should land first or together. Priority P1.
- The uncommitted 20-point edits sit in the main checkout, which belongs to Zero; replace them with the 22 change in a worktree PR instead of committing them.

## Roadmap table

| # | Problem | Root cause (evidence) | Fix | Test | Pri |
|---|---|---|---|---|---|
| 1.1 | Compaction failed twice | `Summarize` sends the whole history in ONE non-streaming `SendMessages` call (`internal/llm/agent/agent.go:1492-1600`); non-streaming headers arrive only after the full summary is generated, so the 60 s header timeout (see above) fires. No chunking, no progress. A reasoning model returning empty `content` also gives "empty summary returned" (agent.go ~1600). | (a) For on-machine models (`models.IsOnMachine`) exempt/scale `FirstByte` by prompt size / measured pp speed; (b) make Summarize stream, or at least use a stall timer; (c) chunk-summarize when history exceeds the window; (d) fall back to `reasoning_content`; (e) show the real error in the TUI. | Unit: fake slow server (>FirstByte) must still summarize; chunking test; empty-content fallback test. | P0 |
| 1.2 | Hours re-reading the conversation | Same 60 s cancel: every retry restarts prompt processing from scratch. Also prefix cache mostly missed: LM Studio `f_sim_best = 0.237` (log line 21848) means something near the top of the prompt changes per turn (candidates: dynamic env/time lines, tool list order, queued-steer injection, fieldkit hook context). `cache_prompt:true` is sent (`internal/llm/provider/localfast.go:36`) but the stable-prefix claim is not held. | Fix 1.1 first; then add a prefix-stability probe: hash the first N KB of the request per turn and log the first differing offset; move volatile text after the stable prefix. | `prompt_stability_test.go` extended to the full wire request (system + tools + first messages) across two consecutive turns. | P0 |
| 1.3 | Unintended `go build` | Bug report 21:33-21:40: raw `go build -o ...exe .`; the user's global rule says builds only via `fieldkit emerge`. The tool router blocks `go test` but not `go build`. The task text asked to compile, so this was partly in scope — the real fault is the route, not the intent. | Add a before_tool rule refusing raw `go build/install` with the `fieldkit emerge` command in the message (Fieldkit repo). Do not rebuild now. | Fieldkit hook test: `go build` refused, `fieldkit emerge` allowed. | P1 |
| 1.4 | Qwen never answered in the UI | LM Studio: final two generations `content:""`, `finish_reason:"stop"` — an artifact of the cancel (see Key finding 1). Nothing to render. The UI also showed no error. | Fix 1.1; when a request is cancelled by our own timeout, show "Timed out after Ns waiting for the model to read the prompt (X tokens at Y tok/s)" instead of silence. | TUI test: timeout error surfaces as a visible message. | P0 |
| 1.5 | Repeated command failures | (a) `go test` refused by hook — correct, but the model retried similar forms; (b) shell guard rewrote `(Get-FileHash ...).Hash` into `fieldkit size hash "SHA256).Hash"` (bug report 04:24, "YOU ARE REPEATING YOURSELF"). | (a) Put "tests run in CI: use `fieldkit ship ci-wait`" in the refusal text and add it to the small-model prompt; (b) fix the guard so PowerShell subexpressions/`.Property` are not treated as a hash request (Fieldkit router). | Router test with the exact failing command string. | P1 |
| 1.6 | Suspected silent disconnect | See Key finding 1 and 2. Also: `Stop-Process` of own PID. | Refuse (hook + tool) any kill of the running `gorilla-opencode` PID/image name and its parents; explain why. Add a stall/timeout banner (1.4). | Tool test: kill of own PID refused. | P0 |
| 1.7 | Steer answered 33 min late | Plain text typed while busy is queued and "reaches the model at its next tool boundary" (`internal/tui/components/chat/editor.go:604-611`). With a 25 tok/s model a "boundary" can be 30 min away. | See 4.2. | | P0 |

### 2 System prompt and tools

| # | Problem | Root cause | Fix | Test | Pri |
|---|---|---|---|---|---|
| 2.1 | Old persona prompts | The `coder-modern` prompt opens "you are a systems engineering agent in a terminal..." (`internal/llm/prompt/coder-modern.txt:1`, seen on the wire at LM Studio log line 1749). Fallback `"You are a helpful assistant"` at `internal/llm/prompt/prompt.go:45`. Old copies in `system-prompts/historical/` and `.claude/worktrees/*` (not shipped, but they confuse greps). Zero "You are a helpful" on the wire in this log, so the worst case is the fallback only. | Remove the persona sentence: start with the task contract (environment + rules). Replace the fallback with a persona-free line. Keep a CI grep test for `^you are` / `helpful assistant` in all shipped prompts. | New `prompt_test`: no persona opener in any prompt; wire-level test. | P1 |
| 2.2 | Bloated/outdated tool descriptions | Wire tools array was ~16,051 chars for only 10 tools (log lines 1209-1595) even in local-trim mode. Brief descriptions (`internal/llm/tools/brief.go`) apply only when `smallProfileOn() \|\| config.LocalTrimActive()` (`internal/llm/agent/agent.go:185-190`); the TSCG-style compact variant is opt-in via env `GORILLA_SCHEMA_VARIANT=C` (`agent.go:183-185`) and still sends property names/types/enums. | Measure each tool's tokens (the `/context` tool numbers); cut descriptions to one line + examples moved to tool_search results; make the compact schema the default for local models once benchmarks agree; budget test per tool. | Budget test: total tools JSON <= N chars for the local profile; per-tool max. | P0 |
| 2.3 | Tool search / TSCG not filtering | `tool_search` (`internal/llm/tools/toolsearch.go`, 661 lines) defers schemas, but (a) the deferral list shows one line per tool, (b) TSCG compact schema is not wired as default and the code comment itself says it keeps the JSON envelope (`compact_schema.go:9-25`) — it compresses descriptions only, so "TSCG" is not a token-level win yet, (c) `fieldkit_describe`/`fieldkit_run` carry big inline catalogs (to verify in the Fieldkit audit below). | Add a CI benchmark reporting tokens/turn with and without tool_search; verify `minSearchScore` returns <= 3 hits with one-line results; cap each result's size; show "tools sent / deferred" in `/context`. | `toolsearch_saving_test.go` already exists: extend with a regression bound on bytes. | P0 |
| 2.4 | Irrelevant Fieldkit suggestions | (see the Fieldkit section below) | | | P1 |
| 2.5 | Fast local tools unused | A trivial font-size task took 13 m 56 s for one turn at 4-10 tok/s (bug report). The model read via `view`/PowerShell; `pfind`/`find` exist (`internal/llm/tools/find.go`). The prompt does not tell small models to start with `find`/`pfind`, and the `tool_search`-first discovery round trip is expensive at 25 tok/s. | Put `find`/`files` in the never-deferred set and add a 2-line "search first with find" rule; add a "fast path" benchmark task (change one constant) with a turn/token budget. | Agent benchmark in CI with a fake model script. | P1 |
| 2.6 | `/arsenal` and `/settings` undiscoverable | `/arsenal` text: "This build carries no built-in helpers (a plain developer build)" (`internal/tui/components/dialog/arsenal.go:854`, `arsenal_builtin.go`). Nobody is told to install tesseract/imagemagick/PowerToys; the model prompt does not mention them. | (a) One-time, dismissible first-run offer listing missing helpers with an "install for me" confirm (never silent: the dialog says nothing installs itself); (b) put a 1-line "capabilities" summary in the system prompt (count + name) and let `tool_search` surface them; (c) same for `/settings`: first-run tip and a `/help` entry; (d) developer builds: explain how to embed helpers. | Dialog test: offer shows once, respects decline. | P2 |

### 3 Cost control

| # | Problem | Root cause | Fix | Test | Pri |
|---|---|---|---|---|---|
| 3.1 | Is `/work economy` enforced? | **Only partly.** `/work economy` just sets the helper leash to 0 (`internal/config/workmode.go:24-27`, `SetWorkMode` → `SetMaxSubAgents`), enforced at `internal/llm/agent/agent-tool.go:144`. It does NOT select a cheaper model, cap tokens, limit tool output or change the provider request. No provider-specific code is involved, so it "works" the same for Gemini/ChatGPT/others only in the sense that no helpers are spawned; the main agent still burns whatever the chosen model costs. Economy is also the default, so users think they have a cost guard. | Name it honestly in `/work` ("limits helpers only"), and add real economy levers: per-turn token ceiling, cheapest-reader routing for read-only helpers, warn when `reasoning effort` is high, session budget stop with a visible banner. Reuse the cost meter (`docs/COST-METER.dual-track.md`). | Test per provider config: economy → helpers refused, ceiling honoured. | P0 |
| 3.2 | Fieldkit economy mode with Haiku readers | See Fieldkit section below. | | | P1 |

### 4 Interactivity and slash commands

| # | Problem | Root cause | Fix | Test | Pri |
|---|---|---|---|---|---|
| 4.1 | Most `/commands` blocked while busy | Allowlist `controlCommands` = tasks, agents, kill, help, commands, context, loadout, tokens (+ `/yolo /plan /add-dir /clear`) in `internal/tui/components/chat/editor.go:522-526`; everything else hits `ReportWarn("Agent is working... These work now: ...")` at `editor.go:612`. The warning text lists only 6 of the ~12 that work. The design rule ("criterion is the command's consequence", editor.go:488-521) is sound; the gap is the non-consequential commands (e.g. `/find`, `/arsenal`, `/settings`, `/theme`, `/export`, `/cost`, `/work`) which are read-only or defer safely. | Classify every command in `internal/commands/registry.go` as READ-ONLY / DEFERRED (applies after the turn, like `pendingRebuild`) / BLOCKING (provider swap, tea.Exec pickers). Allow the first two mid-turn; queue the third with a visible "will run when the turn ends". Generate the warning text from the table. | Table-driven test: every registry command has a class; `TestSendingCommandsAreStillGated` updated. | P0 |
| 4.2 | Steering queued, not sent | `QueueUserMessage` waits for the "next tool boundary" (`editor.go:607`, `agent.QueueUserMessage`). With no boundary (long generation or 30-min reasoning) it never arrives. | Add a "steer now" key (e.g. Ctrl+M or Alt+Enter): cancel the current generation at the next stream chunk, keep partial output, inject the steer, resume. Show "queued/sent" state. Also deliver at the first stream chunk gap, not only at tool boundaries. | Agent test: steer during stream reaches next request within one chunk. | P0 |
| 4.3 | `/help` out of date | `/help` is generated from `internal/commands/registry.go` plus hand-written text; new capabilities (arsenal, work, find...) are not all present. | Generate `/help` entirely from the registry; CI test that every registered command and every `docs/COMMANDS.md` entry appears in help and vice versa. | Parity test registry ↔ help ↔ docs. | P1 |
| 4.4 | `/clear` does not clear the screen | In scrollback (non-alt-screen) mode only `tea.ClearScreen` is issued (`internal/tui/tui.go:2036-2039`); the code comment says terminal scrollback is intentionally left alone, so old text can remain above. In alt-screen mode the list empties by itself. | In scrollback mode also emit the erase-scrollback sequence (`ESC[3J`) behind a setting (default on), and reset the inline renderer's line count so the status bar is not redrawn on top of old frames (see 5.1). | Golden-frame test of the program output after `/clear`. | P1 |
| 4.5 | Audit of all slash commands | Not yet done. | Write `docs/COMMANDS-AUDIT.md` driven by a table (command, class, busy behaviour, in /help, tested). | Same parity test. | P1 |

### 5 TUI rendering

| # | Problem | Root cause (hypothesis where no screenshot) | Fix | Test | Pri |
|---|---|---|---|---|---|
| 5.1 | Prompt/status bar duplicated per failed command or `/clear` (screenshot) | Hypothesis: in scrollback mode Bubble Tea's inline renderer tracks the previous frame's line count; `tea.ClearScreen` plus a layout whose height changes (editor height message, `editor.go:582-585`) leaves earlier bar frames in scrollback. The pasted text shows the whole prompt+status block repeated 3 times. **Needs the screenshot to confirm.** | Reproduce with a PTY harness (`tui_shots.py`); make frame height constant across `/clear`; send `ClearScreen` followed by a full repaint before the next frame. | PTY golden test: 5x `/clear` ⇒ exactly one status bar. | P1 |
| 5.2 | Bold overuse in system messages | Many `.Bold(true)` styles in dialogs (e.g. `internal/tui/components/dialog/context_usage.go:187,229`) and system message renderer. | One style rule: bold only for titles; body regular; add blank lines between blocks. | Snapshot test counting bold runs per message. | P2 |
| 5.3 | No space around file-edit diffs | Diff block renders adjacent to the previous/next lines (screenshot-only; pasted text confirms no blank line before `● Edited` and after the `... +N more lines` footer). | Add one blank line before and after the diff block in the message renderer. | Golden test. | P1 |
| 5.4 | "Details: Tool calls" layout covered by text above | Drill-down body is built from `fit()`-truncated lines (`context_usage.go:184-205`) inside a scroll area whose head lines are not budgeted against height → overlap on small terminals (screenshot needed). | Compute head height first, give the body the rest, clip with a scroll indicator. | Resize test at 80x24 and 169x43 (see macbook-air memory note). | P1 |
| 5.5 | Needless truncation | `fit()` = `ansi.Truncate(s, w, "...")` (`context_usage.go:138`) with `w` derived from a narrow dialog; item labels are pre-cut by `shortPreview(raw, 48/56)` (`internal/llm/agent/context_usage.go:826,835`) so even a wide screen shows a clipped label; the colour grid is capped `min(50, w-4)` (`context_usage.go:164`). | Make the dialog use the available width (up to terminal width - margin); wrap instead of truncating; pass the full label and truncate at render time only. | Width-parametrised test: 200-col render shows full label. | P1 |

### 6 Telemetry, token meter, `/context`

| # | Problem | Root cause | Fix | Test | Pri |
|---|---|---|---|---|---|
| 6.1 | No live tok/s | Status bar shows only first-word time and a last-turn tok/s (`1.8s, 54.3 tok/s, 38 tokens`). | Stream-time counters: read (prompt-processing) speed from the first-chunk latency and prompt tokens, write speed from chunk deltas; show on a second bar line, only while a request is running. Persist last values. | Unit: rate calculator over a fake chunk stream. | P1 |
| 6.2 | Cache read/write = 0 | For OpenAI-compatible local servers `usage()` reads `prompt_tokens_details.cached_tokens` (`internal/llm/provider/openai.go:953-963`); LM Studio / llama.cpp report no such field, so 0 is "unknown", not "none" (`CacheReported` is false → `tui.go:2044`). The real reuse is visible only in the server log (LCP similarity). `/context` still prints `cache read 0 \| cache write 0` as if measured (`internal/llm/agent/context_usage.go:798-800`). Separately, 1.2 says reuse is poor. | Print "not reported by this server" when `CacheReported` is false; for local servers, estimate reuse from time-to-first-byte vs prompt size, or read LM Studio's `/api/v0` stats if present. | Test: unreported cache never rendered as `0`. | P1 |
| 6.3 | Cryptic session line | Format string at `internal/llm/agent/context_usage.go:798` (`%d requests \| new %d \| cache read %d \| cache write %d \| thinking %d \| cost %s`). | Rewrite in plain words with units: "32 requests. Sent as new text: 23,480 tokens. Re-used from cache: not reported. Thinking: 0. Cost: covered by your plan." Add a one-line "what this means" hint. | Golden-text test. | P1 |
| 6.4 | Unexplained Details lists (System prompt, MCP tools, Hook messages, Tool results) | Drill-down shows `n. name ~tok` with no heading text (`dialog/context_usage.go:193-205`). | Add a one-sentence explanation per category (what it is, who controls it, how to shrink it) from a category table; add "largest first" ordering note and a "tokens ≈ 4 chars" hint. | Test: every category id has an explanation. | P1 |
| 6.5 | Colour grid unreadable and unlabelled | `renderUsageGrid` is 50 cells, 1 row (`context_usage.go:164`); no legend although `swatch`/`ColorKey` exist per category. | Make it 2-3 rows tall, scale to width, add a legend line (■ colour = category) and "each cell = 2%". ASCII fallback keeps `#`/`.`. | Render test incl. ASCII mode and 80 cols. | P2 |

### 7 Localisation and `/find` (Fieldkit)

Details in the Fieldkit section below; the Gorilla side is `internal/tui/find.go` and `internal/fieldkit/find.go`.

### 9/10 Process

- Roadmap requested: this file. Haiku-only reading was used for the two big artifacts.
- Font: owner decision (2026-12-09, in chat): the 20-point test binary already exists (`C:\Users\gorilla1\Desktop\qwen.4 trial\gorilla-opencode-new.exe`, built by Qwen) and works; the next try is **22** for readability. This supersedes parked idea I-53 (keep 18). See F1.

## Extra problems found during the audit

| # | Finding | Evidence | Fix | Pri |
|---|---|---|---|---|
| X1 | Model killed its own host process | Bug report 04:22 `Stop-Process -Id 44812 -Force` | See 1.6 | P0 |
| X2 | Hand-replacing the installed binary bypassed the release path; the new build is 78.6 MB vs the installed 216.9 MB (different flags) and "functionally equivalent" was never verified | Bug report, `master.plan.md` step 2 | Never replace the installed exe from a session; use `fieldkit emerge` + installer; verify with `--version` | P1 |
| X3 | Wrong-path `go test` attempts waste turns at 5-10 tok/s | Bug report | See 1.5 | P1 |
| X4 | Bug report title/body mismatch ("User sends hostile greeting") and the report has no compaction/cache/disconnect data | Haiku summary | Make `BUG-*.md` export include the last 5 provider errors, timeouts and the compaction status | P2 |
| X5 | Request timeout is by link profile, not by model location; any local model with long prompts hits it | `connprofile.go:169` | Part of 1.1 | P0 |
| X6 | Local prompt processing at 25 tok/s with a ~4K-token tool array + 80 messages: every turn re-reads ~5K tokens, even with `cache_prompt` | LM Studio log | 1.2, 2.2 | P0 |
| X7 | Default fallback persona `"You are a helpful assistant"` | `prompt.go:45` | 2.1 | P2 |
| X8 | Dirty working tree contains owner-held font change and state files | `git status` | Owner decision on I-53 | P2 |

## Fieldkit items (repo `C:\Users\gorilla1\Documents\Scripts\Fieldkit`, paths relative to it)

| # | Problem | Root cause (evidence) | Fix | Test | Pri |
|---|---|---|---|---|---|
| 7.1 | `/find` starts in Romanian | Not hardcoded. Order in `fieldkit/desk/finder.py:34-50`: `FIELDKIT_LANG` → `~/Fieldkit/find-language` (absent on this machine, checked) → Windows UI language via `GetUserDefaultUILanguage` → `LC_ALL/LANG` → `en`. So Romanian on the owner's machine comes from the Windows UI language/env, and a non-Romanian user on a Romanian-locale PC also gets it. The title and prompts were Romanian while the language row said "Română". Gorilla passes no language (`internal/tui/find.go:22-27,46-52`). **Not reproduced for a non-Romanian user; verify the owner's env first.** | Gorilla must pass its own UI language (or `en`) to `fieldkit find` via `FIELDKIT_LANG`; Gorilla default `en`; the first screen offers "Language / Limba" in plain English. Persist the choice. | Test: no env → English; env `ro` → Romanian; Gorilla launch sets `FIELDKIT_LANG`. | P0 |
| 7.2 | Mixed labels in the language menu | Menu names come from each file's `name:` (`fieldkit/desk/find_languages/*.yaml`, endonyms by design, e.g. `an.yaml:3`) — that is why it prints Aragonés/Asturianu. `back:`/`leave:` are missing in at least `an.yaml` (grep: 0 keys; there is no `en.yaml` in the folder) so the menu falls back to Romanian "Înapoi/Ieșire". | Add `en.yaml` (or embed English as the base) and require `back/leave/...` keys in all 16 files with a completeness test; for the language menu, show the English name first (`Aragonese`) with the endonym in brackets when the active language is not that one, as the owner asked. | Test: every language file has every key; menu in `en` never contains a non-English navigation word. | P0 |
| 7.3 | Weak natural-language matching | `rust/fieldkit-find/src/lib.rs`: `offer()` (614-637) returns a record only if a non-stopword token appears in its name/alias and that token names at most `RARE=24` records (28-32). "vreau sa vad cum functioneaza": no token appears in any alias ⇒ nothing. "cum se foloseste" matched "Calculatorul merge greu" through the typo-correction path (`search()` 573-725, `correction` at 714) — a false positive (inference from code, not run). `LITTLE_WORDS` (stopwords) not located; likely missing Romanian/other-language verbs ("cum", "se", "vreau", "vad"). | Add per-language stopwords and intent aliases ("how does it work/cum funcționează/cum se folosește" → "read how to use"), restrict the typo correction to a similarity floor, show "closest: …" with a score, add a "show me everything" fallback. Add a golden query file per language. | Golden-query test set (the owner's two queries are the first cases). | P1 |
| 3.2 | Economy mode with Haiku readers | **Implemented as a gate, not as a setting.** `fieldkit/lifecycle/sessionmode.py`: mode table lines 5-41; `CHEAP_SEARCH` (line 46) maps explore → haiku, research → flash_lite; `spawn_refusal()` (189-236) refuses an Explore spawn unless its model contains "haiku" (192-197), counts searches against `ECONOMY_SEARCHES` (218-226) and limits concurrency (213-216). It does **not** set the sub-agent model or effort — the caller must pass them, so a session that spawns without a model is refused rather than corrected. The one-at-a-time limit explains why this session had to run the three Haiku readers serially. Hook wiring: `fieldkit/autopilot/toolrouter.py:966-984`. | Make the router rewrite the call (inject `model=haiku`, `effort=low`) instead of refusing; expose the effort level as a mode field; document "economy = single agent, readers on the cheapest model, one at a time". Allow 2-3 concurrent read-only readers (they are cheap) behind a setting. | Router test: Explore without model is accepted with `haiku` injected; Research without model → flash_lite. | P1 |
| 2.4 | Irrelevant Fieldkit suggestions to the model | `internal/fieldkit/find.go` (`Find()`~150, `Hint()`~160-215): per message, at most 3 hits (`lib.rs:28`), summaries capped at 240 chars (`find.go:66-69`), empty when nothing matches, so this path is relevant-only and small (~150-1,500 chars). The big, irrelevant blocks are different: the Fieldkit **hook** `additionalContext` (the `FK FIND ... / FK ALL COMMANDS ...` primer seen on every prompt in the owner's Claude Code sessions, produced in `fieldkit/autopilot/toolrouter.py` / `room.py:766`; the literal source line was not located) and the `fieldkit_describe`/`fieldkit_run` tool descriptions on the wire (part of the 16 KB tools array, 2.2). | Move the static primer out of per-prompt context into `tool_search`/`fieldkit_describe` results; inject only the top-k relevant hits (k ≤ 3) with a hard char budget and a relevance floor; log what was injected and its size per request; test with the owner's real prompts. | Budget test per request: hook context ≤ N chars; relevance test on a prompt set. | P1 |

## Slash-command audit (4.1, 4.3, 4.5): all 43 registered commands

Source: `internal/commands/registry.go` (43 `Name:` entries) and the dispatch `switch` in `internal/tui/tui.go` (about 80 command words with aliases). Busy gate: `controlCommands` + `isLiveCommand` in `internal/tui/components/chat/editor.go:488-566`. **The class column is read from names, registry text and the editor comments; behaviour was NOT run. Each row needs a CI test that dispatches it while a turn is running.**

Owner's requirement (task list section 4 and the "Use economy mode..." text): every command in `/help` must be usable while the agent works; steering must reach the model directly, not sit in a queue. The old rule ("criterion is the command's consequence", `editor.go:488-521`) was written to protect against provider swaps mid-stream; it is kept as the **mechanism** but must not decide **availability**: no command may answer "Agent is working... please wait". A command either runs now, or is accepted and runs at a safe point with a visible "will run after this step" line.

| Class | Commands | Busy behaviour today | Required behaviour |
|---|---|---|---|
| A. Read-only or display (nothing sent to the model) | help, commands, context/loadout/tokens, tasks/agents/kill, usage, expand, fullview, copy, export, sessions, peers, sitrep, settings (view), prompts (view), hooks (view), arsenal, helpers, work (view) | help, commands, context, tasks, agents, kill, tokens, loadout already allowed; the rest REFUSED | Run now. |
| B. Change a setting that applies later | settings (edit), mode, work (set), plain, yolo, plan, add-dir, reset, prompts (edit), editor | yolo, plan, add-dir allowed; the rest REFUSED | Run now; apply at the next request (the `pendingRebuild` pattern already used for `/context`). |
| C. Replace the provider, model or session | model, connect, providers/switch, login, logout, connection, resume/continue/handoff, cd, update, purge, compact/summarize, init, clear/new | clear allowed; the rest REFUSED | Accept and queue with a banner "runs when the turn ends", plus `/stop` (or the "steer now" key) to end the turn first; `/clear` keeps its current mid-turn cancel. Pickers that take over the terminal (`tea.Exec`) must wait for the turn to end or the stream must be paused, not refused silently. |
| D. Start model-visible work | research, osint, review/audit, port/patch, find (runs the Fieldkit menu), message | REFUSED | `/find` and `message` run now in a dialog (no model call); `research`, `osint`, `review`, `port` start a helper and obey the helper leash (economy: refused with the real reason from `agent-tool.go:144`, not "busy"). |
| E. Steering | plain text typed while busy | queued until the next tool boundary (`editor.go:604-611`); arrived after 33 min in the trial | Direct injection: "steer now" key and Enter-while-busy both interrupt at the next stream chunk (see 4.2); the queue stays only as a fallback and shows its age ("queued 4 min ago"). |

Also from the owner's text and screenshots:
- The warning text itself is wrong (`editor.go:612`): it names 6 commands but 10 already work (help, commands, tasks, agents, kill, context, loadout, tokens, yolo, plan, add-dir, clear). Generate it from the table above; once class A and B run, delete the warning.
- `/help` must be generated from the registry so a new command cannot be missing (43 registered; the owner reports capabilities that `/help` does not show). Parity test: registry = help = `docs/COMMANDS.md`.
- `/clear`: popup stays and the prompt and status bar are redrawn up to three times (screenshot); in scrollback mode only the visible screen is cleared (`tui.go:2036-2039`). Needs a PTY golden test: after `/clear` the screen holds one prompt, one status bar, no old text.
- Each command gets four tests: runs while idle; runs (or visibly defers) while busy; appears in `/help`; documented in `docs/COMMANDS.md`.
- Priority: P0 for classes A and B and for steering (E); P1 for C and D.

## Open questions for the owner

1. Please attach the original screenshots (the `/clear` bar duplication, the `/context` Details pages, the disconnect). Without them 5.1 and 5.4 are hypotheses.
2. Windows display language and env (`FIELDKIT_LANG`, `LANG`) on the machine where `/find` showed Romanian: is it Romanian there?
3. Font size: decided by the owner, 22 (see F1).
4. Local model context size and the model's loaded `n_ctx` (not printed in the LM Studio log) so 1.1 can size the summary chunks.

## Suggested order

1. **P0 batch A (stability)**: 1.1/X5 timeout for on-machine models, 1.4 visible timeout error, 1.6/X1 refuse killing own host, 4.2 steer-now.
2. **P0 batch B (cost)**: 2.2/2.3 tool budget and tool_search regression bound, 3.1 honest `/work` plus real economy levers, 1.2 prefix stability probe.
3. **P0/P1 batch C (/find)**: 7.1 language env, 7.2 key completeness, then 7.3 matching.
4. **P1 batch D (TUI)**: 4.1/4.3/4.5 command table, 5.x layout, 6.x `/context` explanations and legend.
5. **P2**: 2.6 discoverability offers, bold cleanup, bug-report export.

All fixes go to source with a test, merge by PR on green CI, and ship in the next public release (`fieldkit ship push --auto`).
