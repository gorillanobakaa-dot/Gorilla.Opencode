# Gorilla OpenCode 0.1.185 — Session export you can copy from and trust, and honest tool results

**Date:** 2026-12-19
**Previous version:** 0.1.184

---

## Why this release exists

The owner tested 0.1.184 and found small faults that made a bad run hard to understand. 0.1.185 fixes them: the session export is complete and can be copied from, steps that worked are no longer called "failed", long commands get a longer time limit, and an error from a hook names the hook.

## What you will notice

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

## Deliberately not done

- **A Mac `.pkg` installer** — It still needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.184.

## Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

## How to install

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

## If something goes wrong

**An old exported session has no `.jsonl` file or times.**
Only exports made with 0.1.185 or later carry them.
What to do: Export the session again.
Status: by design

## Common questions

**Q: What is the `.jsonl` file?**
A: The same session in a form other programs can read, one line per event. You can ignore it.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

## Bottom line

This release makes the session export complete and honest: you can copy from it, it shows how long each step took, and "failed" now means failed.

## Claim sources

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