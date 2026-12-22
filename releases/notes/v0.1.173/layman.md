# Gorilla OpenCode 0.1.173 — Sign-in fixes, a smaller first request, a clearer screen and a working release

**Date:** 2026-12-17
**Previous version:** 0.1.172

---

## Why this release exists

If you signed in to ChatGPT and landed in the wrong account, or saw a short model list, this release fixes it. We set out to repair the ChatGPT sign-in: the sign-in now asks which account to use, sign-out clears the stored account and its model list, and the program tells you which plan it sees behind a short list (`#192`, `#301`, `#303`, `#304`). The repair grew. In one week, 169 changes merged. They cover the first request to the model, the live token meter, the screen layout, the Windows and Linux installers, safety checks and tests. This release also ships the Gorilla.Web search helper updates (`#169`, `#170`, `#171`, `#172`, `#173`).

What went wrong this week:

- A quick repair of the ChatGPT sign-in (`prompt=login`, sign-out clearing the stored token and model list, the plan shown behind a short model list) became a week-long, non-stop chain of jobs and 169 merges. Like fixing a dripping tap and ending up re-plumbing the house.
- We cut no release from 30 November until now. The fixes sat on GitHub while you kept running the old binary and hitting the old bugs.
- One wrong indentation in `.github/fieldkit-release.yaml` also blocked the release. `targets` sat under `distribution`, so the release command could not read the policy. One space in the wrong place stopped everything (`#307`).
- Worker jobs sat idle with free slots. The coordinating agent lost the stated priority (ship the sign-in fix) when its memory was compacted, because we had not stored the priority in a file that survives compaction.
- Too many parallel jobs ran at once and overheated the laptop. The thermal pause then also faked test failures. We removed the wall-clock limits in the guard tests (`#298`).
- The fault belongs to the coordinating agent, not to you.

## What you will notice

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

## Deliberately not done

- **Splitting the 169 changes into several smaller releases** — Not available in the source material.

## Privacy and security

No telemetry, analytics or crash reporting is added. Request capture stays off by default and local only (`#153`). Sign-out now clears the stored ChatGPT token and its model list (`#303`). Seven modules are updated to clear dependency vulnerability findings (`#302`). Two new build checks catch missing crash recovery and hard-coded Windows paths (`#267`, `#278`).

## How to install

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

## If something goes wrong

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

## Common questions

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

## Bottom line

This release fixes the ChatGPT sign-in you asked for: it asks which account to use, sign-out clears everything, and the model picker names the plan it sees. It also ships a week of work that we should have released earlier: a smaller first request, a live token meter, a calmer screen, better installers and more safety checks. The release came late. A quick repair became 169 merges, we cut no release from 30 November, one wrong indentation in the release policy blocked it, and too many parallel jobs overheated the laptop. We fixed each cause and added tests so it does not come back. We did not verify every change on every machine by hand. Install it, and tell us if the sign-in still picks the wrong account.

## Claim sources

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

## Screenshots of this release

These pictures were taken from the real 0.1.173 program, not drawn.

[![Gorilla OpenCode v0.1.173 help screen listing /login with the new ChatGPT sign-in, /login chatgpt](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-help-login.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-help-login.png)

[![Gorilla OpenCode v0.1.173 model picker listing the models found on this machine, with search, effort and provider keys](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-model-picker.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.173/docs/screenshots/gallery/v0173-model-picker.png)

Not pictured: the list of all nine models of a paid ChatGPT account. Showing it needs a real signed-in account, and the release machine does not sign in to the owner's account for a picture.
