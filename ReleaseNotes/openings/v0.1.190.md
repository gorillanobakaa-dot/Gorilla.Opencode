## What this is

Gorilla OpenCode 0.1.190 makes long runs easier to follow: long commands keep running in the background, the screen says things once, exported sessions are complete, and each installer is installed on a clean machine before the release.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2).

## Should you download it

Yes. Update from 0.1.184; uninstall nothing first, the installer replaces it.

## Why this matters

A program that stops your work half way, or calls a finished step "failed", cannot be left alone to do a job. This release repairs both.

0.1.190 is 0.1.188 plus three repairs, found by the release checks themselves: the check scripts were missing from the 0.1.188 commit; the Debian and Fedora packages lacked the small menu icons (16 to 64 px); and the install test now proves, on every system, that the program you start is the one just installed and not an older copy. 0.1.188 and 0.1.189 were never published.
