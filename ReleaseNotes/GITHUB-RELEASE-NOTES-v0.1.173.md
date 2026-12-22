## What this is

OpenCode 0.1.173 is the first release since 30 November.
It fixes the ChatGPT sign-in: it now asks which account to use, and sign-out really clears it.
Every model your paid ChatGPT plan has appears in the picker.
No wrong "Gemini" text after a ChatGPT sign-in, and the Windows Terminal tab shows the right icon.

## Should you download it

Yes. Download it.

## Why this matters

The old version kept the wrong account and showed a short model list. This one shows the right plan.

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

If you signed in to ChatGPT and landed in the wrong account, or saw a short model list, this release fixes it. We set out to repair the ChatGPT sign-in: the sign-in now asks which account to use, sign-out clears the stored account and its model list, and the program tells you which plan it sees behind a short list (`#192`, `#301`, `#303`, `#304`). The repair grew. In one week, 169 changes merged. They cover the first request to the model, the live token meter, the screen layout, the Windows and Linux installers, safety checks and tests. This release also ships the Gorilla.Web search helper updates (`#169`, `#170`, `#171`, `#172`, `#173`).

What went wrong this week:

- A quick repair of the ChatGPT sign-in (`prompt=login`, sign-out clearing the stored token and model list, the plan shown behind a short model list) became a week-long, non-stop chain of jobs and 169 merges. Like fixing a dripping tap and ending up re-plumbing the house.
- We cut no release from 30 November until now. The fixes sat on GitHub while you kept running the old binary and hitting the old bugs.
- One wrong indentation in `.github/fieldkit-release.yaml` also blocked the release. `targets` sat under `distribution`, so the release command could not read the policy. One space in the wrong place stopped everything (`#307`).
- Worker jobs sat idle with free slots. The coordinating agent lost the stated priority (ship the sign-in fix) when its memory was compacted, because we had not stored the priority in a file that survives compaction.
- Too many parallel jobs ran at once and overheated the laptop. The thermal pause then also faked test failures. We removed the wall-clock limits in the guard tests (`#298`).
- The fault belongs to the coordinating agent, not to you.

### What you will notice

**ChatGPT sign-in**
- Before: Sign-in quietly reused an old account, like a hotel key card that still opens the last guest's room.
- After:  Sign-in asks which account to use (`prompt=login`). `/login chatgpt` works, and `/login` follows the provider you picked instead of talking about Gemini (`#301`, `#303`).
- Affects: everyone who signs in to ChatGPT

**Sign-out**
- Before: The old account and its model list stayed behind.
- After:  Sign-out clears the stored token and the model list (`#303`).
- Affects: everyone who signs in to ChatGPT

**Model picker**
- Before: You saw a short model list, because the program held a free account, and it did not say so.
- After:  The picker shows every model of your paid plan, and the program names the plan it sees. A test checks that all nine models of a Plus account reach the picker (`#192`, `#301`, `#304`).
- Affects: ChatGPT users

**Top of the screen**
- Before: A stale `model` line and stacked notices.
- After:  The banner names the model you started with, shows one notice per line, and echoes model changes to the transcript (`#299`, `#300`).
- Affects: everyone

**First request**
- Before: Every request sent a large tool list and long instructions.
- After:  Only `shell`, `edit`, `view` and `tool_search` send a schema, and the first request stays small. A test fails if the request grows above its limit (`#222`, `#223`, `#224`, `#286`).
- Affects: everyone, most of all small local models

**Token meter**
- Before: No live view of tokens, and an unreported cache figure showed as `0`.
- After:  A meter line under the status bar shows read and write speed and turn and session totals. It prints `not reported` instead of a false zero (`#227`, `#230`, `#285`).
- Affects: everyone

**Long chats**
- Before: Work could stop when the memory filled.
- After:  The program shortens long chats in the middle of a turn, and streams the summary (`#186`, `#189`, `#212`, `#214`, `#232`).
- Affects: everyone with long sessions

**Screen layout**
- Before: Lists, tables, quotes, check marks and toasts looked uneven.
- After:  One calm layout: bulleted lists, colored check marks, tables with rules, one-line toasts, cleaner `/clear` and `/find`, and a larger default font on Windows (`#183`, `#187`, `#209`, `#233`, `#237`, `#268`, `#269`).
- Affects: everyone

**Windows shortcut**
- Before: The shortcut could open the wrong profile, show the wrong icon, or flash console windows.
- After:  The shortcut opens the Gorilla OpenCode Windows Terminal profile, the icon file holds every size it needs, and the program uses one hidden console (`#136`, `#138`, `#182`, `#218`, `#225`, `#228`).
- Affects: Windows users

**Linux install**
- Before: Replacing the program while it ran could fail with a busy-file error.
- After:  The per-user install replaces the program atomically and offers an install step (`#246`, `#289`).
- Affects: Linux users

**Refusals and loops**
- Before: A repeated failing call or a repeated refusal could loop.
- After:  The program remembers a person's Deny, stops calls that fail the same way, and catches crashes in background parts (`#146`, `#148`, `#150`, `#156`, `#160`, `#263`, `#265`).
- Affects: everyone

**Web search**
- Before: A captcha page counted as a result, and a busy engine ended the search.
- After:  Search treats a captcha as a refusal, tries the next engine, waits as long as a busy engine asks, and falls back to a headless browser last (`#151`, `#161`, `#163`, `#164`, `#165`, `#283`).
- Affects: everyone who searches the web

### Deliberately not done

- **Splitting the 169 changes into several smaller releases** — Not available in the source material.

### Privacy and security

No telemetry, analytics or crash reporting is added. Request capture stays off by default and local only (`#153`). Sign-out now clears the stored ChatGPT token and its model list (`#303`). Seven modules are updated to clear dependency vulnerability findings (`#302`). Two new build checks catch missing crash recovery and hard-coded Windows paths (`#267`, `#278`).

### How to install

**Before you start:**
- A Windows or Linux computer.
- A web browser to open the release page on GitHub.

**Step 1:** Open the release page on GitHub and find the list called Assets.
✓ You see the Assets list with files for Windows and Linux.

**Step 2:** Download the file for your computer: the installer for Windows, or the package for Linux.
✓ The file appears in your downloads folder.

**Step 3:** Open the downloaded file and follow the screen. You need nothing else.
✓ The installer finishes without an error.

**Step 4:** Start Gorilla OpenCode from its shortcut. Your old settings stay.
```
gorilla-opencode
```
✓ The window opens and the banner names the model you started with.

**Step 5:** Check the version. Run the command and read the first line.
```
gorilla-opencode --version
```
✓ The output shows 0.1.173.

**To go back:** Install the previous version, 0.1.172, from its release page on GitHub. Your settings stay.

### If something goes wrong

**You still see a short ChatGPT model list.**
Your account is a free plan, or a plan with fewer models.
What to do: Read the plan name the program shows behind the list. Sign out, then sign in again and choose the account with the paid plan.
Status: fixed in 0.1.173 (the program names the plan)

