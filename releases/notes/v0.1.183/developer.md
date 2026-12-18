# 0.1.183: one speed source for the speed bar and the red line; silent thinking excluded; status messages wrap

**Version:** 0.1.183
**Date:** 2026-12-18

---

## Summary

Three faults in 0.1.182, all from owner screenshots. (1) PR 345: `progressDelta` counted one token per streamed chunk; Antigravity chunks hold about 40 tokens, so the live figure read about 40x low. `progressDeltaN` now estimates tokens from text length (4 characters per token). (2) PR 347: the finished speed-bar figures came from their own computation and the first-word time was not reset per reply; they now come from the reply's `message.Speed`, the same record as the red line. (3) PR 347: `geminiUsage` counted thoughts in `OutputTokens` without setting `ReasoningTokens`, and the red line divided silent thinking by the visible stream time (977.9 tok/s). `ReasoningTokens` is now set, `streamClock` records `ThinkingStreamed`, and `Speed.TokensPerSecond` uses `WrittenTokens`. Long status messages wrap over up to 4 rows.

## Known alternatives considered

Keep two computations and reconcile them; rejected: one source cannot disagree with itself.

## Architecture impact

`message.Speed` is the single source of the finished speed; new JSON field `thinking_streamed`.

## Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

## Resource deltas

N/A

## Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/provider/liveprogress.go` | modified | One token per streamed chunk. | Tokens estimated from chunk length. |
| `internal/tui/components/chat/meterbar.go` | modified | Finished figures from its own span; first word not reset. | Finished figures from the reply's `message.Speed`. |
| `internal/message/speed.go` | modified | Speed counts all output tokens. | `WrittenTokens` leaves out silent thinking. |
| `internal/llm/provider/gemini_usage.go` | modified | `ReasoningTokens` unset. | `ReasoningTokens` = thoughts. |
| `internal/tui/components/core/status.go` | modified | Long message cut on its extra row. | Wrapped over up to 4 rows. |

## Subsystem changes

**TUI:** Speed bar and red line share one source; status messages wrap.

**NETWORK:** Gemini usage reports reasoning tokens.

## Test coverage

- **Added:** `TestLiveSpeedCountsTokensNotPieces`, `TestDeltaTokens`, `TestSilentThinkingIsNotWritingSpeed`, `TestStreamedThinkingCountsAsWriting`, `TestLongStatusMessageWrapsInFull`, `TestVeryLongStatusMessageStopsAtMaxRows`.
- **Removed:** None.
- **Notes:** Gemini usage test now expects `ReasoningTokens: 700`.

## Security posture

No changes.

## Deployment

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

## Known issues

**[low]** The speed bar reads 0 with a custom endpoint.
- Cause: The endpoint sends no content deltas until the end.
- Remedy: The exact figure appears when the reply ends.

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

*Auto-generated DITA-structured technical release notes.*