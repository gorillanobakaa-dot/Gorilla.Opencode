# 0.1.187: installers proven by a real install, Debian icons

**Version:** 0.1.187
**Date:** 2026-12-20

---

## Summary

Debian package gets the 16-64 px hicolor icons; installers-proof installs every installer for real; the Windows shortcut check reads both byte alignments.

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

See `git log 85cbc241..main` for the full diffs.

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `scripts/build-deb.sh` | modified | Shipped 128 px and larger icons. | Ships 16, 32, 48, 64, 128, 256, 512, 1024 px and scalable; the build gate checks every size. |
| `.github/workflows/installers-proof.yml` | modified | Built the wrong Debian package and failed on Windows and Arch. | Builds each real installer and installs it. |
| `.github/verify-candidate-install.ps1` | modified | Looked for the shortcut's AppUserModelID at one byte alignment. | Looks at both. |

## Subsystem changes

**PACKAGING:** see above.

## Test coverage

- **Added:** the installer proofs themselves (each checklist item is checked on disk).
- **Removed:** None.
- **Notes:** installers-proof is green on Windows, Debian, Arch and macOS for the last change (run 50592542325).

## Security posture

No changes.

## Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.187 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.187.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.187_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.187
```

**Rollback:**
  1. Install the 0.1.186 package.
     `sudo apt install ./gorilla-opencode_0.1.186_amd64.deb`

## Known issues

None known.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.186 (installer proof fixes, PR 372, 373, 374). | 📄 stated in input | git log 85cbc241..main, PR 372, 373, 374 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*