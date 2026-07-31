# testscript fixtures (`cmd/foundry/testdata`)

End-to-end `testscript` suites drive the real `foundry` binary (REQ-218 /
Section 45.1).

## Write-free e2e (`writefree/`) — P1.8.a / `5an.1`

| Script | Covers |
| ------ | ------ |
| `version.txt` | version text/JSON fields, quiet |
| `catalog.txt` | list/show goldens-shape, unknown id |
| `validate_examples.txt` | examples/ + Appendix B fixtures |
| `validate_invalid.txt` | exact error ids (examples + specs/invalid) |
| `plan.txt` | dry-run plan, verify modes, plan_sha256 stability |
| `flags.txt` | quiet/verbose/color/JSON; banned tokens |
| `stdin.txt` | `--spec -` validate/plan |
| `profiles.txt` | configuration / local-persistence / typos |
| `generate_hardstop.txt` | Phase-1 refusal, zero FS mutation |
| `purity_snapshot.txt` | no destination files from write-free cmds |

Run:

```bash
go test ./cmd/foundry -run TestWriteFree -count=1
go test ./cmd/foundry -run 'TestWriteFree' -count=1 -v   # step logs
```

Companion Go e2e (step logger + optional Linux strace purity):

```bash
go test ./cmd/foundry -run 'TestWriteFreeVerbose|TestWriteFreePurity' -count=1 -v
```

## Spec fixtures (`specs/`)

Project Specification fixtures for write-free e2e were **exported by
P1.2.c (`go-foundry-cli-d0i`)**:

- `specs/valid/` — Appendix B + minimal examples
- `specs/invalid/` — one fixture per applicable Appendix D `spec.*` id
  (plus mirrors of `examples/invalid-*.toml`)

See [`specs/README.md`](specs/README.md). Product copy-paste surface remains
under [`examples/`](../../../examples/).

## Plan/generate equality (`plan_generate/`) — P2.5.f / `j8h.4`

Section 13.3 defect class: the plan a user inspects is byte-equal (via
`plan_sha256`) to the plan `generate` executes under the same flags.

| Script | Covers |
| ------ | ------ |
| `equality.txt` | plan JSON vs generate `plan_sha256`; default/strict; `--dest`; smoke-cli |

Run:

```bash
go test ./cmd/foundry -run TestPlanGenerateEquality -count=1
```

Package + CLI property suites (write-free, fake lifecycle):

```bash
go test ./internal/cli -run TestPlanGenerateByteEquality -count=2
go test ./integration/fixtures -run TestPlanGeneratePackageByteEquality -count=2
```

## Generate e2e (`generate/`) — P2.5.d / `j8h.2`

Process-boundary scripts for real `foundry generate`. Full matrix (cancel,
stream injection, REQ-133, go test of generated tree, failure artifacts) lives
in [`integration/generate/`](../../../integration/generate/).

| Script | Covers |
| ------ | ------ |
| `success_default.txt` | clean commit, default verify, network disclosure |
| `success_strict.txt` | strict verify + govulncheck disclosure |
| `double_generation.txt` | plan_sha256 equality across two generates (REQ-010 smoke) |
| `preexisting_dest.txt` | exit 2 `fs.destination_exists` |
| `quiet_progress.txt` | `--quiet` + Section 29.2 progress names |

Run:

```bash
go test ./cmd/foundry -run TestGenerateE2E -count=1
go test -count=1 -timeout 15m ./integration/generate/
```

CI: `ubuntu-latest-generate-e2e` / `macos-latest-generate-e2e` with
`FOUNDRY_GENERATE_E2E_ARTIFACT_DIR` failure dumps (stage+cause in filenames).

Phase 3 — cross-platform expansion (REQ-218 full matrix).

`scaffold.txt` is a historical placeholder and is not executed.
