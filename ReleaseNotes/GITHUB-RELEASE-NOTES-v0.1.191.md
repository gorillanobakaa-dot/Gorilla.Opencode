# Gorilla OpenCode: a coding agent in your terminal

It writes, reads and fixes code for you from the terminal, on Windows, Linux and Mac, including old laptops.

## What this is

Gorilla OpenCode is a coding agent in your terminal. 0.1.191 shows under every answer which model really answered it, as Google's server reports it, and drops from the model list the one model that never answers (Nano Banana 3).

It also brings everything made since 0.1.184, because 0.1.185 to 0.1.189 were never published and 0.1.190 was public for only a few hours:

- `/rewind` (or `/undo`) puts back the files the AI changed, from any step you pick.
- Long commands no longer stop at a time limit: they go on in the background.
- The AI reads up to four files at the same time, and a new `repomap` tool gives it a short map of your code.
- A quieter screen: one live line for background commands, and the allowance reading appears once.
- Exported sessions are complete, with a time for every step, tokens and cost.
- A real Mac `.pkg` installer with an uninstaller, and every installer is installed on a clean machine before release.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from 0.1.184 or 0.1.190; uninstall nothing first, the installer replaces it.

## Why this matters

A model asked who it is repeats what the conversation already says, so you cannot trust its answer about itself. The screen now shows the answer of the server, which does know.

## Also new in the last releases

If you skipped a few versions, these came in 0.1.173 to 0.1.184 and are all still here:

- Live speed and memory meter (0.1.174, 0.1.181 to 0.1.183): a bright bar reads `Writing speed`, `Reading speed`, `First word after` and `AI memory used`, live, for every provider; the line under each answer repeats the final figures.
- Screens fit any window from 60x20 to 300x80, and the status bar spans the full width (0.1.174).
- ChatGPT sign-in asks which account to use, sign-out really clears it, and every model of your plan appears in the list (0.1.173).
- The Mac version starts on old Macs again (0.1.174).
- Only real secrets are refused, with the true reason; a refusal by a hook is no longer blamed on you (0.1.184).

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

You last had 0.1.184. Since then we added an undo for the AI's file edits, a map of your code for the AI, background commands, complete session exports and a quieter screen. We also built and proved a Mac installer. In 0.1.191 the line under every answer names the model that Google says answered. You asked an older Gemini model who it was, and it said "Gemini Helium" because it repeated an earlier answer. Now the screen shows the server's answer, not the model's guess. 0.1.185 to 0.1.189 were never published, and 0.1.190 was public for a few hours, so this page lists everything since 0.1.184.

### What you will notice

**Which model answered**
- Before: You picked an older Gemini model and it called itself "Gemini Helium". Nothing on the screen showed which model really answered.
- After:  The line under each answer ends with `answered by` and the model name that Google's server reports, for example `answered by gemini-2.5-flash-lite`.
- Affects: everyone

**Model list (Antigravity)**
- Before: Nano Banana 3 was in the list, but every message to it failed with an error.
- After:  We sent a one-word test to every older Gemini model in the list on 2026-12-20. Nine answered, so they stay. Nano Banana 3 makes pictures only and never answers a chat, so the list no longer shows it.
- Affects: people who sign in with Google Antigravity

**Undo the AI's edits**
- Before: When the AI changed files the wrong way, you had to repair them by hand.
- After:  `/rewind` (or `/undo`) lists the steps where the AI changed files. `/rewind 4` puts every file back as it was before step 4 and names each file it changed. Files that a shell command changed are not kept.
- Affects: everyone

**Reading several files**
- Before: The AI read files one after another.
- After:  When the AI asks for several reads in one turn, up to four run at the same time. Anything that changes a file still runs one at a time.
- Affects: everyone

**Finding your way in a project**
- Before: The AI opened whole files to find where a function lives.
- After:  A new `repomap` tool gives the AI a short list of your source files with their functions and types, cut to a size limit. You can switch it off in `/context`.
- Affects: everyone

**Long commands**
- Before: A command that ran past its time limit was stopped.
- After:  It keeps running in the background. The AI can read its output later (`bash_output`) or stop it (`bash_stop`).
- Affects: everyone

**A quieter terminal**
- Before: Many lines for every step.
- After:  One live line for background commands, one-line notices, and Enter on an empty prompt opens the newest step.
- Affects: everyone

**Long chats**
- Before: Old tool results filled the AI's memory at the same rate whatever the model.
- After:  The program trims old results according to the size of the model's memory and keeps the newest file reads.
- Affects: everyone

**How much allowance is left**
- Before: The same reading appeared up to three times at once, always in red.
- After:  It appears once. It turns red only when less than 10% is left; the setting `quotaRedBelowPercent` changes that number.
- Affects: people whose provider reports an allowance

**Narrow windows**
- Before: The line at the bottom could break in the middle of a word.
- After:  Whole words are dropped instead.
- Affects: people who use a small window

**Exported sessions**
- Before: One file with no times, hard to copy from.
- After:  Text copies cleanly. A second file ending in `.jsonl` holds the time of every step, the hooks that ran, tokens and cost.
- Affects: everyone

