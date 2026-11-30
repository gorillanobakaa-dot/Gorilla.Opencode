# For developers

- Permissions: `PermissionAuto` is the default and publishes no dialog; irreversible commands, and sudo or system installs while attended, are refused per call. Permanent deletes outside the roots are refused. `git cat-file` reads need no approval (`--textconv`, `--filters` still do).
- Data root (PR 129): `~/.gorilla-opencode`; first-start migration copies the database with `VACUUM INTO` and checks it, verifies files by hash, keeps originals and writes a marker last. XDG redirects are honored. The sensitive-path guard also refuses the new root, except saved tool output.
- Tool deferral: only bash, edit, view, write, find, patch, files and tool_search schemas ride every turn; the rest, including all MCP tools, load on demand.
- Prompts: coder prompt cut from 10.5 KB to 4.6 KB; full, compact and minimal profiles per model; the context budget counts serialized tool schemas.
- Effort and helpers: sessions start at LOW; helpers move to the cheapest usable model of the coder's provider (Antigravity: Gemini Flash Lite).
- Tools: bash refuses single-stage file reads and searches (use view or find); view converts PDF and Office files through `ga md` and OCRs scanned PDFs up to 50 MB; new `convert` command and agent tool.
- Local models: the tuner is asked for 64k; the loaded window is read at the start of each turn; a failed tune is retried.
- Compare: `v0.1.171...v0.1.172`.

## NOT verified

- No hands-on try of this release before publishing: the checks are CI tests and the build pipeline.
- The data-folder migration was not tried by hand on a real older install.
- Token and cost savings were not re-measured for this release.
