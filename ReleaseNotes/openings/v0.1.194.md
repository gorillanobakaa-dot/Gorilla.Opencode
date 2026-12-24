## What this is

Gorilla OpenCode is a coding agent in your terminal. 0.1.194 makes sure that the version you just installed is the one that starts, even when an old copy is still on your computer.

- An old copy can no longer hide a new install. The installer moves old copies aside and never deletes them.
- `gorilla-opencode doctor` lists every copy of the program it finds.
- The banner at the top never cuts a word in a narrow window.
- When the AI lists a folder as a tree, the files directly in that folder are named too, not only counted.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from any older version; uninstall nothing first, the installer replaces it.

## Why this matters

On one of our computers a new install looked fine, but an older copy kept starting instead. The person had updated and nothing had changed. The installer now moves the older copy out of the way.

## Also new in the last releases

If you skipped a few versions, these came in 0.1.185 to 0.1.191 and are all still here:

- The line under every answer names the model that Google's server says answered (0.1.191).
- `/rewind` (or `/undo`) puts back the files the AI changed, from any step you pick.
- Long commands no longer stop at a time limit: they go on in the background.
- The AI reads up to four files at the same time, and a `repomap` tool gives it a short map of your code.
- Exported sessions are complete, with a time for every step, tokens and cost.
- A real Mac `.pkg` installer with an uninstaller, and every installer is installed on a clean machine before release.
