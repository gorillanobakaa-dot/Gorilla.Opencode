# Gorilla OpenCode 0.1.187 — Installers proven by a real install

**Date:** 2026-12-20
**Previous version:** 0.1.186

---

## Why this release exists

0.1.187 changes how releases are proven, not what the program does. Every installer (Windows, Debian, Arch, Mac) is now installed for real on a clean machine and checked on disk before a release; that proof found the Debian package missing its small icons, and it is fixed.

## What you will notice

**Debian and Ubuntu menu icon**
- Before: The `.deb` carried only the large icons, so small menus and docks could show a blank icon.
- After:  The package carries the 16, 32, 48, 64, 128, 256 pixel and scalable icons.
- Affects: people on Debian and Ubuntu

**Installers proven before release**
- Before: Installers were built but not installed anywhere before the release page went up.
- After:  Each one is installed on a clean machine and its shortcuts, icons, menu entry and clean removal are checked.
- Affects: everyone who installs it

**The program itself**
- Before: Same as 0.1.186.
- After:  Same as 0.1.186.
- Affects: nobody

## Deliberately not done

- **New program features** — None. The program is the same as 0.1.186.

## Privacy and security

No change in what the program sends: nothing.

## How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from the release page

**Step 1:** On Windows, download `gorilla-opencode-0.1.187-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the `.deb` and install it.
```
sudo apt install ./gorilla-opencode_0.1.187_amd64.deb
```
✓ `gorilla-opencode --version` prints `0.1.187`.

**Step 3:** On Fedora, download the `.rpm` and install it.
```
sudo dnf install ./gorilla-opencode-0.1.187-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints `0.1.187`.

**Step 4:** On Arch, download the `.pkg.tar.zst` and install it.
```
sudo pacman -U gorilla-opencode-0.1.187-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints `0.1.187`.

**Step 5:** On a Mac, download the `.zip`, unzip it and double-click `Install Gorilla OpenCode`. No password is needed.
✓ The installer prints DONE and the icon is on the Desktop.

**To go back:** Install the 0.1.187 file from its release page the same way. On a Mac, double-click `Undo Gorilla OpenCode` next to the installer.

## If something goes wrong

**The Windows or Linux installer does not start.**
Every installer was installed on a clean machine before this release.
What to do: Check the SHA-256 of the file against the release page, then download it again.
Status: none known

## Common questions

**Q: What does "proven by a real install" mean?**
A: A machine with nothing on it installed the file, and the shortcuts, icons, menu entry and removal were looked at on disk.

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

## Bottom line

Installers that are proven by a real install before they reach you, and a Debian package with all its icons.

## Bottom line

Installers that are proven by a real install before they reach you, and a Debian package with all its icons.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.186 are the Debian icons and the installer proofs. | 📄 stated in input | git log 85cbc241..main, PR 372, 373, 374 |

---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*