# 0.1.190: background commands, quota said once, complete exports, proven installers

**Version:** 0.1.190
**Date:** 2026-12-20

---

## Summary

Everything merged since 0.1.184; 0.1.185 to 0.1.189 were tagged but never published. New since the 0.1.187 tag: the quota reading is printed once and coloured by `quotaRedBelowPercent`, the speed footer drops whole words, and `release-inputs` takes the macOS files as optional.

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

See `git log v0.1.184..v0.1.190` for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `scripts/build-deb.sh` | modified | Shipped 128 px and larger icons. | Ships 16, 32, 48, 64, 128, 256, 512, 1024 px and scalable; the build gate checks every size. |
| `.github/workflows/installers-proof.yml` | modified | Built the wrong Debian package and failed on Windows and Arch. | Builds each real installer and installs it. |
| `.github/verify-candidate-install.ps1` | modified | Looked for the shortcut's AppUserModelID at one byte alignment. | Looks at both. |
| `internal/tui/tui.go` | modified | A quota reading went to the scrollback and to the footer, always red. | One place only; red when a share is under the threshold or the reading is an error. |
| `internal/config/config.go` | modified | No quota threshold. | `quotaRedBelowPercent`, default 10. |
| `internal/tui/components/chat/meterbar.go` | modified | The footer was truncated inside a word. | Whole words are dropped. |
| `.github/workflows/release-inputs.yml` | modified | Failed when the macOS files were missing. | Takes them when present. |

## Subsystem changes

**PACKAGING and TUI:** see above.

## Test coverage

- **Added:** tests for the quota line and the footer width; the installer proofs themselves (each checklist item is checked on disk).
- **Removed:** None.
- **Notes:** installers-proof is green on Windows, Debian, Arch and macOS for the last change (run 50592542325).

## Security posture

No changes.

## Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.190 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.190.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.190_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.190
```

**Rollback:**
  1. Install the 0.1.184 package.
     `sudo apt install ./gorilla-opencode_0.1.184_amd64.deb`

## Known issues

None known.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.184. | 📄 stated in input | git log v0.1.184..v0.1.190, PR 352 to 383 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*