**Steps shown as "failed"**
- Before: Some steps that worked were shown as "failed".
- After:  "failed" appears only when a step really failed, and an error from a hook names the hook. A timed-out command reports how it really ended.
- Affects: everyone

**Tool faults**
- Before: Reading part of a file from a line number, creating a file with the edit tool, progress lines and copying text sometimes went wrong.
- After:  Each of these works now, and `--model` chooses the model for one run.
- Affects: everyone

**Scripts and automation**
- Before: A long prompt had to be typed or pasted, and a script only saw the result at the end.
- After:  `-p -` reads the prompt from standard input, `--prompt-file` reads it from a file, and `-f stream-json` writes one line per event while the run goes on.
- Affects: people who script the program

**Mac installer**
- Before: The Mac had only a .zip with an install script.
- After:  There is also a real .pkg installer, with an uninstaller, proved on a clean Mac before release.
- Affects: Mac users

**Debian, Ubuntu and Fedora menu icon**
- Before: The .deb and .rpm carried only the large icons, so small menus could show a blank icon.
- After:  They carry every size from 16 to 1024 pixels.
- Affects: people on Linux

**Installers checked by a real install**
- Before: Installers were built but not installed anywhere before a release.
- After:  The Windows, Debian, Fedora, Arch and Mac installers are installed on clean machines. The test checks the shortcuts, icons, removal, and that the program you start is the one the installer put there.
- Affects: everyone

**Release page**
- Before: The 0.1.190 page opened with Fieldkit's slogan.
- After:  The page opens with what Gorilla OpenCode is.
- Affects: everyone

### Deliberately not done

- **Signed installers** — Signing needs a paid certificate. Windows and macOS may still warn about an unknown publisher; the SHA-256 list on this page is the way to check a file.
- **Hiding older Gemini models that still answer** — Google still serves them and they answered our test, so you can still choose them. Press `d` in the model list to hide one.

### Privacy and security

No change in what the program sends: nothing beyond your messages to the AI provider you chose. Undo copies of your files stay in the session database on your computer.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from this page

**Step 1:** On Windows, download `gorilla-opencode-0.1.191-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the .deb and install it.
```
sudo apt install ./gorilla-opencode_0.1.191_amd64.deb
```
✓ `gorilla-opencode --version` prints 0.1.191.

**Step 3:** On Fedora, download the .rpm and install it.
```
sudo dnf install ./gorilla-opencode-0.1.191-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints 0.1.191.

**Step 4:** On Arch, download the .pkg.tar.zst and install it.
```
sudo pacman -U gorilla-opencode-0.1.191-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints 0.1.191.

**Step 5:** On a Mac, double-click the .pkg and follow the installer. Or download the .zip, unzip it and double-click Install Gorilla OpenCode.
✓ The icon is on the Desktop.

**To go back:** Install the 0.1.184 file from its release page the same way. On a Mac, run Undo Gorilla OpenCode next to the installer.

### If something goes wrong

**An older Gemini model says it is Gemini Helium.**
A model does not know its own name; it repeats what the conversation already says.
What to do: Read the `answered by` part of the line under the answer: it comes from Google's server.
Status: fixed in 0.1.191

**The Windows or Linux installer does not start.**
The download may be damaged.
What to do: Check the SHA-256 of the file against this page, then download it again.
Status: none known

### Common questions

**Q: How do I know which AI really answered?**
A: Look at the end of the line under the answer: `answered by` shows the model Google's server reports. Other providers do not report it, so the part is left out for them.

**Q: Are the older Gemini models in the list fake?**
A: No. The list comes from Google when you run `/update`. On 2026-12-20 nine of them answered a test message; the one that never answers, Nano Banana 3, is gone.

**Q: Can I undo what the AI did to my files?**
A: Yes, for files the AI wrote or edited: type `/rewind`, pick the step, and the files go back.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

### Bottom line

This release puts the work of the last two days in your hands. The screen now shows which model answered, so you no longer have to trust what a model says about itself. You can undo the AI's file edits, long commands finish in the background, and exports hold everything needed to troubleshoot a run. Every installer is installed on a clean machine before you get it. Installers are still unsigned, so your system may warn about an unknown publisher.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.184 are those listed above. | 📄 stated in input | git log v0.1.184..v0.1.191, PR 352 to 387 |
| Nine older Gemini models answered, Nano Banana 3 did not. | 📄 stated in input | nine answered, gemini-nano-banana-3 returned HTTP 400 |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*

---

## Screenshots

Taken on 2026-12-20 on a real Windows laptop. The program on them reads 0.1.190; 0.1.191 looks the same, plus the `answered by` part under each answer.

[![The Antigravity model list: newer models first, then the older ones Google still serves](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.191/docs/screenshots/gallery/v0191-model-list.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.191/docs/screenshots/gallery/v0191-model-list.png)

[![An answer from Gemini 2.5 Flash Lite, with the speed line under it and the speed bar at the bottom](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.191/docs/screenshots/gallery/v0191-answer-line.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.191/docs/screenshots/gallery/v0191-answer-line.png)

[![The settings screen: every option, what it accepts and its default, including the live token meter](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.191/docs/screenshots/gallery/v0191-settings.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.191/docs/screenshots/gallery/v0191-settings.png)

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

Everything merged since 0.1.184 (PR 352 to 387). 0.1.185 to 0.1.189 are tagged but unpublished, and 0.1.191 supersedes 0.1.190. New in 0.1.191: `message.Speed` keeps `Served`, which is Gemini's `modelVersion` from the response, and `Summary()` appends `answered by MODEL`. Before this, the program used the field only for pricing. `AntigravityRow.Usable()` rejects `nano-banana` ids, because a one-word probe of every listed legacy model on 2026-12-20 got answers from nine models and HTTP 400 (`max_output_tokens is not supported`) from `gemini-nano-banana-3`. `.github/fieldkit-release.yaml` names the page headline. Earlier in the range: P149 (parallel reads, `/rewind` checkpoints, `stream-json`, `repomap`), P148 (background bash, quiet terminal, window-scaled pruning, `-p -`/`--prompt-file`), P146 (complete export), P145 (tool faults), P54 (Mac .pkg, installer proofs), G17.14 (quota once, narrow footer).

### Known alternatives considered

Hiding all legacy Gemini models was rejected: the backend lists them and nine answered a live probe. A static block list was rejected for the same reason; the filter names only the id family that never answers.

### Architecture impact

`message.Speed` gains an optional JSON field `served`; older sessions read unchanged. `internal/checkpoint` stores file copies in the session database (64 MiB per session cap).

### Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit emerge recipe with `-tags toolbox`.
```

