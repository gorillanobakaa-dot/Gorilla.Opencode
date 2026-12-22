## What this is

Gorilla OpenCode 0.1.189 makes long runs easier to follow: long commands keep running in the background, the screen says things once, exported sessions are complete, and each installer is installed on a clean machine before the release.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from 0.1.184; uninstall nothing first, the installer replaces it.

## Why this matters

A program that stops your work half way, or calls a finished step "failed", cannot be left alone to do a job. This release repairs both.

0.1.189 is 0.1.188 plus one repair: the release check scripts were left out of the 0.1.188 commit, so 0.1.188 could not be proven and was never published. CI now refuses a workflow that runs a file git does not keep.