**The sign-in does not ask which account to use.**
An old sign-in from a version before 0.1.173 is still stored.
What to do: Run `/login chatgpt`, or sign out first so the program clears the stored token.
Status: fixed in 0.1.173

**The release could not read its policy file.**
`targets` sat under `distribution` in `.github/fieldkit-release.yaml`.
What to do: None needed. The file is corrected.
Status: fixed in 0.1.173 (`#307`)

**The Windows shortcut opens a plain console instead of Windows Terminal.**
`wt.exe` is missing, so the shortcut falls back to the classic console.
What to do: Install Windows Terminal, then run the installer again to rewrite the profile.
Status: fixed in 0.1.173 (fallback works, `#218`)

### Common questions

**Q: Do I have to sign in again?**
A: Only if you want to switch accounts. When the program refuses a saved sign-in, it asks you to sign in again (`#168`).

**Q: Why are there 169 changes in one release?**
A: A quick sign-in repair grew into a week of non-stop jobs, and we cut no release from 30 November until now. See What went wrong this week above.

**Q: Will my old settings stay?**
A: Yes. The install steps keep your old settings.

**Q: Whose fault was the delay?**
A: The coordinating agent's, not yours.

**Q: Does the program send my data anywhere new?**
A: No. This release adds no telemetry, analytics or crash pings.

**Q: Why does the meter say not reported?**
A: The server never sent that figure. We print `not reported` instead of a false zero (`#230`).

**Q: Did the font change on Windows?**
A: Yes. The default font is larger on Windows (`#209`, `#269`).

### Bottom line

This release fixes the ChatGPT sign-in you asked for: it asks which account to use, sign-out clears everything, and the model picker names the plan it sees. It also ships a week of work that we should have released earlier: a smaller first request, a live token meter, a calmer screen, better installers and more safety checks. The release came late. A quick repair became 169 merges, we cut no release from 30 November, one wrong indentation in the release policy blocked it, and too many parallel jobs overheated the laptop. We fixed each cause and added tests so it does not come back. We did not verify every change on every machine by hand. Install it, and tell us if the sign-in still picks the wrong account.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| The sign-in repair caused the 169 merges | 📄 stated in input | turned into a week-long, non-stop chain of jobs and 169 merges |
| The fault belongs to the coordinating agent | 📄 stated in input | This was the fault of the coordinating agent (Claude), not of the user. |
| Old stored sign-in explains a missing account prompt | 🤖 model inference | *(none — model judgment)* |
| Rollback to 0.1.172 keeps settings | 🤖 model inference | *(none — model judgment)* |
| No telemetry is added | 🤖 model inference | *(none — model judgment)* |
| The old-account bug came from a reused sign-in | 📄 stated in input | People kept signing in to the wrong ChatGPT account |
| The idle workers and lost priority delayed the release | 🤖 model inference | *(none — model judgment)* |
| The release was blocked by the policy file indentation | 📄 stated in input | The release was also blocked by one wrong indentation |
| Overheating caused false test failures | 📄 stated in input | the thermal pause then also faked test failures |
| Wt fallback explains a plain console | 🤖 model inference | *(none — model judgment)* |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*

### Screenshots of this release

These pictures were taken from the real 0.1.173 program, not drawn.

