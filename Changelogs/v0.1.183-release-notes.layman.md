# Gorilla OpenCode 0.1.183 — Speed figures you can trust, and system messages you can read in full

**Date:** 2026-12-18
**Previous version:** 0.1.182

---

## Why this release exists

In 0.1.182 the bright speed bar and the red line under each answer gave different speeds for the same answer, for example 119 and 248 tokens per second, and the time to the first word kept growing from one answer to the next. With Gemini on Antigravity the red line also showed speeds that were far too high, such as 977.9 tokens per second, because the thinking the model does silently before its first word was counted as writing. Long messages on the blue bar were cut short. 0.1.183 fixes all of this.

## What you will notice

**Speed when an answer ends**
- Before: The speed bar and the red line disagree (119 vs 248 tokens/s).
- After:  Both show the same figure, taken from the same measurement.
- Affects: everyone

**Time to the first word**
- Before: Kept growing from one answer to the next (22.0 s for an answer that started in 6.5 s).
- After:  Measured again for every answer.
- Affects: everyone

**Speed with Gemini on Antigravity**
- Before: Far too high (977.9 tokens/s): silent thinking counted as writing.
- After:  Only the words written while you watch count toward the writing speed.
- Affects: Gemini and Antigravity users

**Long messages on the blue bar**
- Before: Cut off with `...`.
- After:  Wrapped over up to four rows, every word kept.
- Affects: everyone

## Deliberately not done

- **A Mac `.pkg` installer** — The Mac `.pkg` needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.182.

## Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

## How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.183-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.183_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.183`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.183-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.183`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.183-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.183`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.182 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

## If something goes wrong

**The bar shows `Writing speed: 0 tokens/s` for a few seconds after you send a request.**
The model is still reading your message; no words have arrived yet.
What to do: Wait for the first words; the speed appears with them.
Status: by design

**The speed starts with the word `about`.**
The figure is an estimate until the provider reports its exact count at the end of the reply.
What to do: None needed.
Status: by design

## Common questions

**Q: Do I have to turn the meter on?**
A: No. It is on by default. `/settings` turns it off.

**Q: What does `18.5K (7%)` mean?**
A: The conversation uses 18,500 tokens, which is 7% of what this model can hold at once.

**Q: Does the meter cost me quota?**
A: No. It only counts what the model already sends you.

## Bottom line

This release makes the speed figures agree and tell the truth: the speed bar and the red line show the same number, the first-word time is measured for every answer, and long messages can be read in full.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Gemini usage counted silent thinking as output without marking it as thinking. | 📄 stated in input | OutputTokens:    candidates + thoughts, |
| The live count took one token per streamed piece. | 📄 stated in input | p.Generated++ |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*