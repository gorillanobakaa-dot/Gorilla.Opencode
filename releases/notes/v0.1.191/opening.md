## What this is

Gorilla OpenCode is a coding agent in your terminal. 0.1.191 shows under every answer which model really answered it, as Google's server reports it, and drops from the model list the one model that never answers (Nano Banana 3).

It also brings everything made since 0.1.184, because 0.1.185 to 0.1.189 were never published and 0.1.190 was public for only a few hours:

- `/rewind` (or `/undo`) puts back the files the AI changed, from any step you pick.
- Long commands no longer stop at a time limit: they go on in the background.
- The AI reads up to four files at the same time, and a new `repomap` tool gives it a short map of your code.
- A quieter screen: one live line for background commands, and the allowance reading appears once.
- Exported sessions are complete, with a time for every step, tokens and cost.
- A real Mac `.pkg` installer with an uninstaller, and every installer is installed on a clean machine before release.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from 0.1.184 or 0.1.190; uninstall nothing first, the installer replaces it.

## Why this matters

A model asked who it is repeats what the conversation already says, so you cannot trust its answer about itself. The screen now shows the answer of the server, which does know.

## Also new in the last releases

If you skipped a few versions, these came in 0.1.173 to 0.1.184 and are all still here:

- Live speed and memory meter (0.1.174, 0.1.181 to 0.1.183): a bright bar reads `Writing speed`, `Reading speed`, `First word after` and `AI memory used`, live, for every provider; the line under each answer repeats the final figures.
- Screens fit any window from 60x20 to 300x80, and the status bar spans the full width (0.1.174).
- ChatGPT sign-in asks which account to use, sign-out really clears it, and every model of your plan appears in the list (0.1.173).
- The Mac version starts on old Macs again (0.1.174).
- Only real secrets are refused, with the true reason; a refusal by a hook is no longer blamed on you (0.1.184).
