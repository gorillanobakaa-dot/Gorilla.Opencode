# Gorilla OpenCode: a coding agent in your terminal

It writes, reads and fixes code for you from the terminal, on Windows, Linux and Mac, including old laptops.

## What this is

Gorilla OpenCode is a coding agent in your terminal. 0.1.194 makes sure that the version you just installed is the one that starts, even when an old copy is still on your computer.

- An old copy can no longer hide a new install. The installer moves old copies aside and never deletes them.
- `gorilla-opencode doctor` lists every copy of the program it finds.
- The banner at the top never cuts a word in a narrow window.
- When the AI lists a folder as a tree, the files directly in that folder are named too, not only counted.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from any older version; uninstall nothing first, the installer replaces it.

## Why this matters

On one of our computers a new install looked fine, but an older copy kept starting instead. The person had updated and nothing had changed. The installer now moves the older copy out of the way.

## Also new in the last releases

If you skipped a few versions, these came in 0.1.185 to 0.1.191 and are all still here:

- The line under every answer names the model that Google's server says answered (0.1.191).
- `/rewind` (or `/undo`) puts back the files the AI changed, from any step you pick.
- Long commands no longer stop at a time limit: they go on in the background.
- The AI reads up to four files at the same time, and a `repomap` tool gives it a short map of your code.
- Exported sessions are complete, with a time for every step, tokens and cost.
- A real Mac `.pkg` installer with an uninstaller, and every installer is installed on a clean machine before release.

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

On one of our Linux computers, version 0.1.174 was installed the normal way, but an old copy from 0.1.171 sat in another folder that the computer looks in first. So the old one kept starting, and the update seemed to do nothing. This release stops that on Windows, Linux and Mac. It also brings three smaller repairs.

### What you will notice

**After an update**
- Before: An old copy in another folder could keep starting instead of the new one, with no message.
- After:  The installer moves each older copy it finds aside. The old file gets a new name that ends in `.replaced-by-0.1.194`. Nothing is deleted.
- Affects: people who once installed the program in a different way

**A warning when two copies are left**
- Before: Nothing told you that another copy was in the way.
- After:  If you start the new version and your terminal would start another one, the new version says so in one line. `gorilla-opencode doctor` lists every copy it finds with its version.
- Affects: people with more than one copy

**The banner in a narrow window**
- Before: A line of the banner could end in half a word.
- After:  The line goes on below, at a space between two words. Only a very long folder path is still broken in the middle.
- Affects: people who use a small window

**Folder lists the AI makes**
- Before: In the tree view, files directly in the folder you asked about were only counted.
- After:  Their names are listed too.
- Affects: everyone

**The language of some screens**
- Before: The start-up screens, the permission question and some notices were in English only.
- After:  They are still in English. They change only if you chose Spanish, Italian, Portuguese or Romanian in Fieldkit, our separate toolbox. The language of your computer changes nothing, and all other screens stay in English.
- Affects: people who use Fieldkit in one of these languages

### Deliberately not done

- **Signed installers** — Signing needs a paid certificate. Windows and macOS may still warn about an unknown publisher; the SHA-256 list on this page is the way to check a file.
- **Deleting old copies** — The installer only renames them, because the file is yours. Delete the `.replaced-by-0.1.194` files yourself when you no longer want them.

### Privacy and security

No change in what the program sends: nothing beyond your messages to the AI provider you chose. To look for other copies, the program reads folders on your own computer and asks each copy for its version.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from this page

**Step 1:** On Windows, download `gorilla-opencode-0.1.194-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the .deb and install it.
```
sudo apt install ./gorilla-opencode_0.1.194_amd64.deb
```
✓ `gorilla-opencode --version` prints 0.1.194.

**Step 3:** On Fedora, download the .rpm and install it.
```
sudo dnf install ./gorilla-opencode-0.1.194-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints 0.1.194.

