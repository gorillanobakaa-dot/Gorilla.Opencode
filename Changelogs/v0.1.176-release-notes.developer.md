# 0.1.176: real installers proven on install, taskbar and dock identity, GitHub-built releases; plus one layout plan with clamped chat rows, an ASCII ellipsis, and a Go 1.26 Mac 10.13 build with a full symbol check

**Version:** 0.1.176
**Date:** 2026-12-17

---

## New in 0.1.176

- Installers (PRs 326, 329): Inno Setup `setup.exe` (per-user, Start menu + Desktop .lnk to conhost with the exe icon and AppUserModelID `org.gorilla.OpenCode`, PATH entry, clean uninstall); nfpm `.deb`/`.rpm`; Arch `makepkg`; macOS `.pkg`. `installers-proof.yml` installs each on a clean runner and requires every checklist item (`.github/scripts/require-checks.py`).
- Windows taskbar identity (PR 328): `cmd/install_windows.go` always uses conhost, never wt.exe; `appUserModelID` moved to an untagged file so the guard test vets on Linux.
- Linux dock (PR 327): `.desktop` has `Terminal=false` and `StartupWMClass=org.gorilla.OpenCode`; the launcher opens xterm/foot/kitty/alacritty with that class.
- Release pipeline (PR 331): `release-inputs.yml` builds on GitHub-hosted runners (windows-latest, ubuntu-latest, archlinux container); the self-hosted `fieldkit-release-inputs` runner and its spool are removed. macOS is `proof: local` on the MacBook Air.

## Summary

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

TUI root cause: the chat screen drew one or two more rows than the window height at every size, so the top rows scrolled off. PR 315 first addressed the symptoms (model-change dialog fit and scroll, full-width status bar with ellipsis path, live token meter) and tested three sizes. PR 316 replaced the ellipsis character with ASCII `...` because the ambiguous-width test turned main red. PR 317 added one layout plan, a reserved notification row and a sweep test. PR 318 added a render sweep of the real screens from 60x20 to 300x80 and changed the Windows Terminal profile font from 21 to 20. That sweep exposed the row overflow. PR 319 fixes it by clamping from the top. It also makes the model-change dialog name the provider once, put one unbreakable line per move, show the verdict first and put detail behind scrolling, with golden tests at 100x30, 80x24 and 240x60. PR 314 removes the "not checked yet" model-list notes (Gemini list, NIM default) from start; `models doctor` and `/update` still print them.

Mac root cause: the 2026-12-16 security bump moved the build to Go 1.26, whose crypto path imports `SecTrustCopyCertificateChain`, a macOS 12 symbol. The program crashed on a real MacBook Air (10.13.6) with `dyld: Symbol not found: _SecTrustCopyCertificateChain`, "built for Mac OS X 12.0". The old check looked for one symbol and reported OK. PR 320 patches the toolchain and replaces the check. PR 321 repairs the test that main ran against the new check.

Process failures, stated plainly: PR 315 was declared done without reading its diff and tested three sizes instead of all. Its character broke an existing test (PR 316). The title of PR 317 claimed a font change and a full render test that the change did not contain.

## Known alternatives considered

Not available in the source material.

## Architecture impact

Layout now comes from one layout plan that reserves the notification row and clamps the chat screen from the top, so no screen draws more rows than the window. The Mac build gains an invariant: every undefined import must appear in `scripts/macos1013-symbols.txt` and the minimum OS must be 10.13 or lower.

## Toolchain

```
Mac 10.13 build: Go 1.26.0 with a patched GOROOT copy, run through `fieldkit pipeline run gorilla-opencode --var version=0.1.176 --var git_ref=fix/mac1013-go126 --var mac_go=1.26 --only mac`. Go 1.24 still builds (the patch anchors are checked).
```

## Resource deltas

N/A - no binary size, RSS or cold start measurement in the source material.

## Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| ``scripts/build-darwin-legacy.sh`` | modified | Built with Go 1.26 unpatched and checked for one symbol, so the output linked `SecTrustCopyCertificateChain` and a minimum OS of 12.0. | Patches the Go 1.26 GOROOT copy: `SecTrustCopyCertificateChain` becomes `SecTrustGetCertificateCount` plus `SecTrustGetCertificateAtIndex`, and the linker minimum OS 12.0 becomes 10.13 (linker rebuilt from the patched copy). Checks every undefined import against the symbol list and requires minimum OS 10.13 or lower. |
| ``scripts/macos1013-symbols.txt`` | added | Not applicable. | Lists 141 symbols, each resolved with `dlsym` on the real MacBook Air (10.13.6), which has no `nm`. |
| ``internal/version/darwin_build_check_test.go`` | modified | Expected a `# Verify:` block from the old one-symbol check, so main went red after PR 320. | Fake Mach-O files carry `LC_SYMTAB` and `LC_BUILD_VERSION`. Cases cover a macOS 12 import and a minimum OS above 10.13, plus each failure on fake binaries. |
| `TUI layout code (file names not in the source material)` | modified | The chat screen drew one or two rows more than the window. The status bar stopped short and cut the path to `C:\Us`. The dialog cut off at the top and split words such as "sign-in". No live token meter. | One layout plan, reserved notification row, clamp from the top, full-width status bar with ASCII `...` path ellipsis, live token meter, dialog with provider once, unbreakable move lines, verdict first and scrolling detail. |
| `Windows Terminal profile (file name not in the source material)` | modified | Font size 21. | Font size 20 (PR 318). The smaller font for small screens that PR 317 named is not in that change. |
| `Start-up code and `models doctor` / `/update` (file names not in the source material)` | modified | `start` printed "not checked yet" notes for the Gemini list and the NIM default. | `start` prints none. `models doctor` and `/update` still print them. A test covers it. |
| ``internal/tui/main_test.go` (PR 323), `researchroute_test.go` (PR 322)` | added | TUI tests read the build machine's real loadout through XDG/HOME/APPDATA, so an owner setting (tool.research off) failed TestTheToolOffRefusalNamesTheRow during the release build. | TestMain points XDG_CONFIG/DATA/CACHE/STATE_HOME, HOME, USERPROFILE, APPDATA and LOCALAPPDATA at a temp dir before m.Run(), before the sync.Once loadout read. |

## Subsystem changes

**TUI:** PRs 315, 316, 317, 318 and 319: layout plan, row clamp, status bar, token meter, dialog format, render sweep from 60x20 to 300x80, golden tests at 100x30, 80x24 and 240x60.

**OTHER:** PR 314 changes start-up output. PRs 320 and 321 change the Mac 10.13 build and its check.

## Test coverage

- **Added:** Render sweep of the real screens from 60x20 to 300x80 (PR 318). Sweep test over every screen and size (PR 317). Golden tests at 100x30, 80x24 and 240x60 (PR 319). Test for the silent start (PR 314). Darwin build check cases for a macOS 12 import and minimum OS above 10.13 (PR 321).
- **Removed:** None stated in the source material.
- **Notes:** NOT verified locally: the tests run in CI only. Mac proof: the old broken binary fails the new check with `FAIL: minimum OS is 12.0.0, above 10.13 (the Air runs 10.13)`. The pipeline run for the Mac reports ok (go 1.26.0) and the check passes. On the MacBook Air (10.13.6), `/tmp/goc174 --version` prints `v0.1.176` with exit 0, plus a ripgrep warning and the settings-copied note.

## Security posture

No changes to telemetry, permissions or attack surface stated in the source material. The Mac patch swaps a macOS 12 certificate-chain call for the two older count and index calls.

## Deployment

**Prerequisites:**
- Windows x86_64 installer, Linux `.deb`, `.rpm`, Arch package, or macOS 10.13+ Intel .pkg from the release page.

```bash
# fetch
# Expected: The package for your system is on disk.
# install
# Expected: The install finishes with no error.
# verify_active
opencode --version
# Expected: v0.1.176
```

**Rollback:**
  1. Install the 0.1.172 package for your system over this version.
     `null`

## Known issues

**[low]** The Mac run prints a ripgrep warning and a settings-copied note.
- Cause: Both lines appeared on the 10.13.6 MacBook Air run that exited 0. The source material does not name the cause.
- Remedy: None needed for the exit code.

**[low]** Windows smaller than 60x20 may still draw badly.
- Cause: The sweep covers 60x20 to 300x80 only.
- Remedy: Enlarge the window.

## Claim sources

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