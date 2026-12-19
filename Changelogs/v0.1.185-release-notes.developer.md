# 0.1.185: P145 tool faults and P146 complete session export

**Version:** 0.1.185
**Date:** 2026-12-19

---

## Summary

PR 364 (P145): view offset past the end, empty edit, bash timeout (message reports the real exit state), hook error detail names the hook, session title, export copy. PR 365 (P146): session export with a `.jsonl` twin, per-call context, app events, hooks, tool clocks, header, tokens and cost, one copy of each result.

## Known alternatives considered

None: these are fixes to existing behaviour.

## Architecture impact

None outside the tool layer and the session export.

## Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

## Resource deltas

N/A

## Code changes

See PR 364 and PR 365 on GitHub for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/tools/` | modified | Tool faults reported as failed. | Truthful results and messages. |
| session export | modified | One file, no clocks. | `.jsonl` twin, clocks, header, tokens and cost. |

## Subsystem changes

**TOOLS, EXPORT:** see above.

## Test coverage

- **Added:** tests in PR 364 and PR 365.
- **Removed:** None.
- **Notes:** CI on main is green at da89c4e8.

## Security posture

No changes.

## Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.185 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.185.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.185_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.185
```

**Rollback:**
  1. Install the 0.1.184 package.
     `sudo apt install ./gorilla-opencode_0.1.184_amd64.deb`

## Known issues

None known.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Fixes merged since 0.1.184. | 📄 stated in input | PR 364, PR 365 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*