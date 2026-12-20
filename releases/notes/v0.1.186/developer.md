# 0.1.186: background commands, quiet terminal, repomap, privacy scrub

**Version:** 0.1.186
**Date:** 2026-12-20

---

## Summary

P148: bash background:true, bash_output, bash_stop; a foreground timeout moves the command to the background; quiet terminal (one live line, Enter on empty prompt expands the newest step); `-p -` and `--prompt-file`; pruning scales with the model window. P149: repomap on /help. PR 370: privacy scrub (scan 315 to 0).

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

See `git log 3e924c50..b6688c7b` for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/tools/` | modified | Timeout killed the command. | Moves to background; bash_output, bash_stop. |
| terminal UI | modified | Many lines per step. | One live line; Enter expands. |
| source tree | modified | Owner paths and names in tests and notes. | Scrubbed; scan 0. |

## Subsystem changes

**TOOLS, TUI, PRIVACY:** see above.

## Test coverage

- **Added:** tests with each P148/P149 change and the scrub marks.
- **Removed:** None.
- **Notes:** CI on main is green at b6688c7b.

## Security posture

No changes.

## Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.186 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.186.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.186_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.186
```

**Rollback:**
  1. Install the 0.1.185 package.
     `sudo apt install ./gorilla-opencode_0.1.185_amd64.deb`

## Known issues

None known.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.185. | 📄 stated in input | git log 3e924c50..b6688c7b, PR 370 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*