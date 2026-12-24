# Gorilla OpenCode 0.1.194 — The version you install is the version that starts

**Date:** 2026-12-24
**Previous version:** 0.1.191 (0.1.192 and 0.1.193 were never published: our own install test found a fault in their Linux installers first)

---

## Why this release exists

On one of our Linux computers, version 0.1.174 was installed the normal way, but an old copy from 0.1.171 sat in another folder that the computer looks in first. So the old one kept starting, and the update seemed to do nothing. This release stops that on Windows, Linux and Mac. It also brings three smaller repairs.

## What you will notice

**After an update**
- Before: An old copy in another folder could keep starting instead of the new one, with no message.
- After:  The installer moves each older copy it finds aside. The old file gets a new name that ends in `.replaced-by-0.1.194`. Nothing is deleted.
- Affects: people who once installed the program in a different way

**A warning when two copies are left**
- Before: Nothing told you that another copy was in the way.
- After:  If you start the new version and your terminal would start another one, the new version says so in one line. `gorilla-opencode doctor` lists every copy it finds with its version.
- Affects: people with more than one copy

**The banner in a narrow window**
- Before: A line of the banner could end in half a word.
- After:  The line goes on below, at a space between two words. Only a very long folder path is still broken in the middle.
- Affects: people who use a small window

**Folder lists the AI makes**
- Before: In the tree view, files directly in the folder you asked about were only counted.
- After:  Their names are listed too.
- Affects: everyone

**The language of some screens**
- Before: The start-up screens, the permission question and some notices were in English only.
- After:  They are still in English. They change only if you chose Spanish, Italian, Portuguese or Romanian in Fieldkit, our separate toolbox. The language of your computer changes nothing, and all other screens stay in English.
- Affects: people who use Fieldkit in one of these languages

## Deliberately not done

- **Signed installers** — Signing needs a paid certificate. Windows and macOS may still warn about an unknown publisher; the SHA-256 list on this page is the way to check a file.
- **Deleting old copies** — The installer only renames them, because the file is yours. Delete the `.replaced-by-0.1.194` files yourself when you no longer want them.

## Privacy and security

No change in what the program sends: nothing beyond your messages to the AI provider you chose. To look for other copies, the program reads folders on your own computer and asks each copy for its version.

## How to install

**Before you start:**
- Windows 10 or 11, a 64-bit Linux, or macOS 10.13 or later
- The file for your system from this page

**Step 1:** On Windows, download `gorilla-opencode-0.1.194-windows-x86_64-setup.exe` and double-click it. Click Next until it finishes.
✓ The Gorilla OpenCode icon is on the Desktop and in the Start menu.

**Step 2:** On Debian or Ubuntu, download the .deb and install it.
```
sudo apt install ./gorilla-opencode_0.1.194_amd64.deb
```
✓ `gorilla-opencode --version` prints 0.1.194.

**Step 3:** On Fedora, download the .rpm and install it.
```
sudo dnf install ./gorilla-opencode-0.1.194-1.x86_64.rpm
```
✓ `gorilla-opencode --version` prints 0.1.194.

**Step 4:** On Arch, download the .pkg.tar.zst and install it.
```
sudo pacman -U gorilla-opencode-0.1.194-1-x86_64.pkg.tar.zst
```
✓ `gorilla-opencode --version` prints 0.1.194.

**Step 5:** On a Mac, double-click the .pkg and follow the installer. Or download the .zip, unzip it and double-click Install Gorilla OpenCode.
✓ The icon is on the Desktop.

**To go back:** Install the 0.1.191 file from its release page the same way. On a Mac, run Undo Gorilla OpenCode next to the installer.

## If something goes wrong

**The program still starts an old version.**
An old copy may have been in use while you installed, so the installer could not rename it.
What to do: Close every Gorilla OpenCode window, then run the installer again. After that, `gorilla-opencode doctor` shows whether a second copy is left.
Status: known

**The Windows or Linux installer does not start.**
The download may be damaged.
What to do: Check the SHA-256 of the file against this page, then download it again.
Status: none known

## Common questions

**Q: Do I lose anything by updating?**
A: No. Your sessions and settings stay as they are.

**Q: What is a file that ends in `.replaced-by-0.1.194`?**
A: An older copy of the program that the installer moved aside. The new version does not use it.

**Q: Can I get the old copy back?**
A: Yes. Give the file its old name again, without the ending. It may then start instead of the new version.

## Bottom line

After this update the program you start is the one you installed, because older copies are moved aside. The rest is small: whole words in the banner and complete folder lists. Installers are still unsigned, so your system may warn about an unknown publisher.

## Claim sources

| Claim | Basis | Evidence |
|-------|-------|----------|
| Changes since 0.1.191 are those listed above. | 📄 stated in input | git log v0.1.191..main, PR 330, 390, 392, 393, 397 |
| An old copy kept starting on a Linux computer. | 📄 stated in input | the .deb put 0.1.174 in /usr/bin while an old ~/.local/bin copy, earlier on PATH, kept starting 0.1.171 |


---
**How to verify this document:**
`📄 stated in input` — the model's phrasing of something your source text said.
Find the matching line in the original to verify.
`🤖 model inference` — the model's own judgment or synthesis. Treat as opinion,
not measurement. Re-run on the same input and check whether specific numbers
stay consistent between runs.

*Auto-generated plain-language release notes.*