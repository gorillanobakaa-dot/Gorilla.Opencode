# Four things a 2026 coding agent does (P149)

Plain words first, then the details.

## Parallel reads
When the AI asks to read several things in one turn (view, find, web_fetch,
repomap), they run at the same time, at most four at once. Answers come back
in the order they were asked. Anything that changes a file still runs one at a
time. No setting: it is always on.

## /rewind (alias /undo)
Before the AI writes, edits or patches a file, the program keeps the old
content. `/rewind` lists the steps where files changed. `/rewind 4` puts every
file touched from step 4 on back as it was before step 4, and says which files
it changed; a file the AI created is removed. Copies live in the session
database, capped at 64 MiB per session (files over 8 MiB are not kept); the
oldest are dropped first and the log says so. Files changed by a shell command
are not kept.

## --output-format stream-json
`gorilla-opencode -p "task" -f stream-json` writes one JSON line per event as
it happens: `text`, `tool_start`, `tool_end` (with `exit_code` when the tool has
one), `cost`, and a last `done` line. A script or Fieldkit can watch a long run
without waiting for the end.

## repomap tool
Lists source files with their top-level functions and types, cut to a token
limit (`max_tokens`, default 2000, most 8000), cached by file modification
time. Go is read with go/ast; other languages use one regex per language in
`internal/llm/tools/repomap_langs.yaml`. It is a deferred tool: one catalogue
line until the AI asks for it. Switch it off in /context.