**Step 4:** On Arch, download the .pkg.tar.zst and install it.
```
sudo pacman -U gorilla-opencode-0.1.194-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints 0.1.194.

**Step 5:** On a Mac, double-click the .pkg and follow the installer. Or download the .zip, unzip it and double-click Install Gorilla OpenCode.
✓ The icon is on the Desktop.

**To go back:** Install the 0.1.191 file from its release page the same way. On a Mac, run Undo Gorilla OpenCode next to the installer.

### If something goes wrong

**The program still starts an old version.**
An old copy may have been in use while you installed, so the installer could not rename it.
What to do: Close every Gorilla OpenCode window, then run the installer again. After that, `gorilla-opencode doctor` shows whether a second copy is left.
Status: known

**The Windows or Linux installer does not start.**
The download may be damaged.
What to do: Check the SHA-256 of the file against this page, then download it again.
Status: none known

### Common questions

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

**Q: What is a file that ends in `.replaced-by-0.1.194`?**
A: An older copy of the program that the installer moved aside. The new version does not use it.

**Q: Can I get the old copy back?**
A: Yes. Give the file its old name again, without the ending. It may then start instead of the new version.

### Bottom line

After this update the program you start is the one you installed, because older copies are moved aside. The rest is small: whole words in the banner and complete folder lists. Installers are still unsigned, so your system may warn about an unknown publisher.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.191 are those listed above. | 📄 stated in input | git log v0.1.191..main, PR 330, 390, 392, 393, 397 |
| An old copy kept starting on a Linux computer. | 📄 stated in input | the .deb put 0.1.174 in /usr/bin while an old ~/.local/bin copy, earlier on PATH, kept starting 0.1.171 |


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

Taken on 2026-12-24 on a Windows laptop, in a demo folder. The program on them reads 0.1.192; 0.1.194 looks the same. The text and colours are the program's own output, drawn as a picture.

[![The doctor command names the older copy that would start first, and says how to fix it](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.194/docs/screenshots/gallery/v0192-doctor-copies.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.194/docs/screenshots/gallery/v0192-doctor-copies.png)

[![The first start in a narrow window: the explanation goes to the next line between words](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.194/docs/screenshots/gallery/v0192-narrow-window.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.194/docs/screenshots/gallery/v0192-narrow-window.png)

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

Everything merged since 0.1.191 (PR 330, 390, 392, 393 and 397). 0.1.192 is tagged but was never published: its install proof was red. On systems where `/bin` is a link to `/usr/bin`, `no-shadow.sh` took the new program for an old copy and renamed it, and under apt it did not look in `/usr/local/bin`. 0.1.194 compares the files themselves (`-ef`), names `/usr/local/bin`, and its proof plants an old copy first. 0.1.193 is tagged and was not published either: its `.deb` and `.rpm` stopped at install, because `no-shadow.sh` runs under `set -e` and `ls` fails where `/Users` does not exist. The request check had proven `build-deb.sh`, while a release uses `build-packages-nfpm.py`; `installers-proof` now installs the packages of that script in clean Debian and Fedora containers. `internal/shadow` finds other copies of `gorilla-opencode` on PATH and in the usual per-user folders. The program prints one line to stderr at start when the first copy on PATH is a different version, and `doctor` lists all copies. Every installer renames older copies to `<name>.replaced-by-<version>` and deletes nothing. The session banner wraps at spaces (`ansi.Wrap`) where it used `MaxWidth`. `find` with `view: tree` names the files directly in the root, which `pfind` only counts. `internal/words` holds the texts of the start-up screens, the permission dialog and some notices in five languages; English is the default.

### Known alternatives considered

Deleting older copies was rejected: the files belong to the person, so they are renamed. Choosing the language from `LANG` or `LC_ALL` was rejected: only `FIELDKIT_LANG` or the choice kept by Fieldkit is read. Returning a failed bash command as an error result was tried in this range and reverted before the merge, so it is not in this release.

### Architecture impact

One new package reads PATH at start (`internal/shadow`), and one holds screen texts (`internal/words`). Session data is unchanged.

### Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit emerge recipe with `-tags toolbox`.
```

### Resource deltas

N/A

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/shadow/shadow.go` | added | No check for other copies. | Finds copies on PATH and in per-user folders; one warning line at start. |
| `cmd/doctor.go` | modified | No list of copies. | A section named Copies of this program. |
| `packaging/no-shadow.sh` | added | An older copy earlier on PATH kept starting. | Shared by the .deb, .rpm, Arch and Mac installers: renames older copies on PATH, in /usr/local/bin and in per-user folders, and logs each move. |
| `packaging/windows/gorilla-opencode.iss` | modified | The same defect on Windows. | `MoveAsideOlderCopies` runs at the start of the install step. |
| `internal/tui/components/chat/banner.go` | modified | Banner lines cut at the window edge. | Lines wrap at spaces. |
| `internal/llm/tools/find.go` | modified | Root files counted, not named, in the tree view. | `appendDirectRootFiles` lists them, up to the limit of the call. |
| `internal/words/words.go` | added | Texts only in the code. | English in the code; es, it, pt and ro from embedded tables when chosen in Fieldkit. |

### Subsystem changes

**TUI:** banner wrap; texts of start-up screens, permission dialog and notices go through `internal/words`

**OTHER:** installers: older copies moved aside on every system; tools: complete tree view

### Test coverage

- **Added:** tests of `internal/shadow` (search, installer scripts, `no-shadow.sh`), `banner_test.go` at 80 and 60 columns, `find_direct_files_test.go`, `words_test.go`.
- **Removed:** None.
- **Notes:** Install proofs run on Windows, Debian, RPM, Arch and macOS for the release tag.

### Security posture

No new network calls. At start the program runs `--version` of the first copy on PATH when that is not itself; `doctor` does so for every copy it finds.

### Deployment

**Prerequisites:**
- The release asset for your system and SHA256SUMS from this page

```bash
# fetch
gh release download v0.1.194 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.194.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.194_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.194
```

**Rollback:**
  1. Install the 0.1.191 package.
     `sudo apt install --allow-downgrades ./gorilla-opencode_0.1.191_amd64.deb`

### Known issues

**[low]** A copy that is in use during a Windows install is not renamed.
- Cause: Windows does not let a running file be renamed in every case; the setup log says so.
- Remedy: Close the program and run the setup again.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.191. | 📄 stated in input | git log v0.1.191..main, PR 330, 390, 392, 393, 397 |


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