### Resource deltas

N/A

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/message/speed.go` | modified | No record of the served model. | `Served` field; `Summary()` ends with `answered by MODEL` when the server reported one. |
| `internal/llm/agent/speed.go` | modified | `modelVersion` used only by `callCost`. | `streamClock.speed` copies `TokenUsage.ModelVersion` into `Served`. |
| `internal/llm/models/antigravity_refresh.go` | modified | `gemini-nano-banana-3` passed `Usable()` (it has an output budget). | Ids containing `nano-banana` are rejected. |
| `internal/checkpoint/checkpoint.go` | added | No undo. | Copies before write/edit/patch; `/rewind [step]` restores. |
| `internal/llm/agent/parallel_reads.go` | added | Read tools ran serially. | Up to four read-only calls at once, results in request order. |
| `internal/llm/tools/repomap.go` | added | No code map. | Deferred `repomap` tool, go/ast for Go and a regex per language for the others, cached by mtime. |
| `internal/streamjson/streamjson.go` | added | Only `text` and `json` output. | `-f stream-json`: one JSON line per event, last `done`. |
| `internal/llm/tools/bash_background.go, internal/llm/tools/bgjob/` | added | A foreground timeout killed the command. | It moves to the background; `bash_output`, `bash_stop`. |
| `internal/tui/tui.go` | modified | Quota printed to scrollback and footer, always red. | Once; red under `quotaRedBelowPercent` (default 10). |
| `internal/tui/components/chat/meterbar.go` | modified | Footer truncated inside a word. | Whole words dropped. |
| `scripts/build-packages-nfpm.py` | modified | Icons from 128 px. | 16 to 1024 px. |
| `.github/verify-candidate-install.*` | modified | No `no_shadow_copy` item. | Proves the installed program is the only one on PATH, on every system. |
| `packaging/macos/*` | added | No .pkg. | A .pkg written on the compile machine, with an uninstaller. |
| `.github/fieldkit-release.yaml` | modified | No headline, so Fieldkit's tagline was used. | `headline` and `who_for` for this project. |

### Subsystem changes

**TUI:** served-model suffix, quota once, narrow footer, quiet background line, Enter-on-empty expand

**OTHER:** agent: parallel reads, checkpoints, pruning by window; packaging: Mac .pkg, icon sizes, install proofs

### Test coverage

- **Added:** `TestSummaryNamesTheModelTheServerSaysAnswered`, `TestTheSpeedKeepsTheServedModel`, `TestBuildDropsTheImageOnlyNanoBanana`, checkpoint, parallel-read, repomap and stream-json tests, `checklist_pins_agree.py` and `workflow_files_tracked.py` self-tests.
- **Removed:** None.
- **Notes:** Install proofs run on Windows, Debian, RPM, Arch and macOS for the release tag.

### Security posture

No new network calls. Checkpoint copies stay in the local session database.

### Deployment

**Prerequisites:**
- The release asset for your system and SHA256SUMS from this page

```bash
# fetch
gh release download v0.1.191 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.191.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.191_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.191
```

**Rollback:**
  1. Install the 0.1.184 package.
     `sudo apt install --allow-downgrades ./gorilla-opencode_0.1.184_amd64.deb`

### Known issues

**[low]** No `answered by` part under an answer.
- Cause: The provider does not send a model version (only Gemini responses carry `modelVersion`).
- Remedy: None needed; nothing is guessed.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.184. | 📄 stated in input | git log v0.1.184..v0.1.191, PR 352 to 387 |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*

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
