# Foundry testing guide

Maintainer guide for tests in the Foundry repository (SPEC-FOUNDRY-002
Sections 45–47, REQ-210–REQ-219).

Implementation authority:
[`docs/02-definitive-foundry-specification-revised-fable-5.md`](../02-definitive-foundry-specification-revised-fable-5.md)
(**SPEC-FOUNDRY-002**).

## Layers

| Layer | Where | How to run |
| ----- | ----- | ---------- |
| Unit | beside code (`*_test.go`) | `go test -count=1 ./...` |
| Golden | `testdata/*.golden` | same; update with `UPDATE_GOLDEN=1` (never in CI) |
| Architecture | `internal/archtest` | included in `./...` |
| Section 58 red-lines | `internal/archtest` (`CheckRedlines`) | included in `./...`; register at `docs/evidence/section-58-redlines.md` |
| REQ→test matrix (DoD #2) | `internal/archtest` (`TestReqTraceability*`) | always-on completeness vs §53; phase-exit: `FOUNDRY_MATRIX_PHASE_EXIT=P1\|P2\|P3\|P4\|S6\|DoD`; register at `docs/evidence/req-traceability.md` |
| Profile admission process (REQ-078 / §19.4) | `internal/archtest` (`TestProfileAdmissionDocHeadings`) | always-on heading/content check; process doc at `docs/dev/profile-admission.md` |
| testscript e2e | `cmd/foundry/testdata/` | later beads (`5an.1`, `j8h.2`); skeleton only in P1.0 |
| Hostile / evidence | `integration/hostile/e{1..5}` | `go test -count=1 ./integration/...` |
| Race | CI / explicit | `CGO_ENABLED=1 go test -race` after compiler preflight |
| Perf | tagged | `go test -tags=perf` (when benchmarks exist) |

### Build tags

| Tag | Purpose |
| --- | ------- |
| `integration` | Optional heavier integration tests (when introduced) |
| `hostile` | Hostile FS/env suites that may need special mounts |
| `perf` | Benchmarks / perf gates |
| `race` | Helpers only meaningful under `-race` |

Default `go test ./...` must stay green without extra tags. Product builds use
`CGO_ENABLED=0`; race is the sole CGO exception (Section 44.3).

## Step logger (`internal/testutil`)

Multi-step tests **must** use the structured step logger. Trivial table rows
may use plain `t.Run`.

```go
log := testutil.New(t)
log.Phase("arrange")
log.Inputs(map[string]string{
    "spec":      "demo.toml", // basenames only — no absolute host homes
    "archetype": "cli",
    "verify":    "default",
})
log.Fixture("catalog", "embedded")
log.PhaseEnd("arrange", testutil.OutcomeOK)

log.Phase("act")
log.Step("parse", testutil.OutcomeOK, "fields=3")
log.PhaseEnd("act", testutil.OutcomeOK)

log.Phase("assert")
log.Assert("field_count", got == 3, 3, got)
log.PhaseEnd("assert", testutil.OutcomeOK)
```

### Log line format

Every line includes: `package`, `test`, `idx`, `elapsed_ms`, `level`, `name`,
`outcome`, optional `detail` / `expected` / `actual`.

Levels: `PHASE`, `STEP`, `ASSERT`, `FIXTURE`, `SKIP`, `FAIL`.

On failure, the logger dumps the last N steps plus attached paths/IDs/exit
codes. Secret-like keys (`PASSWORD`, `*_TOKEN`, `API_KEY`, …) are redacted.

### Subprocess logging

Record argv, env-allowlist hash (not full env), exit code, stream byte
lengths, and first/last lines **on failure only**.

## Golden files (REQ-219)

- Goldens are checked-in files with normalized LF paths/modes and no timestamps.
- Update **one named suite at a time**:

  ```bash
  UPDATE_GOLDEN=1 go test ./internal/foo -run TestPlanGolden
  ```

- **CI must never auto-update.** `internal/testutil` refuses updates when
  `CI=true` even if `UPDATE_GOLDEN=1`.
- Print every changed path (done by `CompareGolden`).
- Bulk updates above a suite threshold require a second explicit opt-in
  (suite-specific; not automatic).

## Architecture tests

`internal/archtest` enforces:

- No `internal/compose` / `internal/structured` (deleted Stage 4 machinery)
- No production import of `internal/testutil`
- Single `os.Exit` site: `cmd/foundry/main.go`
- Cobra only from `cmd/foundry` / `internal/cli`
- Section 42.3 layer direction when packages exist

## CI (minimal P1.0)

`.github/workflows/ci.yml` (Linux):

- format check (`gofmt`)
- `go test -count=1 ./...`
- `go vet ./...`

Actions are full-SHA pinned with version comments (`catalog/versions.toml`).
Full Section 47 matrix (macOS, race, hostile, Staticcheck) expands later.

## Canonical commands

```bash
go test -count=1 ./...
go vet ./...
gofmt -l .
CGO_ENABLED=0 go build -o /tmp/foundry ./cmd/foundry
```
