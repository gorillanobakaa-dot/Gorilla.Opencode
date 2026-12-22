# The first AI harness built for neurodivergent people

For people with ADHD, autism or dyslexia, people with no IT background, and people with no money. Free, offline, made for old laptops.

## What this is

Gorilla OpenCode 0.1.190 makes long runs easier to follow: long commands keep running in the background, the screen says things once, exported sessions are complete, and each installer is installed on a clean machine before the release.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from 0.1.184; uninstall nothing first, the installer replaces it.

## Why this matters

A program that stops your work half way, or calls a finished step "failed", cannot be left alone to do a job. This release repairs both.

0.1.190 is 0.1.188 plus three repairs, found by the release checks themselves: the check scripts were missing from the 0.1.188 commit; the Debian and Fedora packages lacked the small menu icons (16 to 64 px); and the install test now proves, on every system, that the program you start is the one just installed and not an older copy. 0.1.188 and 0.1.189 were never published.

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

The owner tested 0.1.184 and found faults that made a long run hard to follow. 0.1.190 gathers every fix made since then: long commands are no longer stopped, the screen says things once, exported sessions are complete, and the installers are installed for real before a release.

### What you will notice

**Long commands**
- Before: A command that ran past its time limit was stopped.
- After:  It keeps running in the background; the agent can read its output later or stop it.
- Affects: everyone

**A quieter terminal**
- Before: Many lines for every step.
- After:  One live line for background commands, one-line notices, and Enter on an empty prompt opens the newest step.
- Affects: everyone

**How much of your allowance is left**
- Before: The same reading appeared up to three times at once, always in red.
- After:  It is said once. It turns red only when less than 10% is left; the setting `quotaRedBelowPercent` changes that number.
- Affects: people whose provider reports an allowance

**Narrow windows**
- Before: The line at the bottom could be cut in the middle of a word.
- After:  Whole words are dropped instead.
- Affects: people who use a small window

**Exported sessions**
- Before: One file, with no times, that was hard to copy from.
- After:  Text copies cleanly. A second file ending in `.jsonl` holds the time of every step, the hooks that ran, tokens and cost.
- Affects: everyone who exports a session

**Steps shown as "failed"**
- Before: Some steps that succeeded were shown as "failed".
- After:  "failed" appears only when a step really failed, and an error from a hook names the hook.
- Affects: everyone

**Reading a prompt from a file**
- Before: A long prompt had to be typed or pasted.
- After:  `-p -` reads it from standard input and `--prompt-file` reads it from a file.
- Affects: people who script the program

**Debian and Ubuntu menu icon**
- Before: The `.deb` carried only the large icons, so small menus could show a blank icon.
- After:  The package carries every size from 16 to 1024 pixels.
- Affects: people on Debian and Ubuntu

**Installers checked by a real install**
- Before: Installers were built but not installed anywhere before the release.
- After:  Windows, Debian, Arch and Mac installers are installed on clean machines, and their shortcuts, icons and removal are checked.
- Affects: everyone who installs it

### Deliberately not done

- **Signed installers** — Windows and macOS may still warn about an unknown publisher. The SHA-256 list on the release page is the way to check a file.

### Privacy and security

No change in what the program sends: nothing.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.190-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.190_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.190`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.190-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.190`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.190-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.190`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.184 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

### If something goes wrong

**The Windows or Linux installer does not start.**
The file may be damaged by the download.
What to do: Check the SHA-256 of the file against the release page, then download it again.
Status: none known

### Common questions

**Q: What does "proven by a real install" mean?**
A: A machine with nothing on it installed the file, and the shortcuts, icons, menu entry and removal were looked at on disk.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

### Bottom line

A calmer screen, long commands that finish, complete exports, and installers that were installed before they reach you.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.184 are those listed above. | 📄 stated in input | git log v0.1.184..main, PR 352 to 383 |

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

These two are from 0.1.184 on a real Windows laptop, to show the program you are updating.

[![The commands help screen of Gorilla OpenCode on Windows](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.190/docs/screenshots/gallery/v0184-commands-help.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.190/docs/screenshots/gallery/v0184-commands-help.png)

[![The context loadout screen listing what the model is given](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.190/docs/screenshots/gallery/v0184-context-loadout.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.190/docs/screenshots/gallery/v0184-context-loadout.png)

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

Everything merged since 0.1.184; 0.1.185 to 0.1.189 were tagged but never published. New since the 0.1.187 tag: the quota reading is printed once and coloured by `quotaRedBelowPercent`, the speed footer drops whole words, and `release-inputs` takes the macOS files as optional.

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

See `git log v0.1.184..v0.1.190` for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `scripts/build-deb.sh` | modified | Shipped 128 px and larger icons. | Ships 16, 32, 48, 64, 128, 256, 512, 1024 px and scalable; the build gate checks every size. |
| `.github/workflows/installers-proof.yml` | modified | Built the wrong Debian package and failed on Windows and Arch. | Builds each real installer and installs it. |
| `.github/verify-candidate-install.ps1` | modified | Looked for the shortcut's AppUserModelID at one byte alignment. | Looks at both. |
| `internal/tui/tui.go` | modified | A quota reading went to the scrollback and to the footer, always red. | One place only; red when a share is under the threshold or the reading is an error. |
| `internal/config/config.go` | modified | No quota threshold. | `quotaRedBelowPercent`, default 10. |
| `internal/tui/components/chat/meterbar.go` | modified | The footer was truncated inside a word. | Whole words are dropped. |
| `.github/workflows/release-inputs.yml` | modified | Failed when the macOS files were missing. | Takes them when present. |

### Subsystem changes

**PACKAGING and TUI:** see above.

### Test coverage

- **Added:** tests for the quota line and the footer width; the installer proofs themselves (each checklist item is checked on disk).
- **Removed:** None.
- **Notes:** installers-proof is green on Windows, Debian, Arch and macOS for the last change (run 50592542325).

### Security posture

No changes.

### Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.190 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.190.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.190_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.190
```

**Rollback:**
  1. Install the 0.1.184 package.
     `sudo apt install ./gorilla-opencode_0.1.184_amd64.deb`

### Known issues

None known.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.184. | 📄 stated in input | git log v0.1.184..v0.1.190, PR 352 to 383 |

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
