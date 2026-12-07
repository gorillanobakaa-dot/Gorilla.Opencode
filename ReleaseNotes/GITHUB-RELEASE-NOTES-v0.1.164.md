# Gorilla OpenCode 0.1.164: every quota meter, and peer messages drawn apart

**`/usage` now shows one meter for every limit the backend reports, and a missing reading says unknown instead of 0%.**

## What is this program?

Gorilla OpenCode is a program you talk to by typing. You write what you want in
ordinary words, and an AI does the work: it opens files on your computer, runs
commands, reads what they print, and tells you what it found.

It is free and has no account of its own. You choose which AI it uses: one on
your own computer, or one from a company you have a key or sign-in for.

## Should you download this version?

**Yes, if you use it every day.** The usage meters are complete and messages from other sessions are easier to read.

**Know before you update:** the Windows program is still not signed.

## Why this matters to you

You see how much of each limit is left, and you are never told 0% when the real answer is unknown.

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### What this is

Quota meters that show every limit, and a clearer display of messages from other sessions.

### Should you download it?

Yes, if you use Gorilla OpenCode. Nothing you have set up is removed.

### Why this matters

- `/usage` shows the exact time left until each meter resets ("resets in 4h 59m" for the five-hour meter, "resets in 3d 15h" for a weekly one), the same way for every provider. Where the backend sends no reset time (a full, unused meter) none is shown, never a guess.
- `/usage` shows one quota meter for each limit the backend reports, including the Ultra-only one.
- A reading that is missing is shown as unknown, not as 0%; a model with no meter says why.
- Messages from other sessions (peers) are drawn as their own block with a header, apart from what you typed, and are never passed to the AI as your words.
- Every theme and the status bar now reach WCAG AA contrast, with tests.
- Peers work when the state folder path is long (shorter socket path).
- A debug line shows the reasoning effort that was sent.

### What was NOT checked

- The meters were tested against recorded readings, not a live account.
- The Windows program is unsigned.

---

## Screenshots

These two pictures are drawn by the program's own panel code from a recorded sample reading, with the example address user@example.com. They are not a live account.

[![Gorilla OpenCode v0.1.164 usage panel showing the five-hour meter resets in 4h 59m, the weekly meter resets in 3d 15h, and full unused meters with no reset time](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.164/docs/screenshots/gallery/v0164-usage-reset-countdown.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.164/docs/screenshots/gallery/v0164-usage-reset-countdown.png)

[![Gorilla OpenCode v0.1.164 a peer session message drawn as its own block with a header, apart from typed text, and the display only copy of Zero traffic](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.164/docs/screenshots/gallery/v0164-peer-block-apart.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.164/docs/screenshots/gallery/v0164-peer-block-apart.png)

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

- usage: the countdown comes from the backend's own reset field through one formatter, `quota.ResetIn` (rounds up; under a day `4h 59m`, from a day `3d 15h`); no reset field means no text; tests cover both (replaces "resets today" and floor-to-days)
- usage: one quota meter per backend bucket (Ultra-only included); missing reading is unknown, not 0%; unmapped models say why (PR #87)
- peers: short socket path for a long state folder; debug line with the effort sent (PR #86)
- tui: peer messages are their own entry, drawn apart; display-only copy of Zero's traffic, never queued for the AI; every theme pair and the status bar reach WCAG AA (PR #88)
- range `v0.1.163..origin/main` (PRs #86-#88)

### Security posture

No new network channel and no telemetry.

### Deployment

```
gorilla-opencode --version
# Expected: v0.1.164
```

### Not verified

- No live-account run of the meters; CI ran the tests on Linux and Windows.

### Known issues

- The Windows exe is unsigned.

---

The table below is generated from the source as it is now, not as it was in v0.1.164: `gorilla-web` was added after v0.1.172.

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
