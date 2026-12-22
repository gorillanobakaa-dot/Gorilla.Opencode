# 0.1.191: served-model line, Nano Banana filtered, and everything merged since 0.1.184

**Version:** 0.1.191
**Date:** 2026-12-20

---

## Summary

Everything merged since 0.1.184 (PR 352 to 387). 0.1.185 to 0.1.189 are tagged but unpublished, and 0.1.191 supersedes 0.1.190. New in 0.1.191: `message.Speed` keeps `Served`, which is Gemini's `modelVersion` from the response, and `Summary()` appends `answered by MODEL`. Before this, the program used the field only for pricing. `AntigravityRow.Usable()` rejects `nano-banana` ids, because a one-word probe of every listed legacy model on 2026-12-20 got answers from nine models and HTTP 400 (`max_output_tokens is not supported`) from `gemini-nano-banana-3`. `.github/fieldkit-release.yaml` names the page headline. Earlier in the range: P149 (parallel reads, `/rewind` checkpoints, `stream-json`, `repomap`), P148 (background bash, quiet terminal, window-scaled pruning, `-p -`/`--prompt-file`), P146 (complete export), P145 (tool faults), P54 (Mac .pkg, installer proofs), G17.14 (quota once, narrow footer).

## Known alternatives considered

Hiding all legacy Gemini models was rejected: the backend lists them and nine answered a live probe. A static block list was rejected for the same reason; the filter names only the id family that never answers.

## Architecture impact

`message.Speed` gains an optional JSON field `served`; older sessions read unchanged. `internal/checkpoint` stores file copies in the session database (64 MiB per session cap).

## Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit emerge recipe with `-tags toolbox`.
```

## Resource deltas

N/A

## Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/message/speed.go` | modified | No record of the served model. | `Served` field; `Summary()` ends with `answered by MODEL` when the server reported one. |
| `internal/llm/agent/speed.go` | modified | `modelVersion` used only by `callCost`. | `streamClock.speed` copies `TokenUsage.ModelVersion` into `Served`. |
| `internal/llm/models/antigravity_refresh.go` | modified | `gemini-nano-banana-3` passed `Usable()` (it has an output budget). | Ids containing `nano-banana` are rejected. |
| `internal/checkpoint/checkpoint.go` | added | No undo. | Copies before write/edit/patch; `/rewind [step]` restores. |
| `internal/llm/agent/parallel_reads.go` | added | Read tools ran serially. | Up to four read-only calls at once, results in request order. |
| `internal/llm/tools/repomap.go` | added | No code map. | Deferred `repomap` tool, go/ast for Go and a regex per language for the others, cached by mtime. |
| `internal/streamjson/streamjson.go` | added | Only `text` and `json` output. | `-f stream-json`: one JSON line per event, last `done`. |
| `internal/llm/tools/bash_background.go, internal/llm/tools/bgjob/` | added | A foreground timeout killed the command. | It moves to the background; `bash_output`, `bash_stop`. |
| `internal/tui/tui.go` | modified | Quota printed to scrollback and footer, always red. | Once; red under `quotaRedBelowPercent` (default 10). |
| `internal/tui/components/chat/meterbar.go` | modified | Footer truncated inside a word. | Whole words dropped. |
| `scripts/build-packages-nfpm.py` | modified | Icons from 128 px. | 16 to 1024 px. |
| `.github/verify-candidate-install.*` | modified | No `no_shadow_copy` item. | Proves the installed program is the only one on PATH, on every system. |
| `packaging/macos/*` | added | No .pkg. | A .pkg written on the compile machine, with an uninstaller. |
| `.github/fieldkit-release.yaml` | modified | No headline, so Fieldkit's tagline was used. | `headline` and `who_for` for this project. |

## Subsystem changes

**TUI:** served-model suffix, quota once, narrow footer, quiet background line, Enter-on-empty expand

**OTHER:** agent: parallel reads, checkpoints, pruning by window; packaging: Mac .pkg, icon sizes, install proofs

## Test coverage

- **Added:** `TestSummaryNamesTheModelTheServerSaysAnswered`, `TestTheSpeedKeepsTheServedModel`, `TestBuildDropsTheImageOnlyNanoBanana`, checkpoint, parallel-read, repomap and stream-json tests, `checklist_pins_agree.py` and `workflow_files_tracked.py` self-tests.
- **Removed:** None.
- **Notes:** Install proofs run on Windows, Debian, RPM, Arch and macOS for the release tag.

## Security posture

No new network calls. Checkpoint copies stay in the local session database.

## Deployment

**Prerequisites:**
- The release asset for your system and SHA256SUMS from this page

```bash
# fetch
gh release download v0.1.191 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.191.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.191_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.191
```

**Rollback:**
  1. Install the 0.1.184 package.
     `sudo apt install --allow-downgrades ./gorilla-opencode_0.1.184_amd64.deb`

## Known issues

**[low]** No `answered by` part under an answer.
- Cause: The provider does not send a model version (only Gemini responses carry `modelVersion`).
- Remedy: None needed; nothing is guessed.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.184. | 📄 stated in input | git log v0.1.184..v0.1.191, PR 352 to 387 |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*