## What this is

Gorilla OpenCode 0.1.185 fixes the faults found in the owner's last test: copying text out of an exported session works, the export tells you how long every step took, and steps that worked are no longer shown as "failed".

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Update from 0.1.184; uninstall nothing first, the installer replaces it.

## Why this matters

When something goes wrong in a long run, the exported session is how you find out why. Until now it could not be copied cleanly, hid how long each step took, and sometimes called a working step "failed".

## Screenshots

This release changes no screen. These two are from 0.1.184 on a real Windows laptop, to show the program you are updating.

[![The commands help screen of Gorilla OpenCode on Windows](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.185/docs/screenshots/gallery/v0184-commands-help.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.185/docs/screenshots/gallery/v0184-commands-help.png)

[![The context loadout screen listing what the model is given](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.185/docs/screenshots/gallery/v0184-context-loadout.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.185/docs/screenshots/gallery/v0184-context-loadout.png)

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

The owner tested 0.1.184 and found small faults that made a bad run hard to understand. 0.1.185 fixes them: the session export is complete and can be copied from, steps that worked are no longer called "failed", long commands get a longer time limit, and an error from a hook names the hook.

### What you will notice

**Copying from an exported session**
- Before: Copying text out of an exported session did not work well.
- After:  It copies cleanly.
- Affects: everyone

**The export itself**
- Before: One file, with no times and little about what the program was doing.
- After:  A second file ending in `.jsonl` for tools, a header, the time every step took, the hooks that ran, app events, the context of each call, tokens and cost. Each result appears once.
- Affects: everyone who exports a session

**Steps shown as "failed"**
- Before: Some steps that succeeded were shown as "failed".
- After:  "failed" appears only when a step really failed; a view past the end of a file or an empty edit now say what was wrong.
- Affects: everyone

**Long commands**
- Before: A long command could be stopped too soon, and the message did not say how it ended.
- After:  Long commands get a longer time limit, and the message reports how the command really ended.
- Affects: everyone

**Errors from a hook**
- Before: The error did not say which hook.
- After:  It names the hook.
- Affects: people who use hooks

**Session titles**
- Before: Some sessions got a poor title.
- After:  The title is fixed.
- Affects: everyone

### Deliberately not done

- **A Mac `.pkg` installer** — It still needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.184.

### Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.185-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.185_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.185`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.185-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.185`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.185-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.185`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.184 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

### If something goes wrong

**An old exported session has no `.jsonl` file or times.**
Only exports made with 0.1.185 or later carry them.
What to do: Export the session again.
Status: by design

### Common questions

**Q: What is the `.jsonl` file?**
A: The same session in a form other programs can read, one line per event. You can ignore it.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

### Bottom line

This release makes the session export complete and honest: you can copy from it, it shows how long each step took, and "failed" now means failed.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Two sets of fixes are in this release. | 📄 stated in input | PR 364 (P145 tool faults) and PR 365 (P146 export) |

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

PR 364 (P145): view offset past the end, empty edit, bash timeout (message reports the real exit state), hook error detail names the hook, session title, export copy. PR 365 (P146): session export with a `.jsonl` twin, per-call context, app events, hooks, tool clocks, header, tokens and cost, one copy of each result.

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

See PR 364 and PR 365 on GitHub for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/tools/` | modified | Tool faults reported as failed. | Truthful results and messages. |
| session export | modified | One file, no clocks. | `.jsonl` twin, clocks, header, tokens and cost. |

### Subsystem changes

**TOOLS, EXPORT:** see above.

### Test coverage

- **Added:** tests in PR 364 and PR 365.
- **Removed:** None.
- **Notes:** CI on main is green at da89c4e8.

### Security posture

No changes.

### Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.185 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.185.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.185_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.185
```

**Rollback:**
  1. Install the 0.1.184 package.
     `sudo apt install ./gorilla-opencode_0.1.184_amd64.deb`

### Known issues

None known.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Fixes merged since 0.1.184. | 📄 stated in input | PR 364, PR 365 |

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
