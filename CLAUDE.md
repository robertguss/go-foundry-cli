# Project Instructions for AI Agents

This file provides instructions and context for AI coding agents working on this project.

<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:ca08a54f -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

## Session Completion

**When ending a work session**, you MUST complete ALL steps below. Work is NOT complete until `git push` succeeds.

**MANDATORY WORKFLOW:**

1. **File issues for remaining work** - Create issues for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **PUSH TO REMOTE** - This is MANDATORY:
   ```bash
   git pull --rebase
   bd dolt push
   git push
   git status  # MUST show "up to date with origin"
   ```
5. **Clean up** - Clear stashes, prune remote branches
6. **Verify** - All changes committed AND pushed
7. **Hand off** - Provide context for next session

**CRITICAL RULES:**
- Work is NOT complete until `git push` succeeds
- NEVER stop before pushing - that leaves work stranded locally
- NEVER say "ready to push when you are" - YOU must push
- If push fails, resolve and retry until it succeeds
<!-- END BEADS INTEGRATION -->


## Build & Test

Authority: [`docs/dev/testing.md`](docs/dev/testing.md), Makefile targets.

```bash
# Build (product: CGO_ENABLED=0)
CGO_ENABLED=0 go build -o /tmp/foundry ./cmd/foundry

# Fast feedback (default agent loop)
go test -count=1 ./internal/...
go test ./cmd/foundry -run TestWriteFree -count=1
go vet ./...
gofmt -l .

# Medium: generate integration
go test -count=1 -timeout 15m ./integration/generate/

# Full product E2E (local/agent only — NOT a CI job; ~15–40 min warm)
make product-e2e

# Hostile / sentinel
make hostile
make sentinel

# Docs + testscript lint
make docs-validate
make lint-testscripts
```

Platforms: **Linux + macOS** product; Windows CI is compile hygiene only.

## Architecture Overview

Foundry is a CLI that generates Go CLI/TUI projects from a TOML Project Spec
and an embedded catalog. Pipeline stages:

`spec` → `catalog`/`resolve` → `plan` → `render` → `fsx` (stage/commit) →
`toolrun` (go/git) → `verify` → `report`/`cli`

Specification authority: **SPEC-FOUNDRY-002**
(`docs/02-definitive-foundry-specification-revised-fable-5.md`).

## Conventions & Patterns

- Use `bd` for task tracking; `bd prime` for session context.
- Multi-step tests use `internal/testutil` step logger.
- Goldens: `UPDATE_GOLDEN=1` locally only; never in CI.
- Do not invent product behavior outside the specification.
- Prefer extending existing integration/generate, dogfood, writefree suites
  over new one-off e2e harnesses.
