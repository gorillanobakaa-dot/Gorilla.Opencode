## What this is

Gorilla OpenCode 0.1.182 shows how fast the AI is working, live, on a bright bar of its own above the footer.
It reads, in plain words: `Writing speed: 92 tokens/s | Reading speed: 1,200 tokens/s | First word after 8.4 s | AI memory used: 18.5K of 1M (2%)`. When nothing runs it reads `Writing speed: 0 tokens/s`.
It works with every provider: Antigravity, Gemini, ChatGPT, Anthropic, OpenRouter and the rest.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Download it. Update from 0.1.180; uninstall nothing first, the installer replaces it.

## Why this matters

In 0.1.180 the speed meter stayed empty with most providers, so you could not tell a slow model from a stuck one.
Now the figure moves while the AI writes, updates once a second without flashing, stays on screen during a tool call, and turns exact when the reply ends. 0.1.181 was built but never published: its line was faint, said TPS and disagreed with the red status bar.

## Screenshots

These pictures show 0.1.180, taken the day before this release. A picture of the new speed bar follows when 0.1.182 is installed.

[![The agent running two commands live, with its step list and the token line at the bottom](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-tool-calls-live.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-tool-calls-live.png)

[![The finished answer with the commands it ran and the first-word time](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-answer-with-tools.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-answer-with-tools.png)

[![The /usage panel: weekly and five-hour limits, in bananas](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-usage-quota-bars.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-usage-quota-bars.png)

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

In 0.1.180 the speed meter at the bottom of the screen stays empty with most providers. With Gemini 4 Carbon on Antigravity you see only `tool View 15s | elapsed 21s`, so you cannot tell a slow model from a stuck one. The cause: only the OpenAI-style connection reports its tokens to the meter. This release sends every provider through one shared counter and shows the speed on a bar of its own, in plain words and bright colours. 0.1.181 was built but never published: its speed line was faint, used the word TPS and disagreed with the red status bar. 0.1.182 fixes all three.

### What you will notice

**Speed while the AI writes**
- Before: No figure with Antigravity, Gemini, ChatGPT or Anthropic; only the elapsed time.
- After:  A bright bar above the footer: `Writing speed: 92 tokens/s | Reading speed: 1,200 tokens/s | First word after 8.4 s | AI memory used: 18.5K of 1M (2%)`, with the working folder at the right.
- Affects: everyone

**When nothing runs**
- Before: The speed line is empty or hidden.
- After:  The bar stays and reads `Writing speed: 0 tokens/s`.
- Affects: everyone

**Long messages**
- Before: System messages in the footer are cut off.
- After:  The footer grows to a second row so the whole message can be read.
- Affects: everyone

**Speed during a tool call**
- Before: The line shows only the tool name and the elapsed time.
- After:  The last speed stays on the bar, in the same bright colours.
- Affects: everyone

**Speed when the reply ends**
- Before: An estimate, or nothing.
- After:  The exact speed, the same figure as the red status bar; the word `about` disappears.
- Affects: everyone

**Detail on demand**
- Before: No detailed view.
- After:  `/speed` (or `/tps`) adds the time spent in tools, the cache hit rate and the speed of each helper agent.
- Affects: some users

**Pictures on the main page**
- Before: Screenshots about six months old.
- After:  Screenshots of the program as it is today.
- Affects: everyone

### Deliberately not done

- **A larger font for the speed bar** — In a terminal every line uses the same font size, set by your terminal. The speed gets a whole bar of its own in bold on a bright colour instead.
- **A Mac `.pkg` installer** — The Mac `.pkg` needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.180.

### Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.182-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.182_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.182`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.182-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.182`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.182-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.182`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.180 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

### If something goes wrong

**The bar shows `Writing speed: 0 tokens/s` for a few seconds after you send a request.**
The model is still reading your message; no words have arrived yet.
What to do: Wait for the first words; the speed appears with them.
Status: by design

**The speed starts with the word `about`.**
The figure is an estimate until the provider reports its exact count at the end of the reply.
What to do: None needed.
Status: by design

### Common questions

**Q: Do I have to turn the meter on?**
A: No. It is on by default. `/settings` turns it off.

**Q: What does `18.5K (7%)` mean?**
A: The conversation uses 18,500 tokens, which is 7% of what this model can hold at once.

**Q: Does the meter cost me quota?**
A: No. It only counts what the model already sends you.

### Bottom line

This release makes the speed of the AI visible while it works, with every provider. You see whether a model is slow or stuck without guessing. The live figure is an estimate and turns exact when the reply ends. The footer uses your terminal's font, so a larger font is a terminal setting. Update from 0.1.180; the installer replaces it.

### Claim sources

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

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

Root cause: only `openai.go` called `progressBegin`, `progressDelta` and `progressEnd`, so `provider.CurrentProgress()` stayed empty for Antigravity, Gemini, ChatGPT and Anthropic streams, and the G5.1 meter line showed only the tool name and the elapsed time. PR 338 adds `meterStream` in `internal/llm/provider/liveprogress.go`, which wraps every `baseProvider.StreamResponse` channel. PR 340 replaces the G5.1 meter line with a footer in `internal/tui/components/chat/meterbar.go`: a rolling 15 s TPS window, the exact rate from the provider's usage count at the end, and context tokens with the percent of the window. `/tps` toggles a detailed mode. PR 339 refreshes the README gallery.

### Known alternatives considered

Per-provider calls to the progress functions, as `openai.go` had. The commit chose one wrapper so that a new provider cannot omit it.

### Architecture impact

Every provider stream now passes through one goroutine in `meterStream`. The G5.1 meter line is removed; the footer is the only meter.

### Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

### Resource deltas

N/A

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/provider/liveprogress.go` | modified | Progress functions called by `openai.go` only. | `meterStream` wraps every stream, with `logging.RecoverPanic` in its goroutine. |
| `internal/llm/provider/provider.go` | modified | `StreamResponse` returns the client channel. | `StreamResponse` returns the `meterStream` channel. |
| `internal/tui/components/chat/meterbar.go` | modified | G5.1 meter line, empty without progress data. | Dedicated speed bar above the status bar (PR 343): `Writing speed: N tokens/s | Reading speed | First word after | AI memory used`, bold on a theme colour, idle reads 0, refresh once a second, working folder on the right; the final rate is one computation shared with the status bar; status bar grows to two rows for a long message. |
| `internal/commands/registry.go` | modified | No `/tps` or `/speed`. | `/speed` (alias `/tps`) toggles compact and detailed bar. |

### Subsystem changes

**TUI:** Speed bar replaces the G5.1 meter line; 0.1.181 (faint, jargon, wrong final figure) was never published.

**NETWORK:** Every provider stream reports token progress.

### Test coverage

- **Added:** `TestEveryProviderStreamFeedsTheLiveMeter`; `TestMeterBarStreamingToolAndFinished`; golden tests at 80, 120 and 160 columns.
- **Removed:** G5.1 meter line tests replaced.
- **Notes:** CI found four defects before merge: a goroutine without recover, the finished figure dropping the exact count, half-down rounding of the percent, and a deadlock in the stream test. PR 340 fixes all four.

### Security posture

No changes.

### Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.182 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.182.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.182_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.182
```

**Rollback:**
  1. Install the 0.1.180 package.
     `sudo apt install ./gorilla-opencode_0.1.180_amd64.deb`

### Known issues

**[low]** The speed bar reads 0 with a custom endpoint.
- Cause: The endpoint sends no content deltas until the end.
- Remedy: The exact figure appears when the reply ends.

### Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Only `openai.go` fed the meter. | 📄 stated in input | Only `openai.go` fed it before. |
| The footer is ported from opencode-tps-meter. | 📄 stated in input | Ported from floze-the-genius/opencode-tps-meter |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*
