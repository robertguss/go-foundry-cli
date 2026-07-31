# REQ → test traceability matrix (DoD #2)

Living matrix for all **125** active normative requirements in
[SPEC-FOUNDRY-002 §53](../02-definitive-foundry-specification-revised-fable-5.md).

**Authority:** the specification wins on any conflict. This matrix is the
Section 59 Definition-of-Done #2 artifact, not a second requirements source.

**Owning bead:** `go-foundry-cli-dlv.1`  
**Seeded:** 2026-07-30 (after P1.0 scaffold `zhm`)  
**Last update:** 2026-07-31  
**Machine-readable twin:** [`req-traceability.json`](req-traceability.json)

## Lifecycle protocol

1. **Seed early** (this file): every `REQ-###` listed with owning bead(s) and planned test layer(s); status `planned` (or `implemented` when tests already exist).
2. **Update at each package completion:** mark rows `implemented` and replace planned paths with concrete `*_test.go` / testscript names.
3. **Phase exit reviews hard-block** on `dlv.1` (`0z4`, `5pr`, `66w`, `7fm`): exit evidence must cite the phase slice with `verified` rows for that phase's REQs.
4. **Never close `7fm`** while any row remains `planned` or contains `TBD` cells — DoD mode of the checker enforces this.
5. Status values only: `planned` | `implemented` | `verified`. **Status must never be the placeholder string `TBD` (use `planned` until work lands).**

## Checker

```bash
# Completeness: every Section 53 REQ appears exactly once (always on in CI via go test)
go test -count=1 ./internal/archtest/ -run 'TestReqTraceability'

# Phase-exit hard gate: all REQs for that phase must be verified
FOUNDRY_MATRIX_PHASE_EXIT=P1 go test -count=1 ./internal/archtest/ -run 'TestReqTraceabilityPhaseExit'

# Definition of Done (7fm): zero planned or placeholder rows
FOUNDRY_MATRIX_PHASE_EXIT=DoD go test -count=1 ./internal/archtest/ -run 'TestReqTraceabilityPhaseExit'
```

On failure the checker prints **sorted** missing and extra REQ ids and exits non-zero.
`verified` rows without an existing test path warn until Phase 2, then fail when
`FOUNDRY_MATRIX_STRICT_PATHS=1` (default on for phase-exit invocations).

## Status legend

| Status | Meaning |
| ------ | ------- |
| `planned` | Owning bead + test layer assigned; implementation not yet landed |
| `implemented` | Code + primary tests exist; not yet phase-exit verified |
| `verified` | Phase-exit review confirmed tests cover the REQ for its phase |

## Counts (living)

- Total REQs: **125**
- By status: `planned`=66, `implemented`=6, `verified`=53
- By phase: `S6`=2, `P1`=53, `P2`=49, `P3`=14, `P4`=7


## Matrix

