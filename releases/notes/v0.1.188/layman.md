# Gorilla OpenCode 0.1.188 — A calmer screen, complete exports, proven installers

**Date:** 2026-12-20
**Previous version:** 0.1.184 (0.1.185, 0.1.186 and 0.1.187 were never published; everything in them is here)

---

## Why this release exists

The owner tested 0.1.184 and found faults that made a long run hard to follow. 0.1.188 gathers every fix made since then: long commands are no longer stopped, the screen says things once, exported sessions are complete, and the installers are installed for real before a release.

## What you will notice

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

## Deliberately not done

- **Signed installers** — Windows and macOS may still warn about an unknown publisher. The SHA-256 list on the release page is the way to check a file.

## Privacy and security

No change in what the program sends: nothing.

## How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.188-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.188_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.188`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.188-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.188`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.188-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.188`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.184 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

## If something goes wrong

**The Windows or Linux installer does not start.**
The file may be damaged by the download.
What to do: Check the SHA-256 of the file against the release page, then download it again.
Status: none known

## Common questions

**Q: What does "proven by a real install" mean?**
A: A machine with nothing on it installed the file, and the shortcuts, icons, menu entry and removal were looked at on disk.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

## Bottom line

A calmer screen, long commands that finish, complete exports, and installers that were installed before they reach you.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.184 are those listed above. | 📄 stated in input | git log v0.1.184..main, PR 352 to 378 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*