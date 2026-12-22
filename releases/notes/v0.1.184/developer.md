# 0.1.184: refuse only real secrets under the data root, name the kind; neutral hook prefix

**Version:** 0.1.184
**Date:** 2026-12-18

---

## Summary

PR 350: `RefuseSensitiveRead` refused the whole data root with one reason. `allowedOwnFile` now lets through `cache/*-models.json`, `AGENTS.md` and `code-review-toolkit/*.md`; every other file is still refused and `ownDataReason` names its kind (sign-in file, settings with API keys, saved conversations). `HookRefusedPrefix` no longer attributes a hook refusal to the user.

## Known alternatives considered

A deny-list of secret files; rejected: an unknown new file would be readable. The allow-list fails closed.

## Architecture impact

None outside the read guard and the hook result text.

## Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

## Resource deltas

N/A

## Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/tools/sensitive.go` | modified | Whole data root refused with one reason. | Small allow-list of non-secret files; kind-specific reason for the rest. |
| `internal/llm/agent/hooks.go` | modified | Prefix "Refused by the user's before_tool hook". | Prefix "Refused by a before_tool hook". |

## Subsystem changes

**TOOLS:** Read guard for the program's own data folder.

## Test coverage

- **Added:** `internal/llm/tools/sensitive_owndata_test.go` and a mutation in `internal/forensics/testdata/mutations.yaml`.
- **Removed:** None.
- **Notes:** Hook tests compare against the constant.

## Security posture

No changes.

## Deployment

**Prerequisites:**
- The release asset for your system and `SHA256` from the release page

```bash
# fetch
gh release download v0.1.184 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.184.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.184_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.184
```

**Rollback:**
  1. Install the 0.1.183 package.
     `sudo apt install ./gorilla-opencode_0.1.183_amd64.deb`

## Known issues

**[low]** The agent is refused a file in the program folder that holds no secret.
- Cause: The file is not on the allow-list.
- Remedy: Copy it elsewhere, or report it so it is added.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| The old guard refused the whole data root. | 📄 stated in input | it holds this program's own provider API keys, sign-in tokens and conversations |
| Hook refusals were attributed to the user. | 📄 stated in input | Refused by the user's before_tool hook |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*