| REQ | Phase | Status | Owning bead(s) | Primary test path(s) | Last update |
| --- | ----- | ------ | -------------- | -------------------- | ----------- |
| REQ-001 | P1 | `verified` | `go-foundry-cli-5an`, `go-foundry-cli-j8h`, `go-foundry-cli-vu8` | `cmd/foundry/writefree_e2e_test.go`, `cmd/foundry/testdata/writefree/`, `examples/` | 2026-07-31 |
| REQ-002 | P1 | `verified` | `go-foundry-cli-zhm`, `go-foundry-cli-j1m`, `go-foundry-cli-wkz` | `go.mod`, `catalog/versions.toml`, `integration/hostile/e5/lock_test.go` | 2026-07-31 |
| REQ-003 | P2 | `planned` | `go-foundry-cli-2fe`, `go-foundry-cli-qb0`, `go-foundry-cli-j8h.2` | `internal/fsx/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-004 | P2 | `implemented` | `go-foundry-cli-ig3`, `go-foundry-cli-x7b`, `go-foundry-cli-cic` | `integration/hostile/e3/`, `integration/hostile/e3/knownrace/` | 2026-07-30 |
| REQ-005 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-wkz`, `go-foundry-cli-4a6`, `go-foundry-cli-jr7` | `internal/resolve/resolve_test.go`, `internal/catalog/catalog_test.go`, `internal/plan/golden_test.go` | 2026-07-31 |
| REQ-006 | P2 | `planned` | `go-foundry-cli-4a6`, `go-foundry-cli-wly`, `go-foundry-cli-j8h.2` | `internal/render/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-007 | P1 | `verified` | `go-foundry-cli-80g`, `go-foundry-cli-5an.1`, `go-foundry-cli-8jp` | `internal/cli/surface_test.go`, `cmd/foundry/testdata/writefree/stdin.txt`, `cmd/foundry/writefree_e2e_test.go` | 2026-07-31 |
| REQ-008 | P1 | `verified` | `go-foundry-cli-4hi`, `go-foundry-cli-5an.1`, `go-foundry-cli-2y7` | `internal/archtest/redline_test.go`, `internal/archtest/quality_test.go`, `cmd/foundry/testdata/writefree/purity_snapshot.txt` | 2026-07-31 |
| REQ-009 | P3 | `planned` | `go-foundry-cli-a77`, `go-foundry-cli-k0o` | `catalog/`, `docs/evidence/` | 2026-07-30 |
| REQ-010 | P2 | `planned` | `go-foundry-cli-j8h.4`, `go-foundry-cli-wly`, `go-foundry-cli-sui` | `internal/plan/`, `internal/generate/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-011 | P1 | `verified` | `go-foundry-cli-wkz`, `go-foundry-cli-s45`, `go-foundry-cli-w4n`, `go-foundry-cli-chf` | `internal/catalog/catalog_test.go`, `internal/resolve/resolve_test.go`, `cmd/foundry/testdata/writefree/catalog.txt` | 2026-07-31 |
| REQ-012 | P1 | `verified` | `go-foundry-cli-2y7`, `go-foundry-cli-4hi`, `go-foundry-cli-c6b` | `internal/archtest/redline_test.go`, `docs/evidence/section-58-redlines.md`, `internal/cli/surface_test.go` | 2026-07-31 |
| REQ-030 | P1 | `verified` | `go-foundry-cli-c6b`, `go-foundry-cli-80g`, `go-foundry-cli-5an.1`, `go-foundry-cli-2y7` | `internal/cli/surface_test.go`, `cmd/foundry/testdata/writefree/`, `internal/archtest/redline_test.go` | 2026-07-31 |
| REQ-031 | P1 | `verified` | `go-foundry-cli-4hi`, `go-foundry-cli-5an.1`, `go-foundry-cli-80g` | `internal/cli/surface_test.go`, `cmd/foundry/testdata/writefree/`, `internal/archtest/quality_test.go`, `cmd/foundry/writefree_e2e_test.go` | 2026-07-31 |
| REQ-032 | P1 | `verified` | `go-foundry-cli-6wj`, `go-foundry-cli-di6`, `go-foundry-cli-9a7`, `go-foundry-cli-d0i` | `internal/spec/suite_test.go`, `internal/cli/pipeline_test.go`, `internal/plan/plan_test.go`, `cmd/foundry/testdata/writefree/validate_examples.txt` | 2026-07-31 |
| REQ-033 | P1 | `verified` | `go-foundry-cli-6wj`, `go-foundry-cli-9a7`, `go-foundry-cli-j8h.4`, `go-foundry-cli-5an.1` | `internal/plan/golden_test.go`, `internal/cli/pipeline_test.go`, `cmd/foundry/testdata/writefree/plan.txt` | 2026-07-31 |
| REQ-034 | P2 | `planned` | `go-foundry-cli-dd1`, `go-foundry-cli-j8h.3`, `go-foundry-cli-j8h.2`, `go-foundry-cli-ybi` | `internal/generate/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-035 | P1 | `verified` | `go-foundry-cli-11l`, `go-foundry-cli-wkz`, `go-foundry-cli-5an.1` | `internal/cli/catalog_test.go`, `internal/catalog/listshow_test.go`, `cmd/foundry/testdata/writefree/catalog.txt`, `internal/version/version_test.go` | 2026-07-31 |
| REQ-036 | P2 | `planned` | `go-foundry-cli-dd1`, `go-foundry-cli-nx1`, `go-foundry-cli-qb0`, `go-foundry-cli-j8h.2` | `internal/generate/`, `internal/fsx/` | 2026-07-30 |
| REQ-037 | P1 | `verified` | `go-foundry-cli-41p`, `go-foundry-cli-80g`, `go-foundry-cli-5an.1` | `internal/report/encoder_test.go`, `internal/report/golden_test.go`, `cmd/foundry/testdata/writefree/flags.txt` | 2026-07-31 |
| REQ-038 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-i8b`, `go-foundry-cli-d0i` | `internal/spec/decode_test.go`, `internal/spec/suite_test.go`, `internal/spec/fuzz_test.go` | 2026-07-31 |
| REQ-039 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-d0i` | `internal/spec/suite_test.go`, `internal/spec/decode_test.go` | 2026-07-31 |
| REQ-040 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-i8b`, `go-foundry-cli-d0i` | `internal/spec/decode_test.go`, `internal/spec/suite_test.go` | 2026-07-31 |
| REQ-041 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-5yn` | `internal/spec/validate_test.go`, `internal/spec/suite_test.go`, `docs/02-definitive-foundry-specification-revised-fable-5.md` | 2026-07-31 |
| REQ-042 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-5yn`, `go-foundry-cli-d0i` | `internal/spec/validate_test.go`, `internal/spec/suite_test.go` | 2026-07-31 |
| REQ-043 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-5yn`, `go-foundry-cli-d0i` | `internal/spec/validate_test.go`, `internal/spec/suite_test.go` | 2026-07-31 |
| REQ-044 | P2 | `planned` | `go-foundry-cli-2fe`, `go-foundry-cli-qb0`, `go-foundry-cli-qd8` | `internal/fsx/`, `integration/hostile/e1/` | 2026-07-30 |
| REQ-045 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-s45`, `go-foundry-cli-w4n` | `internal/spec/validate_test.go`, `internal/resolve/resolve_test.go`, `internal/catalog/recipe_test.go`, `cmd/foundry/testdata/writefree/profiles.txt` | 2026-07-31 |
| REQ-046 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-5yn`, `go-foundry-cli-8jp` | `internal/spec/validate_test.go`, `internal/spec/suite_test.go`, `internal/plan/schema_test.go` | 2026-07-31 |
| REQ-060 | P2 | `planned` | `go-foundry-cli-a77`, `go-foundry-cli-4a6`, `go-foundry-cli-wly` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-061 | P2 | `planned` | `go-foundry-cli-a77`, `go-foundry-cli-4a6`, `go-foundry-cli-jr7` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-062 | P2 | `planned` | `go-foundry-cli-a77`, `go-foundry-cli-cic` | `catalog/`, `internal/` | 2026-07-30 |
| REQ-063 | P3 | `planned` | `go-foundry-cli-a77`, `go-foundry-cli-cic` | `catalog/`, `internal/` | 2026-07-30 |
| REQ-064 | P2 | `planned` | `go-foundry-cli-4a6`, `go-foundry-cli-2gi`, `go-foundry-cli-wly` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-065 | P2 | `planned` | `go-foundry-cli-4a6`, `go-foundry-cli-2gi` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-066 | P2 | `planned` | `go-foundry-cli-4a6`, `go-foundry-cli-wly` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-067 | P2 | `planned` | `go-foundry-cli-4a6`, `go-foundry-cli-a77` | `catalog/`, `docs/` | 2026-07-30 |
| REQ-068 | P3 | `planned` | `go-foundry-cli-jr7`, `go-foundry-cli-rrs`, `go-foundry-cli-afh` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-069 | P3 | `planned` | `go-foundry-cli-jr7`, `go-foundry-cli-afh` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-070 | P3 | `planned` | `go-foundry-cli-jr7`, `go-foundry-cli-1yq`, `go-foundry-cli-e0x` | `catalog/`, `integration/hostile/e4/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-071 | P3 | `planned` | `go-foundry-cli-1yq`, `go-foundry-cli-jr7` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-072 | P3 | `planned` | `go-foundry-cli-1yq`, `go-foundry-cli-afh`, `go-foundry-cli-jr7` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-073 | P1 | `verified` | `go-foundry-cli-w4n`, `go-foundry-cli-wkz`, `go-foundry-cli-s45`, `go-foundry-cli-6hp` | `internal/catalog/recipe_test.go`, `internal/resolve/resolve_test.go`, `cmd/foundry/testdata/writefree/profiles.txt`, `docs/recipes/configuration.md`, `internal/archtest/recipes_test.go` | 2026-07-31 |
| REQ-074 | P1 | `verified` | `go-foundry-cli-6hp`, `go-foundry-cli-w4n` | `docs/recipes/configuration.md`, `internal/archtest/recipes_test.go`, `internal/catalog/recipe_test.go`, `internal/catalog/recipe.go` | 2026-07-31 |
| REQ-075 | P1 | `verified` | `go-foundry-cli-w4n`, `go-foundry-cli-wkz`, `go-foundry-cli-s45`, `go-foundry-cli-6hp` | `docs/recipes/local-persistence.md`, `internal/archtest/recipes_test.go`, `internal/catalog/recipe_test.go`, `internal/resolve/resolve_test.go`, `cmd/foundry/testdata/writefree/profiles.txt` | 2026-07-31 |
| REQ-076 | P4 | `planned` | `go-foundry-cli-chf`, `go-foundry-cli-1wl`, `go-foundry-cli-7fm` | `catalog/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-077 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-wkz`, `go-foundry-cli-2y7` | `internal/resolve/resolve_test.go`, `internal/resolve/purity_test.go`, `internal/catalog/manifest_test.go`, `internal/archtest/redline_test.go` | 2026-07-31 |
| REQ-078 | P4 | `implemented` | `go-foundry-cli-tpa`, `go-foundry-cli-vu8`, `go-foundry-cli-bjt` | `docs/dev/profile-admission.md`, `internal/archtest/profile_admission_test.go`, `docs/evidence/` | 2026-07-30 |
| REQ-090 | P1 | `verified` | `go-foundry-cli-wkz`, `go-foundry-cli-mpu`, `go-foundry-cli-j1m` | `internal/catalog/catalog_test.go`, `catalog/versions.toml`, `integration/hostile/e5/lock_test.go` | 2026-07-31 |
| REQ-091 | P1 | `verified` | `go-foundry-cli-wkz`, `go-foundry-cli-mpu` | `internal/catalog/foundrydev_surface_test.go`, `internal/catalog/load_dir_test.go` | 2026-07-31 |
| REQ-092 | P1 | `verified` | `go-foundry-cli-95a`, `go-foundry-cli-wkz` | `internal/catalog/manifest_test.go`, `internal/catalog/catalog_test.go` | 2026-07-31 |
| REQ-093 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-9a7` | `internal/resolve/collision_test.go`, `internal/plan/plan_test.go` | 2026-07-31 |
| REQ-094 | P1 | `verified` | `go-foundry-cli-95a`, `go-foundry-cli-wkz`, `go-foundry-cli-qb0` | `internal/catalog/manifest_test.go`, `internal/render/path.go`, `internal/render/dispatch_test.go` | 2026-07-31 |
| REQ-095 | P2 | `planned` | `go-foundry-cli-5su`, `go-foundry-cli-3ms` | `internal/render/` | 2026-07-30 |
| REQ-096 | P2 | `planned` | `go-foundry-cli-3ms`, `go-foundry-cli-l81`, `go-foundry-cli-qm0`, `go-foundry-cli-5su` | `internal/render/` | 2026-07-30 |
| REQ-097 | P2 | `planned` | `go-foundry-cli-qm0`, `go-foundry-cli-3ms` | `internal/render/` | 2026-07-30 |
| REQ-098 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-4hi` | `internal/resolve/purity_test.go`, `internal/resolve/resolve_test.go`, `internal/archtest/quality_test.go` | 2026-07-31 |
| REQ-099 | P1 | `verified` | `go-foundry-cli-s45` | `internal/resolve/resolve_test.go`, `internal/resolve/constraints_test.go` | 2026-07-31 |
| REQ-100 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-9a7` | `internal/resolve/resolve_test.go`, `internal/plan/plan_test.go`, `internal/plan/golden_test.go` | 2026-07-31 |
| REQ-101 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-41p` | `internal/resolve/resolve_test.go`, `internal/catalog/recipe_test.go`, `internal/report/encoder_test.go` | 2026-07-31 |
| REQ-120 | P1 | `verified` | `go-foundry-cli-9a7`, `go-foundry-cli-6wj`, `go-foundry-cli-j8h.4` | `internal/plan/plan_test.go`, `internal/cli/pipeline_test.go`, `internal/plan/schema_test.go` | 2026-07-31 |
| REQ-121 | P1 | `verified` | `go-foundry-cli-9a7` | `internal/plan/schema_test.go`, `internal/plan/golden_test.go`, `internal/plan/testdata/` | 2026-07-31 |
| REQ-122 | P1 | `verified` | `go-foundry-cli-9a7`, `go-foundry-cli-5an.1` | `internal/plan/plan_test.go`, `internal/plan/golden_test.go`, `internal/archtest/quality_test.go` | 2026-07-31 |
| REQ-123 | P2 | `planned` | `go-foundry-cli-dd1`, `go-foundry-cli-nx1`, `go-foundry-cli-j8h.2` | `internal/generate/` | 2026-07-30 |
| REQ-124 | P2 | `planned` | `go-foundry-cli-2fe`, `go-foundry-cli-qb0`, `go-foundry-cli-qd8`, `go-foundry-cli-97c` | `internal/fsx/`, `integration/hostile/e1/` | 2026-07-30 |
| REQ-125 | P2 | `planned` | `go-foundry-cli-2o3`, `go-foundry-cli-qb0`, `go-foundry-cli-qd8` | `internal/fsx/` | 2026-07-30 |
| REQ-126 | P2 | `planned` | `go-foundry-cli-3ms`, `go-foundry-cli-sui`, `go-foundry-cli-dd1` | `internal/render/`, `internal/verify/` | 2026-07-30 |
| REQ-127 | P2 | `planned` | `go-foundry-cli-sui`, `go-foundry-cli-dd1` | `internal/verify/`, `internal/generate/` | 2026-07-30 |
| REQ-128 | P2 | `implemented` | `go-foundry-cli-8jp`, `go-foundry-cli-bhn` | `internal/gitinit/init_test.go`, `internal/gitinit/hostile_test.go`, `internal/gitinit/semantic_test.go`, `internal/gitinit/surface_test.go` | 2026-07-31 |
| REQ-129 | P2 | `planned` | `go-foundry-cli-npy`, `go-foundry-cli-qb0`, `go-foundry-cli-qd8`, `go-foundry-cli-97c` | `internal/fsx/`, `integration/hostile/e1/` | 2026-07-30 |
| REQ-130 | P2 | `planned` | `go-foundry-cli-e79`, `go-foundry-cli-qb0`, `go-foundry-cli-2y7`, `go-foundry-cli-4hi` | `internal/fsx/`, `internal/archtest/` | 2026-07-30 |
| REQ-131 | P2 | `planned` | `go-foundry-cli-npy`, `go-foundry-cli-e79`, `go-foundry-cli-qd8` | `internal/fsx/` | 2026-07-30 |
| REQ-132 | P2 | `planned` | `go-foundry-cli-j8h.4`, `go-foundry-cli-wly`, `go-foundry-cli-dd1` | `internal/generate/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-133 | P2 | `planned` | `go-foundry-cli-j8h.2`, `go-foundry-cli-wly`, `go-foundry-cli-4hi` | `cmd/foundry/testdata/`, `internal/` | 2026-07-30 |
| REQ-134 | P2 | `planned` | `go-foundry-cli-qb0`, `go-foundry-cli-qd8`, `go-foundry-cli-3ms` | `internal/fsx/`, `internal/render/` | 2026-07-30 |
| REQ-135 | P2 | `planned` | `go-foundry-cli-x7b`, `go-foundry-cli-075`, `go-foundry-cli-ni0`, `go-foundry-cli-j1m` | `internal/toolrun/`, `integration/hostile/e2/`, `catalog/versions.toml` | 2026-07-30 |
| REQ-150 | P2 | `planned` | `go-foundry-cli-sui`, `go-foundry-cli-j8h.2` | `internal/verify/` | 2026-07-30 |
| REQ-151 | P2 | `planned` | `go-foundry-cli-sui` | `internal/verify/` | 2026-07-30 |
| REQ-152 | P2 | `planned` | `go-foundry-cli-sui`, `go-foundry-cli-c6b`, `go-foundry-cli-2y7` | `internal/verify/`, `internal/cli/`, `internal/archtest/` | 2026-07-30 |
| REQ-153 | P2 | `planned` | `go-foundry-cli-x7b`, `go-foundry-cli-075` | `internal/toolrun/` | 2026-07-30 |
| REQ-154 | P2 | `planned` | `go-foundry-cli-0gy`, `go-foundry-cli-x7b`, `go-foundry-cli-ni0`, `go-foundry-cli-bhn` | `internal/toolrun/`, `integration/hostile/e2/` | 2026-07-30 |
| REQ-155 | P1 | `verified` | `go-foundry-cli-41p`, `go-foundry-cli-j8h.3`, `go-foundry-cli-fy9` | `internal/report/stages_test.go`, `internal/report/encoder_test.go`, `cmd/foundry/testdata/writefree/` | 2026-07-31 |
| REQ-156 | P1 | `verified` | `go-foundry-cli-41p`, `go-foundry-cli-80g`, `go-foundry-cli-fy9` | `internal/report/encoder_test.go`, `internal/report/golden_test.go`, `internal/cli/pipeline_test.go` | 2026-07-31 |
| REQ-157 | P1 | `verified` | `go-foundry-cli-jq1` | `internal/diagnostic/registry_test.go`, `internal/diagnostic/error_test.go`, `internal/archtest/quality_test.go` | 2026-07-31 |
| REQ-158 | P2 | `verified` | `go-foundry-cli-fy9`, `go-foundry-cli-dd1`, `go-foundry-cli-zhm` | `internal/generate/stream_test.go`, `internal/report/pipe_test.go`, `cmd/foundry/sigpipe_unix_test.go` | 2026-07-31 |
| REQ-159 | P1 | `verified` | `go-foundry-cli-jq1`, `go-foundry-cli-41p` | `internal/diagnostic/redact_test.go`, `internal/diagnostic/error_test.go`, `internal/report/encoder_test.go` | 2026-07-31 |
| REQ-160 | P2 | `implemented` | `go-foundry-cli-8jp`, `go-foundry-cli-bhn` | `internal/gitinit/init_test.go`, `internal/gitinit/hostile_test.go`, `internal/gitinit/surface_test.go` | 2026-07-31 |
| REQ-161 | P2 | `planned` | `go-foundry-cli-a77`, `go-foundry-cli-2y7`, `go-foundry-cli-4hi` | `catalog/`, `internal/archtest/` | 2026-07-30 |
| REQ-162 | P1 | `verified` | `go-foundry-cli-c6b`, `go-foundry-cli-zhm` | `internal/version/version_test.go`, `internal/cli/surface_test.go`, `cmd/foundry/testdata/writefree/version.txt` | 2026-07-31 |
| REQ-163 | P4 | `planned` | `go-foundry-cli-cf1` | `.github/`, `docs/evidence/` | 2026-07-30 |
| REQ-164 | P4 | `planned` | `go-foundry-cli-1wl`, `go-foundry-cli-chf` | `docs/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-165 | P2 | `planned` | `go-foundry-cli-j8h.1`, `go-foundry-cli-vu8`, `go-foundry-cli-5an.1` | `docs/evidence/perf/`, `scripts/perf/capture-baselines.sh`, `internal/archtest/perf_baseline*.go`, `cmd/foundry/testdata/` | 2026-07-31 |
| REQ-180 | P1 | `verified` | `go-foundry-cli-zhm`, `go-foundry-cli-4hi`, `go-foundry-cli-2y7` | `internal/archtest/arch_test.go`, `internal/archtest/rules.go`, `internal/archtest/redline_test.go` | 2026-07-31 |
| REQ-181 | P1 | `verified` | `go-foundry-cli-zhm`, `go-foundry-cli-4hi`, `go-foundry-cli-c6b` | `cmd/foundry/main.go`, `internal/archtest/arch_test.go`, `internal/cli/surface_test.go` | 2026-07-31 |
| REQ-182 | P1 | `verified` | `go-foundry-cli-di6`, `go-foundry-cli-wkz`, `go-foundry-cli-4hi` | `internal/spec/suite_test.go`, `internal/catalog/catalog_test.go`, `internal/archtest/arch_test.go` | 2026-07-31 |
| REQ-183 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-9a7`, `go-foundry-cli-4hi` | `internal/resolve/purity_test.go`, `internal/plan/purity_test.go`, `internal/archtest/arch_test.go` | 2026-07-31 |
| REQ-184 | P2 | `planned` | `go-foundry-cli-qb0`, `go-foundry-cli-3ms`, `go-foundry-cli-2y7`, `go-foundry-cli-4hi` | `internal/fsx/`, `internal/render/`, `internal/archtest/` | 2026-07-30 |
| REQ-185 | P2 | `planned` | `go-foundry-cli-x7b`, `go-foundry-cli-dd1`, `go-foundry-cli-4hi` | `internal/toolrun/`, `internal/generate/`, `internal/archtest/` | 2026-07-30 |
| REQ-186 | P1 | `verified` | `go-foundry-cli-41p`, `go-foundry-cli-jq1`, `go-foundry-cli-c6b` | `internal/report/encoder_test.go`, `internal/diagnostic/registry_test.go`, `internal/version/version_test.go` | 2026-07-31 |
| REQ-187 | P1 | `verified` | `go-foundry-cli-zhm`, `go-foundry-cli-4hi`, `go-foundry-cli-2y7` | `internal/archtest/arch_test.go`, `internal/archtest/rules.go`, `internal/archtest/quality_test.go` | 2026-07-31 |
| REQ-188 | P1 | `verified` | `go-foundry-cli-jq1`, `go-foundry-cli-4hi` | `internal/diagnostic/error_test.go`, `internal/diagnostic/registry_test.go`, `internal/archtest/arch_test.go` | 2026-07-31 |
| REQ-210 | P1 | `verified` | `go-foundry-cli-d0i`, `go-foundry-cli-di6`, `go-foundry-cli-zhm.1` | `internal/spec/suite_test.go`, `internal/spec/fuzz_test.go`, `internal/testutil/steplog_test.go` | 2026-07-31 |
| REQ-211 | P1 | `verified` | `go-foundry-cli-s45`, `go-foundry-cli-9a7`, `go-foundry-cli-5an.1` | `internal/resolve/resolve_test.go`, `internal/plan/golden_test.go`, `internal/plan/plan_test.go`, `cmd/foundry/testdata/writefree/plan.txt` | 2026-07-31 |
| REQ-212 | P2 | `planned` | `go-foundry-cli-3ms`, `go-foundry-cli-j8h.2`, `go-foundry-cli-wly` | `internal/render/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-213 | P2 | `planned` | `go-foundry-cli-qd8`, `go-foundry-cli-qb0`, `go-foundry-cli-97c`, `go-foundry-cli-j8h.2` | `integration/hostile/e1/`, `internal/fsx/` | 2026-07-30 |
| REQ-214 | P2 | `planned` | `go-foundry-cli-bhn`, `go-foundry-cli-x7b`, `go-foundry-cli-ni0`, `go-foundry-cli-fy9` | `integration/hostile/e2/`, `internal/toolrun/` | 2026-07-30 |
| REQ-215 | P3 | `planned` | `go-foundry-cli-wly`, `go-foundry-cli-afh`, `go-foundry-cli-cic`, `go-foundry-cli-1yq` | `cmd/foundry/testdata/`, `catalog/` | 2026-07-30 |
| REQ-216 | P4 | `planned` | `go-foundry-cli-chf`, `go-foundry-cli-s45`, `go-foundry-cli-wly` | `internal/resolve/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-217 | P2 | `implemented` | `go-foundry-cli-ig3`, `go-foundry-cli-cic`, `go-foundry-cli-d0i` | `integration/hostile/e3/`, `integration/hostile/e3/knownrace/race_test.go` | 2026-07-30 |
| REQ-218 | P3 | `planned` | `go-foundry-cli-hrc`, `go-foundry-cli-5an.1`, `go-foundry-cli-j8h.2`, `go-foundry-cli-zhm` | `cmd/foundry/script_test.go`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-219 | P1 | `verified` | `go-foundry-cli-zhm.1`, `go-foundry-cli-4hi` | `internal/testutil/golden_test.go`, `internal/testutil/golden.go`, `internal/archtest/quality_test.go` | 2026-07-31 |
| REQ-220 | P2 | `planned` | `go-foundry-cli-qd8`, `go-foundry-cli-bhn`, `go-foundry-cli-2y7`, `go-foundry-cli-bjt` | `integration/hostile/`, `internal/archtest/` | 2026-07-30 |
| REQ-221 | P3 | `planned` | `go-foundry-cli-jq1`, `go-foundry-cli-x7b`, `go-foundry-cli-1yq` | `internal/diagnostic/redact_test.go`, `internal/toolrun/` | 2026-07-30 |
| REQ-222 | P3 | `planned` | `go-foundry-cli-cic`, `go-foundry-cli-zhm` | `.github/workflows/ci.yml`, `internal/catalog/` | 2026-07-30 |
| REQ-223 | P3 | `planned` | `go-foundry-cli-cic`, `go-foundry-cli-a77` | `.github/workflows/`, `catalog/` | 2026-07-30 |
| REQ-224 | P4 | `implemented` | `go-foundry-cli-cf1`, `go-foundry-cli-zhm`, `go-foundry-cli-j1m` | `.github/workflows/ci.yml`, `catalog/versions.toml`, `integration/hostile/e5/` | 2026-07-30 |
| REQ-240 | S6 | `implemented` | `go-foundry-cli-o60`, `go-foundry-cli-97c`, `go-foundry-cli-ni0`, `go-foundry-cli-ig3`, `go-foundry-cli-e0x`, `go-foundry-cli-j1m` | `docs/evidence/E1-descriptor-relative-transaction.md`, `docs/evidence/E2-go-git-env-isolation.md`, `docs/evidence/E3-race-prerequisites.md`, `docs/evidence/E4-bubbletea-lifecycle.md`, `docs/evidence/E5-version-action-lock.md` | 2026-07-30 |
| REQ-241 | P1 | `verified` | `go-foundry-cli-0z4`, `go-foundry-cli-5an`, `go-foundry-cli-5an.1` | `docs/evidence/P1-exit-review.md`, `docs/evidence/req-traceability.json`, `cmd/foundry/writefree_e2e_test.go`, `cmd/foundry/testdata/writefree/`, `internal/archtest/quality_test.go` | 2026-07-31 |
| REQ-242 | P2 | `planned` | `go-foundry-cli-5pr`, `go-foundry-cli-j8h`, `go-foundry-cli-vu8` | `docs/evidence/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-243 | P3 | `planned` | `go-foundry-cli-66w`, `go-foundry-cli-1b7`, `go-foundry-cli-bm1` | `docs/evidence/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-244 | P4 | `planned` | `go-foundry-cli-7fm`, `go-foundry-cli-sek`, `go-foundry-cli-chf` | `docs/evidence/`, `cmd/foundry/testdata/` | 2026-07-30 |
| REQ-245 | P2 | `planned` | `go-foundry-cli-vu8`, `go-foundry-cli-bm1` | `docs/evidence/` | 2026-07-30 |
| REQ-246 | P3 | `planned` | `go-foundry-cli-k0o` | `docs/evidence/` | 2026-07-30 |
| REQ-247 | P2 | `planned` | `go-foundry-cli-vu8`, `go-foundry-cli-bm1`, `go-foundry-cli-bjt`, `go-foundry-cli-j8h.1` | `docs/evidence/` | 2026-07-30 |
| REQ-248 | S6 | `implemented` | `go-foundry-cli-o60`, `go-foundry-cli-hme`, `go-foundry-cli-dlv.1` | `docs/02-definitive-foundry-specification-revised-fable-5.md`, `AGENTS.md`, `docs/evidence/` | 2026-07-30 |


## Phase-exit citation slices

Exit reviews must attach or link the subset of rows for their phase with `status=verified`:

| Exit bead | Phase | Checklist anchor |
| --------- | ----- | ---------------- |
| `go-foundry-cli-0z4` | P1 (+ S6 E5) | REQ-241 + all P1 rows verified |
| `go-foundry-cli-5pr` | P2 | REQ-242 + all P2 rows verified |
| `go-foundry-cli-66w` | P3 | REQ-243 + all P3 rows verified |
| `go-foundry-cli-7fm` | P4 + DoD | REQ-244 + **entire matrix verified** (no planned or placeholder) |

---

*Generated for `go-foundry-cli-dlv.1`. Update rows in this file and
`req-traceability.json` together (JSON is the checker source of truth).*
