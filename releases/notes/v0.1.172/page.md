# Gorilla OpenCode 0.1.172: fewer interruptions, cheaper turns, one data folder, document conversion

## What is this program?

Gorilla OpenCode is a terminal coding assistant. It uses the models and
connections you choose, including models running on your computer.

## Should you download this version?

Yes, but read the two behavior changes first: the program now acts without
asking by default, and on first start it copies your data into one new folder.
Update from `0.1.171`.

## Why this matters to you

- **Auto is now the default permission mode.** No approval window appears.
  Irreversible commands are refused, as are administrator commands and system
  installs while you are at the keyboard. If you want to be asked, switch the
  permission mode.
- **One data folder: `~/.gorilla-opencode`.** Settings, keys, sign-ins and
  conversations are copied there once and checked. The old files stay where they were.
- **Each turn sends less text to the model,** so turns cost less.
- **New sessions start at low effort.** Raise it when a task needs more.

---
# In plain language: everything in this release

This is the complete explanation, not a summary of one. Nothing below is behind a link.

<!-- plain-language track: in full, on this page -->

### What changed

1. The program no longer asks for approval by default. It refuses the dangerous things instead.
2. All your data now lives in one folder, `~/.gorilla-opencode`. It is copied, not moved.
3. Less text goes to the model each turn: most tools are loaded only when needed and the built-in instructions are shorter.
4. New sessions start at low effort, and background helper jobs use a cheaper model.
5. Scanned PDF files can now be read. The text is recognized on your computer.
6. New `gorilla-opencode convert` command: turns documents into Markdown text. It needs the `ga` helper tool to be installed.
7. Local models: the program asks for a larger memory window (64k) and notices which window is really loaded.
8. The screen is easier to follow: space between blocks and a colored label on each one. Pasting and typing while the AI works behave better.
9. You can choose how long the built-in instructions are (full, compact, minimal) in `/context`.
10. A command that failed is now shown as failed in exported conversations.

### Should you download it?

Yes. If you rely on being asked before every action, change the permission mode after installing.

---

# For developers: how it works, and how to check it

Written for someone who will audit, fork or change the code. It covers the same release as the plain-language part above; neither is a summary of the other.

<!-- developer track: in full, on this page -->

### NOT verified

- No hands-on try of this release before publishing: the checks are CI tests and the build pipeline.
- The data-folder migration was not tried by hand on a real older install.
- Token and cost savings were not re-measured for this release.
