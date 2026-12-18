## What this is

Gorilla OpenCode 0.1.183 makes the speed figures agree and tell the truth.
The bright speed bar and the red line under each answer now show the same writing speed, the time to the first word is measured for every answer, and long messages on the blue bar are shown in full.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Update from 0.1.182; uninstall nothing first, the installer replaces it.

## Why this matters

In 0.1.182 the two speed figures disagreed (119 and 248 tokens per second for the same answer), and with Gemini on Antigravity the red line showed speeds far too high, such as 977.9 tokens per second, because silent thinking was counted as writing.
A speed you cannot trust is worse than none.

## Screenshots

The speed bar in 0.1.182, taken by the owner; these are the figures this release corrects.

[![The speed bar while the AI reads your request, with the footer grown to two rows](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.183/docs/screenshots/gallery/v0182-speed-bar-reading.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.183/docs/screenshots/gallery/v0182-speed-bar-reading.png)

[![The speed bar and the red line disagreeing in 0.1.182: 97 against 267.2 tokens per second](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.183/docs/screenshots/gallery/v0182-speed-bar-short-answer.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.183/docs/screenshots/gallery/v0182-speed-bar-short-answer.png)

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

In 0.1.182 the bright speed bar and the red line under each answer gave different speeds for the same answer, for example 119 and 248 tokens per second, and the time to the first word kept growing from one answer to the next. With Gemini on Antigravity the red line also showed speeds that were far too high, such as 977.9 tokens per second, because the thinking the model does silently before its first word was counted as writing. Long messages on the blue bar were cut short. 0.1.183 fixes all of this.

### What you will notice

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

### Deliberately not done

- **A Mac `.pkg` installer** — The Mac `.pkg` needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.182.

### Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

### How to install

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

This release makes the speed figures agree and tell the truth: the speed bar and the red line show the same number, the first-word time is measured for every answer, and long messages can be read in full.

### Claim sources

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

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### Summary

Three faults in 0.1.182, all from owner screenshots. (1) PR 345: `progressDelta` counted one token per streamed chunk; Antigravity chunks hold about 40 tokens, so the live figure read about 40x low. `progressDeltaN` now estimates tokens from text length (4 characters per token). (2) PR 347: the finished speed-bar figures came from their own computation and the first-word time was not reset per reply; they now come from the reply's `message.Speed`, the same record as the red line. (3) PR 347: `geminiUsage` counted thoughts in `OutputTokens` without setting `ReasoningTokens`, and the red line divided silent thinking by the visible stream time (977.9 tok/s). `ReasoningTokens` is now set, `streamClock` records `ThinkingStreamed`, and `Speed.TokensPerSecond` uses `WrittenTokens`. Long status messages wrap over up to 4 rows.

### Known alternatives considered

Keep two computations and reconcile them; rejected: one source cannot disagree with itself.

### Architecture impact

`message.Speed` is the single source of the finished speed; new JSON field `thinking_streamed`.

### Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

### Resource deltas

N/A

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/provider/liveprogress.go` | modified | One token per streamed chunk. | Tokens estimated from chunk length. |
| `internal/tui/components/chat/meterbar.go` | modified | Finished figures from its own span; first word not reset. | Finished figures from the reply's `message.Speed`. |
| `internal/message/speed.go` | modified | Speed counts all output tokens. | `WrittenTokens` leaves out silent thinking. |
| `internal/llm/provider/gemini_usage.go` | modified | `ReasoningTokens` unset. | `ReasoningTokens` = thoughts. |
| `internal/tui/components/core/status.go` | modified | Long message cut on its extra row. | Wrapped over up to 4 rows. |

### Subsystem changes

**TUI:** Speed bar and red line share one source; status messages wrap.

**NETWORK:** Gemini usage reports reasoning tokens.

### Test coverage

- **Added:** `TestLiveSpeedCountsTokensNotPieces`, `TestDeltaTokens`, `TestSilentThinkingIsNotWritingSpeed`, `TestStreamedThinkingCountsAsWriting`, `TestLongStatusMessageWrapsInFull`, `TestVeryLongStatusMessageStopsAtMaxRows`.
- **Removed:** None.
- **Notes:** Gemini usage test now expects `ReasoningTokens: 700`.

### Security posture

No changes.

### Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.183 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.183.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.183_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.183
```

**Rollback:**
  1. Install the 0.1.182 package.
     `sudo apt install ./gorilla-opencode_0.1.182_amd64.deb`

### Known issues

**[low]** The speed bar reads 0 with a custom endpoint.
- Cause: The endpoint sends no content deltas until the end.
- Remedy: The exact figure appears when the reply ends.

### Claim sources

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

*Auto-generated DITA-structured technical release notes.*
