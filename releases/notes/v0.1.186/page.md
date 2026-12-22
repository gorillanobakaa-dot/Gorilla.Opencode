## What this is

Gorilla OpenCode 0.1.186 keeps long commands running in the background instead of killing them, makes the terminal quieter, and removes personal details from the source.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Update from 0.1.185; uninstall nothing first, the installer replaces it.

## Why this matters

A long build should not die on a timer, and the screen should stay readable while it runs.

---
## Screenshots

This release changes only how the terminal fills in over time. These two are from 0.1.184 on a real Windows laptop, to show the program you are updating.

[![The commands help screen of Gorilla OpenCode on Windows](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.186/docs/screenshots/gallery/v0184-commands-help.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.186/docs/screenshots/gallery/v0184-commands-help.png)

[![The context loadout screen listing what the model is given](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.186/docs/screenshots/gallery/v0184-context-loadout.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.186/docs/screenshots/gallery/v0184-context-loadout.png)

---

# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

0.1.186 makes long runs calmer to watch and keeps the program's own source free of personal details. A long command no longer gets killed on a time limit: it moves to the background and you can ask for its output later.

### What you will notice

**Long commands**
- Before: A command that ran past its time limit was stopped.
- After:  It keeps running in the background; the agent can read its output or stop it.
- Affects: everyone

**A quieter terminal**
- Before: Many lines for every step.
- After:  One live line for background commands, one-line notices, and Enter on an empty prompt opens the newest step.
- Affects: everyone

**Reading a prompt from a file**
- Before: A long prompt had to be typed or pasted.
- After:  `-p -` reads it from standard input and `--prompt-file` reads it from a file.
- Affects: people who script the program

**Long sessions**
- Before: Old tool output was trimmed the same way for every model.
- After:  Trimming follows the model's window and keeps the newest reads.
- Affects: everyone

**Privacy clean-up**
- Before: The source held owner paths and names in tests and notes.
- After:  They are gone (scan 315 findings to 0); nothing you run changes.
- Affects: nobody who only installs it

### Deliberately not done

- **A Mac `.pkg` installer** — It still needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.185.

### Privacy and security

No change in what the program sends: nothing. The source no longer carries personal paths or names.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.186-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.186_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.186`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.186-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.186`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.186-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.186`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.186 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

### If something goes wrong

**A command you expected to be stopped is still running.**
Since 0.1.186 a command past its limit moves to the background.
What to do: Ask the agent to stop it (bash_stop).
Status: by design

### Common questions

**Q: What is a background command?**
A: A command that keeps running while you carry on. Its output is read when you ask.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

### Bottom line

This release makes the session export complete and honest: you can copy from it, it shows how long each step took, and "failed" now means failed.

### Bottom line

A calmer terminal, commands that are no longer killed on a timer, and a source tree with no personal details.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.185 are background commands, quiet terminal, repomap, prompt file, pruning and the privacy scrub. | 📄 stated in input | git log 3e924c50..b6688c7b, PR 370 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

P148: bash background:true, bash_output, bash_stop; a foreground timeout moves the command to the background; quiet terminal (one live line, Enter on empty prompt expands the newest step); `-p -` and `--prompt-file`; pruning scales with the model window. P149: repomap on /help. PR 370: privacy scrub (scan 315 to 0).

### Known alternatives considered

None: these are fixes to existing behaviour.

### Architecture impact

None outside the tool layer and the session export.

### Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

### Resource deltas

N/A

### Code changes

See `git log 3e924c50..b6688c7b` for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/tools/` | modified | Timeout killed the command. | Moves to background; bash_output, bash_stop. |
| terminal UI | modified | Many lines per step. | One live line; Enter expands. |
| source tree | modified | Owner paths and names in tests and notes. | Scrubbed; scan 0. |

### Subsystem changes

**TOOLS, TUI, PRIVACY:** see above.

### Test coverage

- **Added:** tests with each P148/P149 change and the scrub marks.
- **Removed:** None.
- **Notes:** CI on main is green at b6688c7b.

### Security posture

No changes.

### Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.186 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.186.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.186_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.186
```

**Rollback:**
  1. Install the 0.1.185 package.
     `sudo apt install ./gorilla-opencode_0.1.185_amd64.deb`

### Known issues

None known.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.185. | 📄 stated in input | git log 3e924c50..b6688c7b, PR 370 |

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
