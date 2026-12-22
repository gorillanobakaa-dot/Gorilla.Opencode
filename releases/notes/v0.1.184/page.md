## What this is

Gorilla OpenCode 0.1.184 lets the agent read ordinary files in the program's own folder again and tells the truth when it refuses one.
Files that hold your API keys, sign-ins and saved conversations stay refused, and the refusal now says which kind of file it is.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Update from 0.1.183; uninstall nothing first, the installer replaces it.

## Why this matters

In 0.1.183 the agent was refused harmless files, such as the model lists, with a reason that was not true, and a hook refusal was blamed on you.
A refusal that gives a false reason teaches the agent the wrong thing.

## Screenshots

From 0.1.183, taken by the owner: the agent reads source files, and the refusals this release corrects.

[![The agent reads source files, never secrets](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.184/docs/screenshots/gallery/v0183-agent-reads-source-not-secrets.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.184/docs/screenshots/gallery/v0183-agent-reads-source-not-secrets.png)

[![The speed bar matches the red line](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.184/docs/screenshots/gallery/v0183-speed-bar-matches.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.184/docs/screenshots/gallery/v0183-speed-bar-matches.png)

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### Why this release exists

In 0.1.183 the agent was refused every file in the program's own folder, even harmless ones such as the list of models or AGENTS.md, and the refusal said the file held API keys and sign-in tokens when it did not. A refusal from a hook was also blamed on you, as "the user's" hook. 0.1.184 refuses only the files that really hold secrets, names what kind of file it is, and no longer says you refused it.

### What you will notice

**Harmless files in the program folder**
- Before: Refused, for example the model lists and AGENTS.md.
- After:  The agent can read them.
- Affects: everyone

**Files that hold secrets**
- Before: Refused.
- After:  Still refused: settings with API keys, sign-in files and saved conversations.
- Affects: everyone

**The reason given**
- Before: Always said the file held API keys and sign-in tokens.
- After:  Names the real kind: a sign-in file, your settings with API keys, or your saved conversations.
- Affects: everyone

**Refusals from a hook**
- Before: Said "Refused by the user's before_tool hook".
- After:  Says "Refused by a before_tool hook": you did not refuse it.
- Affects: people who use hooks

### Deliberately not done

- **A Mac `.pkg` installer** — The Mac `.pkg` needs an uninstaller and a proof on a GitHub Mac machine first. This release ships the Mac `.zip`, like 0.1.183.

### Privacy and security

No change. The meter counts tokens on your computer and sends nothing anywhere.

### How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.184-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.184_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.184`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.184-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.184`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.184-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.184`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.183 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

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

PR 350: `RefuseSensitiveRead` refused the whole data root with one reason. `allowedOwnFile` now lets through `cache/*-models.json`, `AGENTS.md` and `code-review-toolkit/*.md`; every other file is still refused and `ownDataReason` names its kind (sign-in file, settings with API keys, saved conversations). `HookRefusedPrefix` no longer attributes a hook refusal to the user.

### Known alternatives considered

A deny-list of secret files; rejected: an unknown new file would be readable. The allow-list fails closed.

### Architecture impact

None outside the read guard and the hook result text.

### Toolchain

```
Go, built by the `gorilla-opencode` Fieldkit pipeline with `-tags toolbox`.
```

### Resource deltas

N/A

### Code changes

| File | Change | Old Behavior | New Behavior |
|------|--------|--------------|--------------|
| `internal/llm/tools/sensitive.go` | modified | Whole data root refused with one reason. | Small allow-list of non-secret files; kind-specific reason for the rest. |
| `internal/llm/agent/hooks.go` | modified | Prefix "Refused by the user's before_tool hook". | Prefix "Refused by a before_tool hook". |

### Subsystem changes

**TOOLS:** Read guard for the program's own data folder.

### Test coverage

- **Added:** `internal/llm/tools/sensitive_owndata_test.go` and a mutation in `internal/forensics/testdata/mutations.yaml`.
- **Removed:** None.
- **Notes:** Hook tests compare against the constant.

### Security posture

No changes.

### Deployment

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

### Known issues

**[low]** The agent is refused a file in the program folder that holds no secret.
- Cause: The file is not on the allow-list.
- Remedy: Copy it elsewhere, or report it so it is added.

### Claim sources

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
