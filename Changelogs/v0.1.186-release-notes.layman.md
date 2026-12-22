# Gorilla OpenCode 0.1.186 — Quiet terminal, long commands that keep running, and a privacy clean-up

**Date:** 2026-12-20
**Previous version:** 0.1.185

---

## Why this release exists

0.1.186 makes long runs calmer to watch and keeps the program's own source free of personal details. A long command no longer gets killed on a time limit: it moves to the background and you can ask for its output later.

## What you will notice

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

## Deliberately not done

- **A Mac `.pkg` installer** — It still needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.185.

## Privacy and security

No change in what the program sends: nothing. The source no longer carries personal paths or names.

## How to install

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

## If something goes wrong

**A command you expected to be stopped is still running.**
Since 0.1.186 a command past its limit moves to the background.
What to do: Ask the agent to stop it (bash_stop).
Status: by design

## Common questions

**Q: What is a background command?**
A: A command that keeps running while you carry on. Its output is read when you ask.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

## Bottom line

This release makes the session export complete and honest: you can copy from it, it shows how long each step took, and "failed" now means failed.

## Bottom line

A calmer terminal, commands that are no longer killed on a timer, and a source tree with no personal details.

## Claim sources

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