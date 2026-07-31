# go-foundry-cli (Foundry)

Foundry generates **minimal, production-grade Go CLI and TUI projects** from a
strict TOML specification and an embedded catalog — with descriptor-relative
filesystem transactions, closed tool environments, and commit-dominant exit
semantics.

## Specification authority

**SPEC-FOUNDRY-002** is the sole implementation authority:

- [`docs/02-definitive-foundry-specification-revised-fable-5.md`](docs/02-definitive-foundry-specification-revised-fable-5.md)

Do not invent behavior outside that document. Agent workflow for this repo:
[`AGENTS.md`](AGENTS.md).

## Status

Phase 1 scaffold is in place (`cmd/foundry`, test harness, architecture
checks). Write-free commands (`validate`, `plan`, `catalog`, `version`) land
next; `generate` follows in Phase 2 after evidence gates E1–E3.

## Quickstart (when commands exist)

Prefer a **dry-run** workflow — validate and plan before any filesystem write:

```bash
# 1. Validate the specification (no writes)
foundry validate ./project.toml

# 2. Plan / dry-run: show the Generation Plan JSON (no writes)
foundry plan ./project.toml

# 3. Only then generate (Phase 2+)
foundry generate ./project.toml --dest ./out
```

Until those commands ship, build the scaffold binary:

```bash
CGO_ENABLED=0 go build -o foundry ./cmd/foundry
./foundry
```

## Examples

Copy-paste Project Specs and intentional invalids live under
[`examples/`](examples/):

| Path | Purpose |
| ---- | ------- |
| [`examples/minimal-cli.toml`](examples/minimal-cli.toml) | Valid CLI — `validate` + `plan` (dry-run) in Phase 1 |
| [`examples/minimal-tui.toml`](examples/minimal-tui.toml) | Shape-valid TUI — full plan when TUI catalog lands (P3) |
| [`examples/invalid-*.toml`](examples/) | Negative fixtures with exact Appendix D error ids |
| [`examples/README.md`](examples/README.md) | Agent workflow: copy → edit → validate → plan → generate |

Do not invent fields or profile IDs; MVP uses `profiles = []`.

## Development

| Doc | Role |
| --- | ---- |
| [docs/dev/testing.md](docs/dev/testing.md) | Unit vs e2e, step logger, golden updates, build tags |
| [docs/dev/profile-admission.md](docs/dev/profile-admission.md) | §19.4 profile admission process |
| [docs/recipes/configuration.md](docs/recipes/configuration.md) | §21.1 config recipe (not a profile) |
| [docs/recipes/local-persistence.md](docs/recipes/local-persistence.md) | §21.2 persistence recipe (not a profile) |
| [catalog/versions.toml](catalog/versions.toml) | Single lock for modules, tools, action SHAs |
| [docs/evidence/](docs/evidence/) | Phase-entry evidence (E1–E5) |

```bash
go test -count=1 ./...
go vet ./...
gofmt -l .
```

Golden updates (local only; refused when `CI=true`):

```bash
UPDATE_GOLDEN=1 go test ./internal/foo -run TestName
```

## Module & toolchain

- Module: `github.com/robertguss/go-foundry-cli`
- Go toolchain: **1.26.5** exact (`catalog/versions.toml`)
- Platforms: macOS and Linux; product builds `CGO_ENABLED=0`

## License

See repository license when published. Until Phase 4, install via local build
or `go install`.
