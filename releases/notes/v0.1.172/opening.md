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
