## What this is

OpenCode 0.1.180 is the first release with real installers for Windows, Linux and Mac, and the gorilla icon on the taskbar and in the dock.
It also fixes the screen layout and the Mac build from the unpublished 0.1.174.
Every screen now fits the window, from 60x20 to 300x80, at a font one point smaller.
The status bar spans the full width, and a live token meter counts while a reply streams.
The Mac version starts again on old Macs.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Download it. Update from 0.1.172; uninstall nothing first, the installer replaces it.

## Why this matters

In the unpublished 0.1.173 the top of the screen was cut off and a table ran past the edge, even on a large screen.
On a Mac with macOS 10.13 the program crashed at start. Both are fixed and checked.

## Screenshot

[![Gorilla OpenCode 0.1.180 on Windows 11 showing the gorilla icon in the window title and on the taskbar, not the Terminal icon](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.180/docs/screenshots/gallery/v0175-windows-taskbar-gorilla.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.180/docs/screenshots/gallery/v0175-windows-taskbar-gorilla.png)

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

This version exists because the owner tested 0.1.173 (built, never published) on a 1920x1080 ThinkPad at Cascadia Mono 21 pt and found four problems. The model-change dialog ("WHAT MOVED / WHAT IT COSTS YOU") was cut off at the top. Words like "sign-in" split across two lines. The status bar stopped short, and the folder name shrank to "C:\Us". There was no live token meter.

The Mac build also needed a repair. The 2026-12-16 security bump moved the build to Go 1.26. That version calls a function that only exists on macOS 12 and later. The build crashed on the real MacBook Air (10.13.6) with "Symbol not found: _SecTrustCopyCertificateChain". The build check said OK because it looked for one symbol only.

Changes new in 0.1.180, each with the reason:
- Real installers for every system (PRs 326 and 329): Windows gets a `setup.exe` that puts Gorilla OpenCode in the Start menu, on the Desktop and on PATH, and removes it all again from Settings > Apps. Linux gets a `.deb`, an `.rpm` and an Arch package. The Mac gets a `.pkg` in the next release; this one ships the Mac `.zip`. Before a release is published, GitHub installs each one on a clean machine and checks every icon and menu entry on disk; a missing one refuses the release.
- The gorilla on the Windows taskbar (PR 328): shortcuts now start the program in the classic console window with the gorilla icon and its own taskbar identity. Before, Windows Terminal owned the window, so the taskbar showed the Terminal icon.
- The gorilla in the Linux dock and Alt+Tab (PR 327): the program opens in its own named terminal window, so GNOME and other desktops show the gorilla instead of the terminal's icon.
- Releases build on GitHub (PR 331): the release workflow depended on a self-hosted build machine that was never set up, so nothing could be published after 0.1.172. Every installer is now built on GitHub's own machines from the tagged source.
- 0.1.173 and 0.1.174 were built but never published; 0.1.175 to 0.1.179 were tagged but their installers were built wrong or failed their install proof, and were never published. Everything they contain, listed below, is in this release.

Changes carried over from the unpublished 0.1.174, each with the reason:
- Start-up notes (PR 314): `start` no longer prints "not checked yet" notes about the Gemini model list and the NIM default. Those notes alarmed you when nothing was wrong. `models doctor` and `/update` still print them, so the information stays one command away. A test covers this.
- First layout fix (PR 315): the model-change dialog fits the window and scrolls. The status bar spans the full width and shortens the folder path with an ellipsis. A live token meter appears. We made this change to fix the four problems above.
- Ellipsis character (PR 316): the status bar now writes the shortened path with three ASCII dots (`...`). The single ellipsis character from PR 315 has an ambiguous width in terminals, and an existing test caught it. That test turned the main branch red until this fix.
- Layout part 2 (PR 317): one layout plan now decides where every row goes. The notification row has reserved space. A sweep test covers every screen at several sizes. A smaller Windows Terminal font for small screens was announced in the title but is not in this change.
- Render sweep (PR 318): a test draws the real screens at every size from 60x20 to 300x80. The Windows Terminal profile font changes from 21 to 20. We changed the font because 21 pt left too little room on a 1920x1080 screen.
- Layout part 4 (PR 319): the model-change dialog names the provider once. Each move sits on one unbreakable line, so "sign-in" no longer splits. The verdict comes first, and the detail sits behind scrolling. Golden tests at 100x30, 80x24 and 240x60 lock the result in. This PR also fixes the real cause of the cut-off top, described below.
- Mac build (PR 320): the build script now patches the Go 1.26 copy so it uses two functions that exist on macOS 10.13 (`SecTrustGetCertificateCount` and `SecTrustGetCertificateAtIndex`). It lowers the minimum macOS version from 12.0 to 10.13. The build check now compares every import of the program with a list of 141 symbols. Each symbol was resolved on the real MacBook Air running 10.13.6. Go 1.24 still builds.
- Mac test fix (PR 321): PR 320 changed the check, and the old test for it no longer matched. Main went red. The test now builds fake Mac programs that include the symbol table and the minimum-version record. It adds cases for a macOS 12 import and for a minimum version above 10.13.

What went wrong while fixing it:
- We declared the first fix (PR 315) done without reading its diff.
- That fix tested three screen sizes instead of all of them.
- Its "..." character broke an existing test and turned main red (PR 316).
- The title of PR 317 claimed a font change and a full render test that it did not contain.
- Only the render sweep (PR 318) found the real cause. The chat screen drew one or two more rows than the window held, at every size. PR 319 fixes this by clamping the drawing from the top, so the newest rows stay visible.

### What you will notice

**Model-change dialog**
- Before: The top was cut off. Words such as "sign-in" split across lines. The provider name repeated.
- After:  The dialog fits the window. It names the provider once, keeps each move on one unbreakable line, shows the verdict first, and scrolls for detail.
- Affects: everyone

**Chat screen height**
- Before: The chat screen drew one or two more rows than the window held, at every size, so the top rows disappeared.
- After:  The screen clamps from the top and always fits the window.
- Affects: everyone

**Status bar**
- Before: The bar stopped short and cut the folder to "C:\Us".
- After:  The bar spans the full width and shortens the path with `...`.
- Affects: everyone

**Token meter**
- Before: No live token meter.
- After:  A live token meter shows in the status bar.
- Affects: everyone

**Start-up notes**
- Before: `start` printed "not checked yet" notes about the Gemini model list and the NIM default.
- After:  `start` stays quiet. `models doctor` and `/update` still print the notes.
- Affects: everyone

**Windows Terminal font**
- Before: The profile font was 21.
- After:  The profile font is 20.
- Affects: Windows Terminal users

**Mac on macOS 10.13**
- Before: The program crashed at launch with "Symbol not found: _SecTrustCopyCertificateChain".
- After:  The program runs. On the MacBook Air (10.13.6), `--version` prints `v0.1.180`.
- Affects: Mac users

### Deliberately not done

- **A smaller Windows Terminal font specifically for small screens** — The title of PR 317 promised it, but the change did not contain it. The only font change in this release is the profile font from 21 to 20 in PR 318.
- **Trusting the test results from the Mac build run** — The tests run in CI only. The Mac build proof is the build check plus the run on the real MacBook Air. We mark the CI result as not verified in the Mac pull request.

### Privacy and security

No privacy changes. We add no telemetry, no analytics and no network calls. The Mac fix swaps two certificate-count functions for the older macOS equivalents and does not change which certificates the program trusts. NOT verified: the tests run in CI only.

### How to install

**Before you start:**
- Windows x86_64, Linux, or a Mac (Intel with macOS 10.13 or later, or Apple chip through Rosetta 2).
- Downloads: Windows x86_64 installer, Linux `.deb`, `.rpm`, Arch package, macOS 10.13+ Intel .zip (the .pkg follows in the next release).

**Step 1:** Download the file for your system from the release page.
✓ The file is on your disk.

**Step 2:** Open the installer: setup.exe on Windows, the .deb/.rpm/Arch package on Linux, the .zip on a Mac (unzip, then double-click Install Gorilla OpenCode).
✓ The install finishes with no error.

**Step 3:** Check the version.
```
opencode --version
```
✓ The line `v0.1.180` appears.

**To go back:** Install 0.1.172 from its release page over this version.

### If something goes wrong

**The Mac run prints a ripgrep warning and a settings-copied note.**
Both lines appeared on the MacBook Air when we checked `--version` and the program still exited with code 0.
What to do: None needed.
Status: investigating

**The screen still looks cramped on a very small window.**
The sweep test covers sizes from 60x20 to 300x80. Smaller windows are not covered.
What to do: Enlarge the window to at least 60x20.
Status: deferred

### Common questions

**Q: Does the Mac version work on my old Mac?**
A: Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

**Q: Why did the 0.1.173 build crash on a Mac?**
A: The Go 1.26 toolchain calls a macOS 12 function. 0.1.180 replaces it with functions from macOS 10.13.

**Q: Why did start stop printing the model-list notes?**
A: The notes said "not checked yet" when nothing was wrong. Run `models doctor` or `/update` to see them.

**Q: Why is the font 20 and not 21?**
A: A 21 pt font left too little room on a 1920x1080 screen.

### Bottom line

This release fixes the four layout problems the owner found and the Mac crash. The dialog fits, the status bar spans the width, and a live token meter shows. The path to the fix was not clean. We shipped a first fix without reading its diff, tested three sizes instead of all, and turned main red twice. The render sweep found the real cause, and a sweep test now guards every screen and size. The Mac build runs on a real 10.13.6 machine, but the tests run in CI only, so we do not claim a full local test pass. Two more fixes went in before the build: PR 322 and PR 323 keep the tests from reading the settings of the machine that builds them, which had stopped the build. We also left a green PR waiting about 20 minutes before starting the build.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| The cut-off top came from the chat screen drawing too many rows | 📄 stated in input | the chat screen drew 1-2 more rows than the window at every size |
| The font change from 21 to 20 helps on a 1920x1080 screen | 🤖 model inference | *(none — model judgment)* |
| Start-up notes alarmed you when nothing was wrong | 🤖 model inference | *(none — model judgment)* |
| The ambiguous-width character caused the red test | 📄 stated in input | the ambiguous-width test reds main since PR 315 |
| The Mac fix does not change certificate trust | 🤖 model inference | *(none — model judgment)* |
| Rollback by installing 0.1.172 over this version works | 🤖 model inference | *(none — model judgment)* |
| The ripgrep warning is harmless | 🤖 model inference | exit 0; also printed a ripgrep warning |
| The Mac crash came from Go 1.26 calling a macOS 12 function | 📄 stated in input | Go 1.26, which calls a macOS 12 function |
| The first fix was declared done without reading its diff | 📄 stated in input | declared done without reading its diff |
| Reading symbols from the real Mac makes the check reliable | 🤖 model inference | *(none — model judgment)* |
| PR 317 title claimed work it did not contain | 📄 stated in input | claimed a font change and a full render test it did not contain |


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

### New in 0.1.180

- Installers (PRs 326, 329): Inno Setup `setup.exe` (per-user, Start menu + Desktop .lnk to conhost with the exe icon and AppUserModelID `org.gorilla.OpenCode`, PATH entry, clean uninstall); nfpm `.deb`/`.rpm`; Arch `makepkg`; macOS `.pkg`. `installers-proof.yml` installs each on a clean runner and requires every checklist item (`.github/scripts/require-checks.py`).
- Windows taskbar identity (PR 328): `cmd/install_windows.go` always uses conhost, never wt.exe; `appUserModelID` moved to an untagged file so the guard test vets on Linux.
- Linux dock (PR 327): `.desktop` has `Terminal=false` and `StartupWMClass=org.gorilla.OpenCode`; the launcher opens xterm/foot/kitty/alacritty with that class.
- Release pipeline (PR 331): `release-inputs.yml` builds on GitHub-hosted runners (windows-latest, ubuntu-latest, archlinux container); the self-hosted `fieldkit-release-inputs` runner and its spool are removed. macOS is `proof: local` on the MacBook Air.

### Summary

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

TUI root cause: the chat screen drew one or two more rows than the window height at every size, so the top rows scrolled off. PR 315 first addressed the symptoms (model-change dialog fit and scroll, full-width status bar with ellipsis path, live token meter) and tested three sizes. PR 316 replaced the ellipsis character with ASCII `...` because the ambiguous-width test turned main red. PR 317 added one layout plan, a reserved notification row and a sweep test. PR 318 added a render sweep of the real screens from 60x20 to 300x80 and changed the Windows Terminal profile font from 21 to 20. That sweep exposed the row overflow. PR 319 fixes it by clamping from the top. It also makes the model-change dialog name the provider once, put one unbreakable line per move, show the verdict first and put detail behind scrolling, with golden tests at 100x30, 80x24 and 240x60. PR 314 removes the "not checked yet" model-list notes (Gemini list, NIM default) from start; `models doctor` and `/update` still print them.

Mac root cause: the 2026-12-16 security bump moved the build to Go 1.26, whose crypto path imports `SecTrustCopyCertificateChain`, a macOS 12 symbol. The program crashed on a real MacBook Air (10.13.6) with `dyld: Symbol not found: _SecTrustCopyCertificateChain`, "built for Mac OS X 12.0". The old check looked for one symbol and reported OK. PR 320 patches the toolchain and replaces the check. PR 321 repairs the test that main ran against the new check.

Process failures, stated plainly: PR 315 was declared done without reading its diff and tested three sizes instead of all. Its character broke an existing test (PR 316). The title of PR 317 claimed a font change and a full render test that the change did not contain.

### Known alternatives considered

Not available in the source material.

### Architecture impact

Layout now comes from one layout plan that reserves the notification row and clamps the chat screen from the top, so no screen draws more rows than the window. The Mac build gains an invariant: every undefined import must appear in `scripts/macos1013-symbols.txt` and the minimum OS must be 10.13 or lower.

### Toolchain

```
Mac 10.13 build: Go 1.26.0 with a patched GOROOT copy, run through `fieldkit pipeline run gorilla-opencode --var version=0.1.180 --var git_ref=fix/mac1013-go126 --var mac_go=1.26 --only mac`. Go 1.24 still builds (the patch anchors are checked).
```

### Resource deltas

N/A - no binary size, RSS or cold start measurement in the source material.

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| ``scripts/build-darwin-legacy.sh`` | modified | Built with Go 1.26 unpatched and checked for one symbol, so the output linked `SecTrustCopyCertificateChain` and a minimum OS of 12.0. | Patches the Go 1.26 GOROOT copy: `SecTrustCopyCertificateChain` becomes `SecTrustGetCertificateCount` plus `SecTrustGetCertificateAtIndex`, and the linker minimum OS 12.0 becomes 10.13 (linker rebuilt from the patched copy). Checks every undefined import against the symbol list and requires minimum OS 10.13 or lower. |
| ``scripts/macos1013-symbols.txt`` | added | Not applicable. | Lists 141 symbols, each resolved with `dlsym` on the real MacBook Air (10.13.6), which has no `nm`. |
| ``internal/version/darwin_build_check_test.go`` | modified | Expected a `# Verify:` block from the old one-symbol check, so main went red after PR 320. | Fake Mach-O files carry `LC_SYMTAB` and `LC_BUILD_VERSION`. Cases cover a macOS 12 import and a minimum OS above 10.13, plus each failure on fake binaries. |
| `TUI layout code (file names not in the source material)` | modified | The chat screen drew one or two rows more than the window. The status bar stopped short and cut the path to `C:\Us`. The dialog cut off at the top and split words such as "sign-in". No live token meter. | One layout plan, reserved notification row, clamp from the top, full-width status bar with ASCII `...` path ellipsis, live token meter, dialog with provider once, unbreakable move lines, verdict first and scrolling detail. |
| `Windows Terminal profile (file name not in the source material)` | modified | Font size 21. | Font size 20 (PR 318). The smaller font for small screens that PR 317 named is not in that change. |
| `Start-up code and `models doctor` / `/update` (file names not in the source material)` | modified | `start` printed "not checked yet" notes for the Gemini list and the NIM default. | `start` prints none. `models doctor` and `/update` still print them. A test covers it. |
| ``internal/tui/main_test.go` (PR 323), `researchroute_test.go` (PR 322)` | added | TUI tests read the build machine's real loadout through XDG/HOME/APPDATA, so an owner setting (tool.research off) failed TestTheToolOffRefusalNamesTheRow during the release build. | TestMain points XDG_CONFIG/DATA/CACHE/STATE_HOME, HOME, USERPROFILE, APPDATA and LOCALAPPDATA at a temp dir before m.Run(), before the sync.Once loadout read. |

### Subsystem changes

**TUI:** PRs 315, 316, 317, 318 and 319: layout plan, row clamp, status bar, token meter, dialog format, render sweep from 60x20 to 300x80, golden tests at 100x30, 80x24 and 240x60.

**OTHER:** PR 314 changes start-up output. PRs 320 and 321 change the Mac 10.13 build and its check.

### Test coverage

- **Added:** Render sweep of the real screens from 60x20 to 300x80 (PR 318). Sweep test over every screen and size (PR 317). Golden tests at 100x30, 80x24 and 240x60 (PR 319). Test for the silent start (PR 314). Darwin build check cases for a macOS 12 import and minimum OS above 10.13 (PR 321).
- **Removed:** None stated in the source material.
- **Notes:** NOT verified locally: the tests run in CI only. Mac proof: the old broken binary fails the new check with `FAIL: minimum OS is 12.0.0, above 10.13 (the Air runs 10.13)`. The pipeline run for the Mac reports ok (go 1.26.0) and the check passes. On the MacBook Air (10.13.6), `/tmp/goc174 --version` prints `v0.1.180` with exit 0, plus a ripgrep warning and the settings-copied note.

### Security posture

No changes to telemetry, permissions or attack surface stated in the source material. The Mac patch swaps a macOS 12 certificate-chain call for the two older count and index calls.

### Deployment

**Prerequisites:**
- Windows x86_64 installer, Linux `.deb`, `.rpm`, Arch package, or macOS 10.13+ Intel .zip from the release page.

```bash
# fetch
# Expected: The package for your system is on disk.
# install
# Expected: The install finishes with no error.
# verify_active
opencode --version
# Expected: v0.1.180
```

**Rollback:**
  1. Install the 0.1.172 package for your system over this version.
     `null`

### Known issues

**[low]** The Mac run prints a ripgrep warning and a settings-copied note.
- Cause: Both lines appeared on the 10.13.6 MacBook Air run that exited 0. The source material does not name the cause.
- Remedy: None needed for the exit code.

**[low]** Windows smaller than 60x20 may still draw badly.
- Cause: The sweep covers 60x20 to 300x80 only.
- Remedy: Enlarge the window.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| The chat screen overflow was the real layout cause | 📄 stated in input | the chat screen drew 1-2 more rows than the window at every size |
| The Mac build check missed the problem because it checked one symbol | 📄 stated in input | it looked for one symbol only |
| No telemetry or permission change | 🤖 model inference | *(none — model judgment)* |
| Rollback by reinstalling 0.1.172 works | 🤖 model inference | *(none — model judgment)* |
| Go 1.24 still builds | 📄 stated in input | go1.24 still works (anchors are checked) |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*
