# Gorilla OpenCode 0.1.181 — A live speed meter in the footer, for every provider

**Date:** 2026-12-18
**Previous version:** 0.1.180

---

## Why this release exists

In 0.1.180 the speed meter at the bottom of the screen stays empty with most providers. With Gemini 4 Carbon on Antigravity you see only `tool View 15s | elapsed 21s`, so you cannot tell a slow model from a stuck one. The cause: only the OpenAI-style connection reports its tokens to the meter. Antigravity, Gemini, ChatGPT and Anthropic never do. This release sends every provider through one shared counter and replaces the meter with one footer line, ported from the open-source `opencode-tps-meter` projects.

## What you will notice

**Speed while the AI writes**
- Before: No figure with Antigravity, Gemini, ChatGPT or Anthropic; only the elapsed time.
- After:  `~92.1 TPS | 18.5K (7%)`: tokens per second over the last 15 seconds, then how much of the model's memory the conversation uses.
- Affects: everyone

**Speed during a tool call**
- Before: The line shows only the tool name and the elapsed time.
- After:  The last speed stays on screen, dimmed.
- Affects: everyone

**Speed when the reply ends**
- Before: An estimate, or nothing.
- After:  The exact speed from the provider's own count; the `~` disappears.
- Affects: everyone

**Detail on demand**
- Before: No detailed view.
- After:  `/tps` shows the time to the first word, the time spent in tools, the cache hit rate and the speed of each helper agent.
- Affects: some users

**Pictures on the main page**
- Before: Screenshots about six months old.
- After:  Screenshots of the program as it is today.
- Affects: everyone

## Deliberately not done

- **A larger font for the footer line** — In a terminal every line uses the same font. The footer now sizes itself to the window and never cuts a figure; the font size itself is a setting of your terminal.
- **A Mac `.pkg` installer** — The Mac `.pkg` needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.180.

## Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

## How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.181-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.181_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.181`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.181-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.181`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.181-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.181`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.180 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

## If something goes wrong

**The footer shows `reading...` and no speed for a few seconds.**
The model is still reading your message; no words have arrived yet.
What to do: Wait for the first words; the speed appears with them.
Status: by design

**The speed has a `~` in front.**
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

This release makes the speed of the AI visible while it works, with every provider. You see whether a model is slow or stuck without guessing. The live figure is an estimate and turns exact when the reply ends. The footer uses your terminal's font, so a larger font is a terminal setting. Update from 0.1.180; the installer replaces it.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Only the OpenAI-style connection fed the meter. | 📄 stated in input | only one kind of connection (the OpenAI-style one) reported its tokens |
| The speed averages the last 15 seconds. | 📄 stated in input | average over the last 15 seconds |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*