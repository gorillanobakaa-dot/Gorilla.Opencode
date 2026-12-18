# 0.1.182: one stream wrapper feeds the live meter for every provider; a dedicated plain-words speed bar

**Version:** 0.1.182
**Date:** 2026-12-18

---

## Summary

Root cause: only `openai.go` called `progressBegin`, `progressDelta` and `progressEnd`, so `provider.CurrentProgress()` stayed empty for Antigravity, Gemini, ChatGPT and Anthropic streams, and the G5.1 meter line showed only the tool name and the elapsed time. PR 338 adds `meterStream` in `internal/llm/provider/liveprogress.go`, which wraps every `baseProvider.StreamResponse` channel. PR 340 replaces the G5.1 meter line with a footer in `internal/tui/components/chat/meterbar.go`: a rolling 15 s TPS window, the exact rate from the provider's usage count at the end, and context tokens with the percent of the window. `/tps` toggles a detailed mode. PR 339 refreshes the README gallery.

## Known alternatives considered

Per-provider calls to the progress functions, as `openai.go` had. The commit chose one wrapper so that a new provider cannot omit it.

## Architecture impact

Every provider stream now passes through one goroutine in `meterStream`. The G5.1 meter line is removed; the footer is the only meter.

## Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

## Resource deltas

N/A

## Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/provider/liveprogress.go` | modified | Progress functions called by `openai.go` only. | `meterStream` wraps every stream, with `logging.RecoverPanic` in its goroutine. |
| `internal/llm/provider/provider.go` | modified | `StreamResponse` returns the client channel. | `StreamResponse` returns the `meterStream` channel. |
| `internal/tui/components/chat/meterbar.go` | modified | G5.1 meter line, empty without progress data. | Dedicated speed bar above the status bar (PR 343): `Writing speed: N tokens/s | Reading speed | First word after | AI memory used`, bold on a theme colour, idle reads 0, refresh once a second, working folder on the right; the final rate is one computation shared with the status bar; status bar grows to two rows for a long message. |
| `internal/commands/registry.go` | modified | No `/tps` or `/speed`. | `/speed` (alias `/tps`) toggles compact and detailed bar. |

## Subsystem changes

**TUI:** Speed bar replaces the G5.1 meter line; 0.1.181 (faint, jargon, wrong final figure) was never published.

**NETWORK:** Every provider stream reports token progress.

## Test coverage

- **Added:** `TestEveryProviderStreamFeedsTheLiveMeter`; `TestMeterBarStreamingToolAndFinished`; golden tests at 80, 120 and 160 columns.
- **Removed:** G5.1 meter line tests replaced.
- **Notes:** CI found four defects before merge: a goroutine without recover, the finished figure dropping the exact count, half-down rounding of the percent, and a deadlock in the stream test. PR 340 fixes all four.

## Security posture

No changes.

## Deployment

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

## Known issues

**[low]** The speed bar reads 0 with a custom endpoint.
- Cause: The endpoint sends no content deltas until the end.
- Remedy: The exact figure appears when the reply ends.

## Claim sources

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