## What this is

Gorilla OpenCode 0.1.187 repairs the installers: the Debian package now carries every icon size, and each installer is proven by a real install before a release.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Update from 0.1.186; uninstall nothing first, the installer replaces it.

## Why this matters

An installer you cannot trust is worse than none: this release only ships ones that were installed and checked first.

---
## Screenshots

This release changes only how the terminal fills in over time. These two are from 0.1.184 on a real Windows laptop, to show the program you are updating.

[![The commands help screen of Gorilla OpenCode on Windows](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.187/docs/screenshots/gallery/v0184-commands-help.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.187/docs/screenshots/gallery/v0184-commands-help.png)

[![The context loadout screen listing what the model is given](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.187/docs/screenshots/gallery/v0184-context-loadout.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.187/docs/screenshots/gallery/v0184-context-loadout.png)

---

# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

0.1.187 changes how releases are proven, not what the program does. Every installer (Windows, Debian, Arch, Mac) is now installed for real on a clean machine and checked on disk before a release; that proof found the Debian package missing its small icons, and it is fixed.

### What you will notice

**Debian and Ubuntu menu icon**
- Before: The `.deb` carried only the large icons, so small menus and docks could show a blank icon.
- After:  The package carries the 16, 32, 48, 64, 128, 256 pixel and scalable icons.
- Affects: people on Debian and Ubuntu

**Installers proven before release**
- Before: Installers were built but not installed anywhere before the release page went up.
- After:  Each one is installed on a clean machine and its shortcuts, icons, menu entry and clean removal are checked.
- Affects: everyone who installs it

**The program itself**
- Before: Same as 0.1.186.
- After:  Same as 0.1.186.
- Affects: nobody

### Deliberately not done

- **New program features** — None. The program is the same as 0.1.186.

### Privacy and security

No change in what the program sends: nothing.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.187-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.187_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.187`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.187-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.187`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.187-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.187`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.187 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

### If something goes wrong

**The Windows or Linux installer does not start.**
Every installer was installed on a clean machine before this release.
What to do: Check the SHA-256 of the file against the release page, then download it again.
Status: none known

### Common questions

**Q: What does "proven by a real install" mean?**
A: A machine with nothing on it installed the file, and the shortcuts, icons, menu entry and removal were looked at on disk.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

### Bottom line

Installers that are proven by a real install before they reach you, and a Debian package with all its icons.

### Bottom line

Installers that are proven by a real install before they reach you, and a Debian package with all its icons.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.186 are the Debian icons and the installer proofs. | 📄 stated in input | git log 85cbc241..main, PR 372, 373, 374 |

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

Debian package gets the 16-64 px hicolor icons; installers-proof installs every installer for real; the Windows shortcut check reads both byte alignments.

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

See `git log 85cbc241..main` for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `scripts/build-deb.sh` | modified | Shipped 128 px and larger icons. | Ships 16, 32, 48, 64, 128, 256, 512, 1024 px and scalable; the build gate checks every size. |
| `.github/workflows/installers-proof.yml` | modified | Built the wrong Debian package and failed on Windows and Arch. | Builds each real installer and installs it. |
| `.github/verify-candidate-install.ps1` | modified | Looked for the shortcut's AppUserModelID at one byte alignment. | Looks at both. |

### Subsystem changes

**PACKAGING:** see above.

### Test coverage

- **Added:** the installer proofs themselves (each checklist item is checked on disk).
- **Removed:** None.
- **Notes:** installers-proof is green on Windows, Debian, Arch and macOS for the last change (run 50592542325).

### Security posture

No changes.

### Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.187 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.187.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.187_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.187
```

**Rollback:**
  1. Install the 0.1.186 package.
     `sudo apt install ./gorilla-opencode_0.1.186_amd64.deb`

### Known issues

None known.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.186 (installer proof fixes, PR 372, 373, 374). | 📄 stated in input | git log 85cbc241..main, PR 372, 373, 374 |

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