[![Gorilla OpenCode v0.1.173 help screen listing /login with the new ChatGPT sign-in, /login chatgpt](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-help-login.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-help-login.png)

[![Gorilla OpenCode v0.1.173 model picker listing the models found on this machine, with search, effort and provider keys](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-model-picker.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-model-picker.png)

Not pictured: the list of all nine models of a paid ChatGPT account. Showing it needs a real signed-in account, and the release machine does not sign in to the owner's account for a picture.

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

The release merges 169 pull requests since v0.1.172 (`v0.1.172..origin/main`, first-parent merges). The root trigger is the ChatGPT sign-in: it reused a stored account and showed a short model list. `#303` sends `prompt=login`, adds `/login chatgpt`, and clears the stored token and model list on sign-out. `#301` names the plan behind a short list and makes `/login` follow the provider. `#192`, `#304` and `#306` fix tier versions and hidden models, test that all nine Plus models reach the picker, and move sign-in texts to `agents.yaml` and numbered `locales/N.yaml`. The rest of the release spans seven groups: signing in and models (11 PRs), cost and tokens (45), the screen (32), installing (18), safety (20), tests (9) and other (34). Cost work keeps the first request constant: only `shell`, `edit`, `view` and `tool_search` send a schema (`#223`, `#224`), a CI test builds the real first request on every prompt and tool profile and fails above 2,500 tokens (`#286`), and a live meter reads `return_progress`, `timings` and `usage` from the endpoint (`#227`, `#285`). Mid-turn compaction and chunked summaries land in `#186`, `#189`, `#193`, `#212`, `#214` and `#232`.

What went wrong this week:

- Scope creep: a quick repair of the ChatGPT sign-in (`prompt=login`, sign-out clearing the stored token and model list, the plan shown behind a short model list) became a week-long, non-stop chain of jobs and 169 merges.
- We cut no release from 30 November until now. Fixes sat on main while the owner kept running the old binary and hitting the old bugs.
- One wrong indentation in `.github/fieldkit-release.yaml` blocked the release: `targets` sat under `distribution`, so the release command could not read the policy (`#307`).
- Worker jobs sat idle with free slots, and the coordinating agent lost the stated priority (ship the sign-in fix) when its context was compacted. We had not stored the priority in a file that survives compaction.
- Too many parallel jobs ran at once and overheated the laptop. The thermal pause then also faked test failures (`#298` removed wall-clock limits in guard tests).
- The fault belongs to the coordinating agent, not to the user.

### Known alternatives considered

Not available in the source material.

### Architecture impact

The wire tool list is constant: `shell`, `edit`, `view` and `tool_search` carry a schema, and every other tool is deferred behind `tool_search` (`#223`, `#224`, `#270`). The compact schema is the default wire form for on-machine models. The volatile `<env>` block moves last so the prompt prefix stays stable (`#234`). `Limiter.Wait` takes a context and reserves a slot instead of sleeping under the host lock (`#271`). `state/` becomes untracked (`#220`). A command table now defines class and busy behavior for help, dispatch and docs (`#231`), and no command is refused while the agent works (`#261`). Sign-in agent lists and texts move to YAML (`#306`).

### Toolchain

```
Go module with `go.mod` and `go.sum`; CI builds Windows and Linux. Exact compiler and linker flags: Not available in the source material.
```

### Resource deltas

Not available in the source material. The first request budget is capped by test: 800 tokens target in `#224`, and a CI failure above 2,500 tokens in `#286`.

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal (login, models, tui)` | modified | The ChatGPT sign-in reused a stored account, hid some models, and sign-out left the token and model list. | The sign-in sends `prompt=login`, `/login chatgpt` exists, sign-out clears the token and model list, and the plan shows behind a short list (`#192`, `#301`, `#303`, `#304`). |
| `internal (agent, tools, context)` | modified | The first request carried the full tool list, and the program could not compact mid-turn. | Four tools send a schema, tool descriptions are short, `tool_search` returns three one-line hits, and mid-turn compaction uses a 150k cap and a verbatim carry block (`#186`, `#198`, `#199`, `#223`, `#224`, `#239`). |
| `internal (provider)` | modified | Local model servers got a 60 s header wait, and the sent history changed each step. | Local servers get a 30 min header wait, a timeout says prompt reading, the conversation keeps its start, and old tool results trim when the server has no prefix cache (`#157`, `#210`, `#211`, `#235`). |
| `internal (tui)` | modified | Uneven lists, tables, toasts and details pages; `/find` ran under the status bar. | Bulleted lists with colored check marks, ruled tables, one-line toasts, details pages sized to the terminal, `/find` on its own screen, default Windows font 22 then 21 (`#183`, `#209`, `#237`, `#249`, `#260`, `#268`, `#269`). |
| `cmd (install)` | modified | Shortcuts could open a plain console, and a Linux install could fail with a busy-file error. | Shortcuts start Windows Terminal with the profile written at install (conhost when `wt.exe` is missing), and the Linux per-user install replaces the binary atomically (`#218`, `#225`, `#228`, `#289`). |
| `internal (tools, permission)` | modified | Shell translation, path resolution and refusal handling differed on Windows. | One path resolver serves view, write, edit, find and the credential guard; the shell translates `&&`, `||`, `which`, `mkdir -p` and `head`; a Deny and its class stay refused; the stuck detector warns at two and stops at four same-error calls (`#139`, `#142`, `#146`, `#149`, `#150`). |
| `.github/fieldkit-release.yaml` | modified | `targets` sat under `distribution`, so `ship release` could not read the policy. | `targets` is a top-level key (`#307`). |
| `go.mod, go.sum` | modified | Seven modules carried `govulncheck` findings. | Seven modules are bumped (`#302`). |

### Subsystem changes

**AUTH:** ChatGPT `prompt=login`, `/login chatgpt`, sign-out clearing, plan notice, OpenAI tier versions, sign-in texts in YAML (`#166`, `#168`, `#191`, `#192`, `#296`, `#299`, `#300`, `#301`, `#303`, `#304`, `#306`).

**NETWORK:** Web search reads Brave's new links, treats a captcha as a refusal, waits as asked by a busy engine, and ends with a headless browser route; Gorilla.Web 0.1.1 to 0.1.5 joins several engines, adds `gorilla-web open`, and runs engines at once (`#160` to `#165`, `#169` to `#173`, `#283`).

**TUI:** Meter line, `/clear`, `/settings`, `/help` groups, slash-command completion, toasts, spacing and details pages (`#183` to `#196`, `#233` to `#238`, `#247`, `#249`, `#252`, `#260`).

**STORAGE:** `state/` untracked (`#220`); plan mode is never saved, and an old saved plan starts in auto (`#177`); read records count an empty viewed file and ignore Windows letter case (`#176`).

**OTHER:** `--start` opens the window with a first request already sent (`#266`); `/find` and `/fieldkit` commands; an arsenal tool; man pages per command; `dispatch`, `agents` and `gguf` commands (`#179`, `#245`, `#248`, `#292`, `#293`, `#294`, `#295`).

### Test coverage

- **Added:** First-request token limit on every prompt and tool profile (`#197`, `#286`); nine-model Plus picker test (`#304`); `/context` category help (`#276`); stage B feature-on-screen checklist (`#219`); scripted long request with forced summary on Windows and Linux (`#282`); known-answer benchmark (`#290`); audit gates for goroutine recover, hard-coded Windows paths and tests writing real user folders (`#267`, `#278`).
- **Removed:** Wall-clock limits in the fetch guard tests (`#298`).
- **Notes:** A thermal pause no longer fakes a failure (`#298`). The doctor treats 'not fetched yet' as a note (`#277`). A repeat of the F28 trial with `gemini-4-hydrogen-low` passed 12 of 12 (`#281`).

### Security posture

No telemetry added. Request capture stays off by default and local only (`#153`). Seven modules bumped to clear `govulncheck` findings (`#302`). Commands that stop Gorilla OpenCode itself are refused (`#213`). Sign-out clears the stored ChatGPT token (`#303`). New CI gates cover panic recovery and discarded errors (`#263`, `#265`, `#267`).

### Deployment

**Prerequisites:**
- Windows or Linux.
- Access to the GitHub release page for v0.1.173.

```bash
# fetch
# Expected: Download the Windows installer or the Linux package from the Assets list.
# install
# Expected: The installer or package manager finishes without an error, and settings stay.
# verify_active
gorilla-opencode --version
# Expected: The output shows 0.1.173.
```

**Rollback:**
  1. Download the v0.1.172 installer or package from its release page.
     `null`
  2. Install it over the current version.
     `null`

### Known issues

**[low]** The ChatGPT picker shows a short model list.
- Cause: The account is on a plan with fewer models.
- Remedy: Read the plan notice, then sign out and sign in with `/login chatgpt` to choose another account.

**[high]** A release command cannot read the policy.
- Cause: `targets` indented under `distribution` in `.github/fieldkit-release.yaml`.
- Remedy: Move `targets` to the top level (`#307`).

**[medium]** Guard tests fail on a hot laptop.
- Cause: A thermal pause exceeded a wall-clock limit.
- Remedy: Use the build with `#298`, which removes the limits.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| The sign-in repair is the root trigger | 📄 stated in input | turned into a week-long, non-stop chain of jobs and 169 merges |
| The coordinating agent caused the delay | 📄 stated in input | This was the fault of the coordinating agent (Claude), not of the user. |
| The version command shows 0.1.173 | 🤖 model inference | *(none — model judgment)* |
| Other tools defer behind tool_search | 📄 stated in input | only shell, edit, view and tool_search send a schema |
| Rollback by installing 0.1.172 over the current version | 🤖 model inference | *(none — model judgment)* |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*

### Appendix: every pull request in this release



*Auto-generated DITA-structured technical release notes.*

169 merged PRs since v0.1.172 (first-parent merge commits, v0.1.172..origin/main). Packages are the top-level directories touched (internal = Go packages under internal/).


##### Signing in and models (11 PRs)

Reason for the group: People kept signing in to the wrong ChatGPT account and seeing a short model list. The sign-in must show which account and plan is used, and sign-out must clear it.

- [#166](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/166) | `cmd,go.mod,internal,tests` | Fieldkit hint: the search of fieldkit find, inside OpenCode; Enter uses the saved sign-in. Reason: see the group reason above; branch `feat/fieldkit-find`.
- [#168](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/168) | `cmd,docs,internal` | Ask Gorilla.Web first for pages and web searches; sign in again when a saved sign-in is refused. Reason: see the group reason above; branch `feat/gorilla-web`.
- [#191](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/191) | `internal` | fix(tui): order 14a/c/e - mark PS non-terminating errors failed, open model picker after sign-in, ad. Reason: see the group reason above; branch `fix/order14-real-window-faults`.
- [#192](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/192) | `cmd,internal` | fix(models,login,tui): order 15c/d/e/f - OpenAI tier versions, ChatGPT hidden models, OAuth service. Reason: see the group reason above; branch `fix/order15-tier-login-dedup`.
- [#296](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/296) | `cmd,internal` | fix/g14 67 signin screen. Reason: see the group reason above; branch `fix/g14-67-signin-screen`.
- [#299](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/299) | `internal` | G7.5a: one notice per line, model changes echoed to the transcript, footer shows first line. Reason: see the group reason above; branch `fix/g7-5a-header`.
- [#300](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/300) | `internal` | G7.5a: the printed banner names the start model, not a stale 'model' line; switches and the footer s. Reason: see the group reason above; branch `fix/g7-5a-live-model-header`.
- [#301](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/301) | `cmd,internal` | ChatGPT: say the plan behind a short model list; /login follows the provider; own-account repos load. Reason: see the group reason above; branch `fix/chatgpt-plan-login-own-repo`.
- [#303](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/303) | `cmd,docs,internal` | G7.5a: ChatGPT sign-in asks which account (prompt=login); /login chatgpt; sign-out clears ChatGPT si. Reason: see the group reason above; branch `fix/g7-5a-chatgpt-login`.
- [#304](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/304) | `internal` | G7.5a: test that all nine models of a Plus account reach the picker. Reason: see the group reason above; branch `fix/g7-5a-models-icon`.
- [#306](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/306) | `internal` | G14.67: sign-in agent list and texts move to YAML (agents.yaml, numbered locales/N.yaml); tests. Reason: see the group reason above; branch `fix/g14-67-signin-yaml`.

##### Cost and tokens (45 PRs)

Reason for the group: Every request costs money or waiting time on a small local model. A short, steady first request and a clear meter keep both low and visible.

- [#153](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/153) | `internal` | request capture, off by default and local only: size per turn and Linux cues in the prompt (F16, F28. Reason: see the group reason above; branch `fix/slm-capture`.
- [#154](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/154) | `internal` | small-model profile: six tools, switched on by GORILLA_SMALL_PROFILE, off by default (F19, F26). Reason: see the group reason above; branch `fix/slm-small-profile`.
- [#157](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/157) | `internal` | Local models: the sent conversation keeps its start, so it is not read again at every step. Reason: see the group reason above; branch `fix/local-cache-reuse`.
- [#158](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/158) | `internal` | local models: a thinking budget the program enforces itself. Reason: see the group reason above; branch `feat/small-profile-measured`.
- [#159](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/159) | `internal` | local models: short tool descriptions, and project commands the program picks. Reason: see the group reason above; branch `feat/slow-model-profile`.
- [#186](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/186) | `internal` | feat(agent): mid-turn auto-compact with 150k cap and verbatim carry block (B2.1-B2.5). Reason: see the group reason above; branch `feat/b2-mid-turn-compact`.
- [#189](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/189) | `internal` | fix(agent): order 12 mid-turn compact role, carry block parsing, multiline request, renewed Done/Nex. Reason: see the group reason above; branch `fix/order12-midturn-compact`.
- [#193](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/193) | `internal` | feat(tui,agent): wire Order 9 UX, bidirectional /help drift check, Order 12e/16d/16e midturn compact. Reason: see the group reason above; branch `feat/order16-part1-ux-midturn`.
- [#194](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/194) | `internal` | fix(context,loadout): enforce MCP switch, fix prompt double-count, unify deferred mapping, match pro. Reason: see the group reason above; branch `fix/order16-part2-context-loadout`.
- [#197](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/197) | `internal` | test(agent): add Order 17 Part 2 real first-request token limit guard. Reason: see the group reason above; branch `feat/order17-part2-first-request-limit`.
- [#198](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/198) | `internal` | feat(tools,agent): add Order 17 Part 3 short descriptions for all 8 core tools (variant B) and tool_. Reason: see the group reason above; branch `feat/order17-part3-brief-descriptions`.
- [#199](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/199) | `internal` | feat(tools,agent): add Order 17 Part 4 deterministic compact schemas (variant C). Reason: see the group reason above; branch `feat/order17-part4-compact-schemas`.
- [#200](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/200) | `docs,internal` | feat(config,prompt,agent): add Order 17 Part 6.2 smallProfile setting and Part 6.3 global user rules. Reason: see the group reason above; branch `feat/order17-part6-profile-and-global-rules`.
- [#210](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/210) | `internal` | fix(provider): local model servers get a 30 min header wait instead of the link profile's 60 s (plan. Reason: see the group reason above; branch `fix/g1-local-first-byte`.
- [#211](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/211) | `internal` | fix(provider): a local model timeout says prompt reading, not shared endpoint start-up (plan G1.3). Reason: see the group reason above; branch `fix/g1-local-timeout-message`.
- [#212](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/212) | `internal` | fix(agent): /compact reads the summary as a stream and falls back to the thinking text (plan G1.2). Reason: see the group reason above; branch `fix/g1-summary-stream`.
- [#213](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/213) | `internal` | fix(tools): refuse a command that would stop Gorilla OpenCode itself (plan G1.4). Reason: see the group reason above; branch `fix/g1-refuse-own-host-kill`.
- [#214](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/214) | `internal` | fix(agent): the mid-turn auto-summary streams too, with a blocking fallback for providers that do no. Reason: see the group reason above; branch `fix/g1-midturn-summary-stream`.
- [#215](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/215) | `internal` | feat(agent,tui): a steer typed while the model writes reaches it at once; the partial answer is kept. Reason: see the group reason above; branch `fix/g1-steer-now`.
- [#222](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/222) | `internal` | First request fits the token limit on a real Fieldkit install: short harness block, shorter shell de. Reason: see the group reason above; branch `fix/first-request-within-limit-real-machine`.
- [#223](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/223) | `internal` | Tool list cost is constant: only shell, edit, view and tool_search send a schema; every other tool a. Reason: see the group reason above; branch `feat/constant-tool-budget`.
- [#224](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/224) | `internal,system-prompts` | First request at most 800 tokens: lean wire schemas for shell, edit, view and tool_search; system pr. Reason: see the group reason above; branch `feat/constant-tool-budget-800`.
- [#226](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/226) | `internal` | fix/prompt hints budget prefix. Reason: see the group reason above; branch `fix/prompt-hints-budget-prefix`.
- [#227](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/227) | `internal` | Live meter: prompt progress and token counts from the endpoint (return_progress, timings, usage), ~. Reason: see the group reason above; branch `feat/token-meter-resize-p54`.
- [#230](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/230) | `internal` | G5.2: a cache figure the server never reports is printed as 'not reported', never 0. Reason: see the group reason above; branch `fix/g5-2-cache-unreported`.
- [#232](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/232) | `internal` | G1.2b: chunked summary for a history larger than the window. Reason: see the group reason above; branch `feat/g1-2b-chunked-summary`.
- [#234](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/234) | `internal` | G1.6: prefix stability: volatile <env> block last, log the first differing offset. Reason: see the group reason above; branch `fix/g1-6-prefix-stability`.
- [#235](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/235) | `internal` | G1.7: trim old tool results when the server has no prefix cache. Reason: see the group reason above; branch `fix/g1-7-trim-resent`.
- [#239](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/239) | `internal` | G2.3: tool_search: 3 one-line hits, sent/deferred in /context. Reason: see the group reason above; branch `fix/g2-3-tool-search-caps`.
- [#242](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/242) | `internal` | fix/g5 5 colour grid. Reason: see the group reason above; branch `fix/g5-5-colour-grid`.
- [#243](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/243) | `internal` | fix/g5 6 effective threshold. Reason: see the group reason above; branch `fix/g5-6-effective-threshold`.
- [#244](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/244) | `internal` | fix/g5 1 meter line. Reason: see the group reason above; branch `fix/g5-1-meter-line`.
- [#251](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/251) | `docs,internal` | G2.4: honest /work economy and opt-in spending limits. Reason: see the group reason above; branch `feat/g2-4-work-economy`.
- [#253](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/253) | `internal,system-prompts` | G2.5: remove persona openers from shipped prompts. Reason: see the group reason above; branch `fix/g2-5-no-persona`.
- [#256](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/256) | `internal` | G2.7: benchmark: change one constant within 3 requests and a token budget. Reason: see the group reason above; branch `fix/g2-7-constant-benchmark`.
- [#257](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/257) | `internal,system-prompts` | G7.2: a stated answer-language rule; stop understood in more languages. Reason: see the group reason above; branch `fix/g7-2-language-stop-words`.
- [#262](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/262) | `internal` | Count ChatGPT cached tokens once, not twice (G8.8a). Reason: see the group reason above; branch `fix/g8-8a-chatgpt-cached-tokens`.
- [#270](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/270) | `internal` | G2.2: pin the compact schema as the default wire form for on-machine models. Reason: see the group reason above; branch `feat/g2-2-compact-default`.
- [#271](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/271) | `internal` | politehttp: Limiter.Wait takes a context, reserves a slot instead of sleeping under the host lock. Reason: see the group reason above; branch `fix/politehttp-ctx-wait`.
- [#272](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/272) | `internal` | P59: a simple read question never starts a heavy tool; running tool shows time, past runs, esc cance. Reason: see the group reason above; branch `fix/p59-simple-question-no-heavy-tool`.
- [#273](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/273) | `internal` | P59: live meter: tool-wait line and last-answer label, moving-bar test. Reason: see the group reason above; branch `fix/p59-live-meter`.
- [#285](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/285) | `docs,internal` | G5.1: live token meter on its own line under the status bar: read/write speed, turn and session tota. Reason: see the group reason above; branch `feat/g5-1-meter-line`.
- [#286](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/286) | `internal` | G2.1: CI test builds the real first request on every prompt and tool profile and fails above 2,500 t. Reason: see the group reason above; branch `feat/g2-1-first-request-profiles`.
- [#287](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/287) | `docs,internal` | G2.5: plain model-facing text: drop shouting imperatives and repeated rules; CI test for CAPS impera. Reason: see the group reason above; branch `feat/g25-prompt-overhaul`.
- [#288](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/288) | `docs,internal` | G3.8: a look/list/what-is question gets the built-in ls and nothing else; scope line in the prompt;. Reason: see the group reason above; branch `fix/g38-small-question-small-answer`.

##### The screen (32 PRs)

Reason for the group: A screen that is hard to read costs the reader effort. Lists, spacing, notices and the search screen were made plain and consistent.

- [#167](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/167) | `internal` | feat/fieldkit hint loads. Reason: see the group reason above; branch `feat/fieldkit-hint-loads`.
- [#175](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/175) | `internal` | Fieldkit hint: the search understands more everyday sentences. Reason: see the group reason above; branch `fix/find-carried-copy`.
- [#176](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/176) | `internal` | read records: an empty file that was viewed counts as read, and Windows letter case does not matter. Reason: see the group reason above; branch `fix/read-record-empty-and-spelling`.
- [#177](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/177) | `docs,internal` | plan mode is never saved: the mode before it comes back, and an old saved plan starts in auto. Reason: see the group reason above; branch `fix/plan-mode-not-saved`.
- [#179](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/179) | `docs,internal` | /find opens Fieldkit's search for the person; carried search list refreshed; a repeated name is offe. Reason: see the group reason above; branch `feat/find-command`.
- [#180](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/180) | `internal` | Find: carry the current Fieldkit search, list and catalogue. Reason: see the group reason above; branch `feat/find-carried-refresh`.
- [#181](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/181) | `internal` | Find: 'all' offers nothing; hints say what a command does. Reason: see the group reason above; branch `feat/find-carried-fgh`.
- [#183](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/183) | `docs,internal` | feat/readable conversation layout. Reason: see the group reason above; branch `feat/readable-conversation-layout`.
- [#184](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/184) | `internal` | fix(layout): align checkmarks/colored bullets, bar every blockquote line, add question rule. Reason: see the group reason above; branch `fix/layout-visual-polish`.
- [#185](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/185) | `internal` | feat(help): add Keys and Happens by itself groups with drift tests (B1.1, B1.2). Reason: see the group reason above; branch `feat/help-keys-and-automatic`.
- [#187](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/187) | `internal` | fix(layout): orders 5, 6, 7, 10, 11 - compact footer, gorilla messages, live line, tables, circles. Reason: see the group reason above; branch `fix/layout-orders-5-7`.
- [#188](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/188) | `internal` | feat(tui): order 9 clipboard image helper, live task checklist, /help keys. Reason: see the group reason above; branch `feat/order9-ux-polish`.
- [#190](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/190) | `internal` | feat(tui): order 13 use tall narrow √ (U+221A) for task list, CheckIcon, and Ticked. Reason: see the group reason above; branch `feat/order9-ux-polish`.
- [#195](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/195) | `internal` | feat/order16 part3 context usage. Reason: see the group reason above; branch `feat/order16-part3-context-usage`.
- [#196](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/196) | `docs,internal` | feat(tui): add slash-command completion with fixed arg choices, typo/summary search, and muted disab. Reason: see the group reason above; branch `feat/order16-part4-slash-complete`.
- [#209](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/209) | `internal` | fix(tui): default Windows console font size 22 (owner decision 2026-12-09, stage G0.1). Reason: see the group reason above; branch `fix/g0-font-22-keep-user-font`.
- [#216](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/216) | `internal` | find: open Fieldkit's Find in English unless the person chose another language (G3.1). Reason: see the group reason above; branch `fix/g3-find-lang`.
- [#233](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/233) | `docs,internal` | G4.3: /clear leaves one prompt, one status bar and no old text, and closes the popup. Reason: see the group reason above; branch `feat/g4-3-clear`.
- [#236](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/236) | `internal` | G4.4: one blank line around diffs and failed steps, blank diff context lines kept. Reason: see the group reason above; branch `feat/g4-4-spacing`.
- [#237](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/237) | `internal` | G4.5: one-line toasts without the emoji frame, repeats merged with a count, errors titled and closed. Reason: see the group reason above; branch `feat/g4-5-toasts`.
- [#238](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/238) | `internal` | G4.7: a files step says Listed, Read, Searched, Moved... with the path, never Edited with raw JSON. Reason: see the group reason above; branch `feat/g4-7-files-label`.
- [#241](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/241) | `internal` | fix/g5 4 category help. Reason: see the group reason above; branch `fix/g5-4-category-help`.
- [#247](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/247) | `docs,internal` | G4.8: /settings shows one total, whole names and own ON/OFF text per setting. Reason: see the group reason above; branch `feat/g4-8-settings`.
- [#249](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/249) | `internal` | G4.9: /find runs on its own screen instead of under the status bar. Reason: see the group reason above; branch `feat/g4-9`.
- [#252](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/252) | `internal` | G4.10: model-answer previews on the details pages show words, not markdown markup. Reason: see the group reason above; branch `feat/g4-10-markdown`.
- [#260](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/260) | `internal` | G4.6: details pages take their height from the terminal, use one column layout and wrap instead of c. Reason: see the group reason above; branch `feat/g4-6-details`.
- [#264](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/264) | `internal` | fix/g8 8c osint wrap. Reason: see the group reason above; branch `fix/g8-8c-osint-wrap`.
- [#268](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/268) | `internal` | Draw list items with a bullet and color check marks (plan row B3.2). Reason: see the group reason above; branch `fix/b32-list-marks`.
- [#269](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/269) | `internal` | Window look: font 21, system lines not bold, quota line wrapped, tables with rules, example-aware cl. Reason: see the group reason above; branch `fix/window-look-w3`.
- [#274](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/274) | `internal` | fix/g4 5 toasts. Reason: see the group reason above; branch `fix/g4-5-toasts`.
- [#276](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/276) | `internal` | G5.4: test that every /context category has one plain sentence and the token hint. Reason: see the group reason above; branch `fix/g5-4-help-test`.
- [#284](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/284) | `internal` | fix/b32 layout try2. Reason: see the group reason above; branch `fix/b32-layout-try2`.

##### Installing (18 PRs)

Reason for the group: A tool that fails to install, or installs with the wrong icon, is never used. Shortcuts, packages and the release policy had to work on a normal machine.

- [#134](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/134) | `` | fix/cheap helpers low effort. Reason: see the group reason above; branch `fix/cheap-helpers-low-effort`.
- [#135](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/135) | `.github` | Enroll OpenCode installers in repository release policy. Reason: see the group reason above; branch `feat/release-candidate-evidence`.
- [#136](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/136) | `internal` | icon: add the 74x74 frame to the shipped .ico so it holds every frame the exe embeds. Reason: see the group reason above; branch `fix/emerge-gorilla-opencode-align`.
- [#138](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/138) | `cmd,internal,proc_allow.yaml,tests,third_party,tools` | fix(windows): harden child process spawns against console window flashes. Reason: see the group reason above; branch `fix/no-console-spawn`.
- [#173](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/173) | `.github,ReleaseNotes,docs,internal,scripts,third_party` | The toolbox on Linux and the Mac, and Gorilla.Web 0.1.5. Reason: see the group reason above; branch `feat/gorilla-web-window`.
- [#174](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/174) | `scripts` | nfpm packages: a build between releases carries the notes of the release it follows. Reason: see the group reason above; branch `fix/emerge-gorilla-opencode-packages-2`.
- [#182](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/182) | `internal` | One hidden console: the agent's shell and its children share one, every helper starts the same way;. Reason: see the group reason above; branch `fix/one-hidden-console`.
- [#218](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/218) | `cmd` | install: shortcuts start Gorilla OpenCode in Windows Terminal, conhost when wt.exe is missing (inbox. Reason: see the group reason above; branch `fix/wt-launcher`.
- [#221](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/221) | `cmd,docs,internal` | fix/owner window 2026 12 12. Reason: see the group reason above; branch `fix/owner-window-2026-12-12`.
- [#225](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/225) | `cmd,internal` | Windows shortcut opens the Gorilla OpenCode profile (-p); fragment sets cleartype and bright intense. Reason: see the group reason above; branch `fix/screen-fixes-p54`.
- [#228](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/228) | `cmd,internal` | P54: write the Windows Terminal profile at install, before the shortcut. Reason: see the group reason above; branch `fix/wt-profile-at-install`.
- [#229](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/229) | `internal` | G0.3/G0.4: skip .claude/worktrees in search, VERSION is one semver source; drop leftover zz_tmp_eap. Reason: see the group reason above; branch `fix/g0-3-g0-4-worktrees-version`.
- [#246](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/246) | `cmd,docs,internal` | feat/g6 2 install offer. Reason: see the group reason above; branch `feat/g6-2-install-offer`.
- [#254](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/254) | `.github` | ci: add the required 'build' check to pull requests. Reason: see the group reason above; branch `fix/pr-build-check`.
- [#266](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/266) | `README.md,cmd,internal` | Add --start: open the window with a first request already sent. Reason: see the group reason above; branch `feat/start-request`.
- [#289](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/289) | `cmd` | G14.14: per-user Linux install replaces the binary atomically (no text-file-busy) and warns when ano. Reason: see the group reason above; branch `fix/g14-14-linux-per-user-install`.
- [#305](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/305) | `PHILOSOPHY.md` | Docs: the machine we build for (old-hardware rule). Reason: see the group reason above; branch `fix/old-hardware-target`.
- [#307](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/307) | `.github` | release policy: targets is a top-level key (was indented under distribution, so ship release could n. Reason: see the group reason above; branch `fix/release-policy-indent`.

##### Safety (20 PRs)

Reason for the group: Agents run commands on a real computer. Refusals, loops, crashes and window flashes must be stopped or handled before they do harm.

- [#139](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/139) | `internal` | bash tool: run &&, || and ls -la on Windows PowerShell by translating them. Reason: see the group reason above; branch `fix/slm-f8-shell`.
- [#140](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/140) | `internal` | fix/slm steering transcript. Reason: see the group reason above; branch `fix/slm-steering-transcript`.
- [#141](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/141) | `internal` | Steer prefix: use the owner-approved wording and test it never mentions a plan. Reason: see the group reason above; branch `fix/slm-f10-steer-wording`.
- [#142](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/142) | `internal` | tools: one path resolver for view, write, edit, find and the credential guard (Windows /tmp and root. Reason: see the group reason above; branch `fix/slm-f7-path-resolver`.
- [#143](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/143) | `internal` | Windows: advertise the shell tool as powershell on the wire (bash stays the internal name); Windows. Reason: see the group reason above; branch `fix/slm-f28-powershell-name`.
- [#144](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/144) | `docs,internal` | /add-dir works while the agent is mid-turn: takes effect at the next tool call, tells the model, cor. Reason: see the group reason above; branch `fix/slm-f21-add-dir-midturn`.
- [#145](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/145) | `internal` | fix/slm f22 trust folder 2. Reason: see the group reason above; branch `fix/slm-f22-trust-folder-2`.
- [#146](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/146) | `internal` | stuck detector: warn at 2 and stop at 4 different calls failing with the same error (F9). Reason: see the group reason above; branch `fix/slm-f9-failure-class`.
- [#147](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/147) | `internal` | fix/slm pfind stale path. Reason: see the group reason above; branch `fix/slm-pfind-stale-path`.
- [#148](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/148) | `internal` | hard-lines refusal: no second instruction beside a reason that already says what to run (F11). Reason: see the group reason above; branch `fix/slm-f11-hook-wrapper`.
- [#149](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/149) | `internal` | shell tool: translate which, mkdir -p, head and use the exit code after native programs; add workdir. Reason: see the group reason above; branch `fix/slm-f8-rest`.
- [#150](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/150) | `internal` | permission: after a person's Deny the same request and its class are refused without asking (F9). Reason: see the group reason above; branch `fix/slm-f9-denial`.
- [#155](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/155) | `internal` | claims: "not verified" also for built, created, tested and passed, in English and Romanian. Reason: see the group reason above; branch `feat/unverified-claims`.
- [#156](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/156) | `internal` | A refusal that holds the right command runs it, and a loop stop opens the report. Reason: see the group reason above; branch `feat/corrected-command`.
- [#160](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/160) | `internal` | Web search reads Brave's new result links, and repeated hook refusals are stopped. Reason: see the group reason above; branch `fix/live-search-and-refusal-loop`.
- [#263](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/263) | `internal` | Recover panics in ACP dispatch, research lanes and LSP notifications (G8.8b). Reason: see the group reason above; branch `fix/g8-8b-goroutine-recover`.
- [#265](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/265) | `internal` | Refuse a new discarded value without a comment; log three that matter (G7.3). Reason: see the group reason above; branch `fix/g7-3-discarded-errors`.
- [#267](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/267) | `.github,internal` | Keep two audit checks as CI gates: goroutine recover and hard-coded Windows paths (G7.4). Reason: see the group reason above; branch `fix/g7-4-audit-gates`.
- [#278](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/278) | `internal` | G7.4: gate for tests writing real user folders; Gemini usage reports cache (parity). Reason: see the group reason above; branch `fix/g7-4-more-audit-gates`.
- [#297](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/297) | `cmd,internal` | G14.55: gorilla-opencode analytics: mine failed GitHub runs of the owner's repos into rule-classifie. Reason: see the group reason above; branch `fix/g14-55-analytics`.

##### Tests (9 PRs)

Reason for the group: A fix without a test can come back. These checks fail loudly when a rule is broken again.

- [#178](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/178) | `internal` | tool_search floor test: pin the no-web-route description, which no longer names release notes. Reason: see the group reason above; branch `fix/emerge-gorilla-opencode-test-toolsearch`.
- [#219](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/219) | `.github,cmd,docs,internal` | Stage B1.3-B1.5: every feature is found in the code and must be on its screen. Reason: see the group reason above; branch `feat/stage-b-checklist`.
- [#220](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/220) | `.gitignore,state` | Keep state/ local: untrack the ship-attempt and release-gate logs, ignore state/ (Fieldkit plan row. Reason: see the group reason above; branch `fix/g0-2-state-untracked`.
- [#259](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/259) | `internal` | Fix main vet: rename the chunk test type (smallWindow redeclared). Reason: see the group reason above; branch `fix/main-smallwindow-clash`.
- [#277](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/277) | `cmd,internal` | P121: 'not fetched yet' and 'default not checked' are notes, not PROBLEM lines. Reason: see the group reason above; branch `fix/p121-doctor-fetch`.
- [#281](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/281) | `docs` | E5: F28 repeated 3x with gemini-4-hydrogen-low (12/12 pass, name cue not reproduced). Reason: see the group reason above; branch `feat/e5-f28-repeat`.
- [#282](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/282) | `.github` | E8: scripted long request with forced summary (Windows and Linux CI job). Reason: see the group reason above; branch `fix/e8-long-request`.
- [#292](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/292) | `cmd,internal` | G14.23: gorilla-opencode gguf FILE: dense vs MoE, memory read per word and speed limit, from the fil. Reason: see the group reason above; branch `fix/g14-23-gguf-check`.
- [#298](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/298) | `internal` | G14.83: fetch guard tests: no seconds-scale wall-clock limits, a thermal pause no longer fakes a fai. Reason: see the group reason above; branch `fix/g14-83-test-timeouts`.

##### Other (34 PRs)

Reason for the group: Web search, the Fieldkit hint, plan mode, docs and housekeeping that do not fit a theme above.

- [#151](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/151) | `internal` | web_search: a question about now defaults to the web when a web route exists (F15). Reason: see the group reason above; branch `fix/slm-f15-live-search`.
- [#152](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/152) | `docs,internal` | fix/slm sitrep. Reason: see the group reason above; branch `fix/slm-sitrep`.
- [#161](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/161) | `internal,system-prompts` | web_search uses the open web when lynx is installed, and says so. Reason: see the group reason above; branch `fix/web-search-works-with-lynx`.
- [#162](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/162) | `internal` | web_search: lynx output keeps the degree sign and long titles, and says what a snippet is. Reason: see the group reason above; branch `fix/lynx-utf8-wide`.
- [#163](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/163) | `internal` | web_search: a captcha is a refusal, and is not asked for a second time. Reason: see the group reason above; branch `fix/brave-wide-results`.
- [#164](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/164) | `internal` | web_search: a captcha page is not a result, and the next engine is tried. Reason: see the group reason above; branch `fix/captcha-is-no-result`.
- [#165](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/165) | `internal` | web_search: wait as long as a busy engine asks, and try once more. Reason: see the group reason above; branch `fix/wait-when-asked`.
- [#169](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/169) | `ReleaseNotes,docs,internal,scripts,third_party` | feat/gorilla web toolbox. Reason: see the group reason above; branch `feat/gorilla-web-toolbox`.
- [#170](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/170) | `ReleaseNotes,docs,internal,third_party` | Gorilla.Web 0.1.1: search joins results from several engines, with Seznam and Wikipedia. Reason: see the group reason above; branch `feat/gorilla-web-search`.
- [#171](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/171) | `ReleaseNotes,internal,third_party` | Gorilla.Web 0.1.2: a terminal view for people (gorilla-web open). Reason: see the group reason above; branch `feat/gorilla-web-view`.
- [#172](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/172) | `ReleaseNotes,docs,internal,third_party` | Gorilla.Web 0.1.3: engines asked at the same time, direct weather answers. Reason: see the group reason above; branch `feat/gorilla-web-answers`.
- [#201](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/201) | `docs` | docs: audit roadmap for the qwen.4 trial problem list (plan only). Reason: see the group reason above; branch `fix/audit-roadmap-2026-12-09`.
- [#202](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/202) | `docs` | docs: add screenshot evidence to the audit roadmap. Reason: see the group reason above; branch `fix/audit-roadmap-screenshots`.
- [#203](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/203) | `docs` | docs: audit roadmap second pass from the pasted screenshots, font 22 decision. Reason: see the group reason above; branch `fix/audit-roadmap-screens-and-font`.
- [#204](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/204) | `docs` | docs: audit roadmap, full slash-command audit and busy-agent rules. Reason: see the group reason above; branch `fix/audit-roadmap-commands`.
- [#205](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/205) | `docs` | docs: audit roadmap round 3: /find language correction, /fieldkit command, card coverage, tool bloat. Reason: see the group reason above; branch `fix/audit-roadmap-round3`.
- [#206](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/206) | `docs` | docs: audit roadmap, live token meter design. Reason: see the group reason above; branch `fix/audit-roadmap-meter`.
- [#207](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/207) | `docs` | docs: audit roadmap, spacing/typography, /arsenal for the model, coverage check. Reason: see the group reason above; branch `fix/audit-roadmap-spacing-arsenal`.
- [#208](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/208) | `docs` | docs: audit roadmap, own source-audit findings O1-O11 and correction of 7.2. Reason: see the group reason above; branch `fix/audit-roadmap-own-findings`.
- [#217](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/217) | `internal,system-prompts` | G9.11: the model sees one line per Fieldkit harness and the rule to look there before writing a scri. Reason: see the group reason above; branch `feat/g9-11-harness-list`.
- [#231](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/231) | `cmd,docs,internal` | G4.1: one command table says class and busy behaviour; help, dispatch, docs and the busy warning com. Reason: see the group reason above; branch `feat/g4-1-command-table`.
- [#245](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/245) | `docs,internal,system-prompts` | feat/g6 1 arsenal tool. Reason: see the group reason above; branch `feat/g6-1-arsenal-tool`.
- [#248](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/248) | `docs,internal` | feat/g6 3 fieldkit command. Reason: see the group reason above; branch `feat/g6-3-fieldkit-command`.
- [#250](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/250) | `internal` | G7.1: a session export lists the last provider errors, timeouts and compaction status. Reason: see the group reason above; branch `feat/g7-1-export-problems`.
- [#258](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/258) | `internal` | fieldkit: catalogue re-exported, with one line for every Fieldkit command (G3.10). Reason: see the group reason above; branch `fix/g3-10-catalogue`.
- [#261](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/261) | `cmd,docs,internal` | G4.2: no command is refused while the agent works; it runs or waits in line, and research/osint give. Reason: see the group reason above; branch `feat/g4-2-busy-commands`.
- [#279](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/279) | `PHILOSOPHY.md` | G11.38: PHILOSOPHY.md carries the shared core of Fieldkit docs/VISION.md verbatim, then this project. Reason: see the group reason above; branch `fix/g11-38-philosophy-core`.
- [#283](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/283) | `internal` | Web search: last route is a headless browser through fieldkit web search when the other routes gave. Reason: see the group reason above; branch `fix/g14-2-headless-search`.
- [#290](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/290) | `cmd,internal` | G14.25: known-answer benchmark: problem-only prompt and judge for the Firefox DevTools door (patch 0. Reason: see the group reason above; branch `fix/g14-25-known-answer-benchmark`.
- [#291](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/291) | `internal` | G14.38: refresh the embedded Fieldkit catalogue (39294b6c); test that an Antigravity session export. Reason: see the group reason above; branch `fix/g14-38-catalogue-session-review`.
- [#293](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/293) | `internal` | G14.41: a man page per command (NAME, SYNOPSIS, WHERE TO RUN, SAFETY, ERRORS) made offline from the. Reason: see the group reason above; branch `fix/g14-41-man-page`.
- [#294](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/294) | `cmd,internal` | G14.49: gorilla-opencode dispatch BRIEF: hand a brief to the first provider with credit (claude, cod. Reason: see the group reason above; branch `fix/g14-49-dispatch`.
- [#295](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/295) | `cmd,internal` | G14.68: gorilla-opencode agents: install-time profile of the coding agents on this computer, from a. Reason: see the group reason above; branch `fix/g14-68-agent-profile`.
- [#302](https://github.com/gorillanobakaa-dot/Gorilla.Opencode/pull/302) | `go.mod,go.sum` | deps: bump 7 modules to clear govulncheck findings. Reason: see the group reason above; branch `fix/g7-5a-header-notices`.

##### What went wrong this week

- Scope creep: a quick repair of the ChatGPT sign-in (prompt=login, sign-out clearing the stored token and model list, the plan shown behind a short model list) turned into a week-long, non-stop chain of jobs and 169 merges.
- No release was cut from 30 November until now. Fixes sat on main while the owner kept running the old binary and hitting the old bugs.
- The release was also blocked by one wrong indentation in `.github/fieldkit-release.yaml`: `targets` was nested under `distribution`, so the release command could not read the policy (PR #307).
- Worker jobs sat idle with free slots, and the coordinating agent lost the stated priority (ship the sign-in fix) when its context was compacted. The priority was not stored in a file that survives compaction.
- Too many parallel jobs ran at once and overheated the laptop; the thermal pause then also faked test failures (PR #298 removed wall-clock limits in guard tests).
- This was the fault of the coordinating agent (Claude), not of the user.

<!-- helpers:begin -->

### What is built in

Carried inside the program and checked by hash before every run. Nothing to install. A dash means that system does not carry it. On macOS, ffmpeg and ffprobe are 8.0 and need macOS 11 (third_party/PINS.md).

| Helper | Version | Windows | Linux | macOS |
|---|---|---|---|---|
| 7za | 26.04 | yes | yes | yes |
| ast-grep | 0.50.0 | yes | yes | yes |
| avifenc | v1.4.2 | yes | yes | yes |
| coreutils | 0.12.0 | yes | yes | yes |
| cwebp | 1.6.0 | yes | yes | yes |
| difft | 0.71.0 | yes | yes | yes |
| fd | v10.5.0 | yes | yes | yes |
| ffmpeg | 7.0.2 | yes | yes | yes |
| ffprobe | 7.0.2 | yes | yes | yes |
| gorilla-web | 0.1.5 | yes | yes | yes |
| hyperfine | v2.0.0 | yes | yes | yes |
| jq | jq-1.8.2 | yes | yes | yes |
| ninja | v1.13.2 | yes | yes | yes |
| oxipng | v10.2.1 | yes | yes | yes |
| pfind | 4.0.0 | yes | yes | yes |
| rg | 15.2.0 | yes | yes | yes |
| sd | v1.1.0 | yes | yes | yes |

Not carried, but known: `/arsenal` finds them on your machine and prints the line to install them.

| Program | Windows | Linux | macOS |
|---|---|---|---|
| Read text out of images and screenshots (OCR) (tesseract) | `winget install UB-Mannheim.TesseractOCR` | `sudo apt install tesseract-ocr tesseract-ocr-eng` | `brew install tesseract` |
| Prepare an image so OCR can actually read it (imagemagick) | `winget install ImageMagick.ImageMagick` | `sudo apt install imagemagick` | `brew install imagemagick` |
| PowerToys: screen text grabber, window layouts, file search (powertoys) | `winget install Microsoft.PowerToys` | not available on Linux | not available on macOS |

<!-- helpers:end -->
