# 0.1.194: no shadowed installs, word-wrapped banner, root files in the find tree

**Version:** 0.1.194
**Date:** 2026-12-24

---

## Summary

Everything merged since 0.1.191 (PR 330, 390, 392, 393 and 397). 0.1.192 is tagged but was never published: its install proof was red. On systems where `/bin` is a link to `/usr/bin`, `no-shadow.sh` took the new program for an old copy and renamed it, and under apt it did not look in `/usr/local/bin`. 0.1.194 compares the files themselves (`-ef`), names `/usr/local/bin`, and its proof plants an old copy first. 0.1.193 is tagged and was not published either: its `.deb` and `.rpm` stopped at install, because `no-shadow.sh` runs under `set -e` and `ls` fails where `/Users` does not exist. The request check had proven `build-deb.sh`, while a release uses `build-packages-nfpm.py`; `installers-proof` now installs the packages of that script in clean Debian and Fedora containers. `internal/shadow` finds other copies of `gorilla-opencode` on PATH and in the usual per-user folders. The program prints one line to stderr at start when the first copy on PATH is a different version, and `doctor` lists all copies. Every installer renames older copies to `<name>.replaced-by-<version>` and deletes nothing. The session banner wraps at spaces (`ansi.Wrap`) where it used `MaxWidth`. `find` with `view: tree` names the files directly in the root, which `pfind` only counts. `internal/words` holds the texts of the start-up screens, the permission dialog and some notices in five languages; English is the default.

## Known alternatives considered

Deleting older copies was rejected: the files belong to the person, so they are renamed. Choosing the language from `LANG` or `LC_ALL` was rejected: only `FIELDKIT_LANG` or the choice kept by Fieldkit is read. Returning a failed bash command as an error result was tried in this range and reverted before the merge, so it is not in this release.

## Architecture impact

One new package reads PATH at start (`internal/shadow`), and one holds screen texts (`internal/words`). Session data is unchanged.

## Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit emerge recipe with `-tags toolbox`.
```

## Resource deltas

N/A

## Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/shadow/shadow.go` | added | No check for other copies. | Finds copies on PATH and in per-user folders; one warning line at start. |
| `cmd/doctor.go` | modified | No list of copies. | A section named Copies of this program. |
| `packaging/no-shadow.sh` | added | An older copy earlier on PATH kept starting. | Shared by the .deb, .rpm, Arch and Mac installers: renames older copies on PATH, in /usr/local/bin and in per-user folders, and logs each move. |
| `packaging/windows/gorilla-opencode.iss` | modified | The same defect on Windows. | `MoveAsideOlderCopies` runs at the start of the install step. |
| `internal/tui/components/chat/banner.go` | modified | Banner lines cut at the window edge. | Lines wrap at spaces. |
| `internal/llm/tools/find.go` | modified | Root files counted, not named, in the tree view. | `appendDirectRootFiles` lists them, up to the limit of the call. |
| `internal/words/words.go` | added | Texts only in the code. | English in the code; es, it, pt and ro from embedded tables when chosen in Fieldkit. |

## Subsystem changes

**TUI:** banner wrap; texts of start-up screens, permission dialog and notices go through `internal/words`

**OTHER:** installers: older copies moved aside on every system; tools: complete tree view

## Test coverage

- **Added:** tests of `internal/shadow` (search, installer scripts, `no-shadow.sh`), `banner_test.go` at 80 and 60 columns, `find_direct_files_test.go`, `words_test.go`.
- **Removed:** None.
- **Notes:** Install proofs run on Windows, Debian, RPM, Arch and macOS for the release tag.

## Security posture

No new network calls. At start the program runs `--version` of the first copy on PATH when that is not itself; `doctor` does so for every copy it finds.

## Deployment

**Prerequisites:**
- The release asset for your system and SHA256SUMS from this page

```bash
# fetch
gh release download v0.1.194 -R gorillanobakaa-dot/Gorilla.Opencode
# Expected: The installers in the current folder.
# verify
sha256sum -c SHA256SUMS-v0.1.194.txt --ignore-missing
# Expected: OK for each file.
# install
sudo apt install ./gorilla-opencode_0.1.194_amd64.deb
# Expected: The package installs.
# verify_active
gorilla-opencode --version
# Expected: 0.1.194
```

**Rollback:**
  1. Install the 0.1.191 package.
     `sudo apt install --allow-downgrades ./gorilla-opencode_0.1.191_amd64.deb`

## Known issues

**[low]** A copy that is in use during a Windows install is not renamed.
- Cause: Windows does not let a running file be renamed in every case; the setup log says so.
- Remedy: Close the program and run the setup again.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes merged since 0.1.191. | 📄 stated in input | git log v0.1.191..main, PR 330, 390, 392, 393, 397 |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated DITA-structured technical release notes.*