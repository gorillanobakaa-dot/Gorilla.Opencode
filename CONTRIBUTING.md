# Contributing to Gorilla OpenCode

## Quick start

```bash
go build ./...
go vet ./...
go test ./... -count=1
```

## CI / CD

- **CI runs on every push/PR** (`.github/workflows/ci.yml`) — build, vet, test.
- **The integration check runs on every PR** (job `integration` in `ci.yml`, and `.githooks/pre-commit` locally: `git config core.hooksPath .githooks`) — `fieldkit integration check --repo . --changed BASE`. A helper, command or table that is not carried, known to the AI, visible, on the release page, on every system and tested keeps the PR red. The definition is `docs/INTEGRATION.md` in Gorilla.Fieldkit. Review checklist: the `integration` check is green; a new helper or command is in all six surfaces, not only in code; no rule was loosened to get the pass.
- **Build runs on every push to main** (`.github/workflows/build.yml`) — snapshot binaries via goreleaser.
- **Release runs on tag push** (`.github/workflows/release.yml`) — creates GitHub Release, .deb/.rpm, Homebrew tap, AUR package.

### For maintainers: enabling automated releases

The release workflow needs two repository secrets (Settings → Secrets → Actions):

| Secret | Purpose |
|--------|---------|
| `HOMEBREW_GITHUB_TOKEN` | PAT with `repo` scope (or fine-grained Contents R/W on `opencode-ai/homebrew-tap`) |
| `AUR_KEY` | SSH private key with push access to `ssh://aur@aur.archlinux.org/opencode-ai-bin.git` | <!-- privacy-scan: allow -->

Once both secrets are added, tag a release:

```bash
git tag v0.1.XX && git push origin v0.1.XX
```

See `docs/ENABLE-CI.md` for the full story.

## Code style

- Go ≥ 1.24
- `go vet ./...` must pass
- `go test ./... -count=1` must pass
- Every change carries a `// GORILLA OVERRIDE:` comment explaining *what* and *why*

## Reporting bugs

Use the issue template. Include:
- Gorilla version (`gorilla-opencode version`)
- Provider + model
- Minimal repro steps
- Relevant logs (`GORILLA_OPENCODE_DEBUG=1`)