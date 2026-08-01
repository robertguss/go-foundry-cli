# Session handoff

**Date:** 2026-08-01  
**Branch:** `main` (must be clean and up to date with `origin/main`)  
**Last commit:** `eccaf04` — *Harden post-review test follow-through (n0y)*  
**Issue tracker:** `bd` (Beads). Run `bd prime` first. Do **not** use TodoWrite / markdown TODO lists for work tracking.

This file is the on-ramp for the next agent or human session. Prefer **SPEC-FOUNDRY-002** and `bd` over inventing scope.

---

## 1. One-line state

Post-hardening follow-through is **done and pushed**. Test suite is strong. The **only open beads** are operator residual: **run `make product-e2e` on macOS MBP**. No engineering test epic is open.

---

## 2. Open beads (do these next)

| ID | Priority | Title | Who |
| -- | -------- | ----- | --- |
| **`go-foundry-cli-mpc`** | P1 | Verify `make product-e2e` on macOS (MBP) | **Human on MacBook only** |
| `go-foundry-cli-874.9.2` | P1 | [H2] macOS MBP product-e2e | Closes when `mpc` closes |
| `go-foundry-cli-874.9` | P2 | §H Platforms (H1–H2) | Closes when H2 closes (H1 already done) |
| `go-foundry-cli-874` | P2 | Product E2E inventory checklist epic | Closes when all children closed |
| `go-foundry-cli-q8b` | P2 | Product E2E residual / operator verification | Closes when `mpc` closes |

```bash
bd show go-foundry-cli-mpc
bd ready
```

### Close order after MBP green

```bash
bd close go-foundry-cli-mpc --reason="make product-e2e green on MBP; <duration/notes>"
bd close go-foundry-cli-874.9.2 --reason="H2 verified via mpc"
bd close go-foundry-cli-874.9 --reason="H1 Linux + H2 macOS complete"
bd close go-foundry-cli-874 --reason="All inventory rows verified"
bd close go-foundry-cli-q8b --reason="Operator residuals complete"
```

If MBP **fails**: keep `mpc` open; create bug beads with logs; fix on Linux if portable, re-run on MBP.

---

## 3. MBP operator checklist (primary next work)

Authority: [`docs/dev/product-e2e-plan.md`](docs/dev/product-e2e-plan.md) §2 and §7.

```bash
# 1. Same commit as Linux green (or current main)
git status   # clean preferred
git pull

# 2. Exact catalog pin for generate paths
# go1.26.5 under GOTOOLCHAIN=local — see README / FOUNDRY_GO_BIN
export FOUNDRY_GO_BIN="${FOUNDRY_GO_BIN:-}"  # set if PATH pin is wrong

# 3. Full product bar (NOT a CI job; ~15–40 min warm)
make product-e2e

# 4. Optional artifacts
# export FOUNDRY_DOGFOOD_ARTIFACT_DIR="$PWD/docs/evidence/product-e2e-macos"
# export FOUNDRY_GENERATE_E2E_ARTIFACT_DIR="$PWD/docs/evidence/product-e2e-macos-generate"
```

Linux already green: [`docs/evidence/product-e2e-linux.md`](docs/evidence/product-e2e-linux.md).

**Agents on Linux cannot close `mpc`.** Document that and stop, or fix CI/product bugs that block MBP if the operator pastes failures.

---

## 4. What just shipped (n0y / eccaf04)

Epic **`go-foundry-cli-n0y`** (closed) implemented the fresh-eyes review of wet/79a test work:

| Area | Change |
| ---- | ------ |
| E8 wrong Go | `TestGenerateWrongGoVersionProductProbe` in `integration/generate/wrong_go_test.go` — closed `b0z`, `874.6.8` |
| Property tests | Shared `internal/testutil.SpecFixture`; bare + distribution + invalid profiles in plan/resolve |
| Concurrent generate | `TestGenerateConcurrentSameParentDistinctBasenames` in `conflict_test.go` |
| Path fuzz | `FuzzSafeOutputPathNeverPanics` in `internal/render/path_fuzz_test.go` |
| Coverage CI | Total ≥86%; generate/fsx/plan ≥80%; cli ≥85%; resolve ≥90%; cmd/foundry ≥50% (honest) |
| Windows CI | Hard gate (no `continue-on-error`); **compile hygiene only**, not product support |
| Docs | `docs/dev/testing.md` CI matrix; risk register Darwin PASS; CLAUDE.md build cmds; README platforms |

Related closed epics (historical):

- **`go-foundry-cli-wet`** — comprehensive test suite hardening  
- **`go-foundry-cli-79a`** — product E2E plan + `make product-e2e` + Linux green  

---

## 5. Project rules (non-negotiable)

1. **SPEC-FOUNDRY-002** is sole product authority:  
   [`docs/02-definitive-foundry-specification-revised-fable-5.md`](docs/02-definitive-foundry-specification-revised-fable-5.md)
2. **`bd` for all task tracking** — claim before code; close with reasons; `bd dolt push` on session end  
3. **Session complete only after push:**

   ```bash
   git pull --rebase
   bd dolt push
   git push
   git status   # must show up to date with origin
   ```

4. Testing guide: [`docs/dev/testing.md`](docs/dev/testing.md)  
5. Product E2E plan: [`docs/dev/product-e2e-plan.md`](docs/dev/product-e2e-plan.md)  
6. Agent instructions: [`AGENTS.md`](AGENTS.md), [`CLAUDE.md`](CLAUDE.md)

---

## 6. Platforms

| Platform | Product | CI / tests |
| -------- | ------- | ---------- |
| **Linux** | Full support | Primary unit, race, hostile, generate-e2e; product-e2e green |
| **macOS** | Full support | unit + generate-e2e + darwin-evidence; **product-e2e still operator (`mpc`)** |
| **Windows** | **Not a product platform** | Hard-gated unit job for stubs/build tags only |

---

## 7. Commands (suite budget)

```bash
# Fast (default agent loop)
go test -count=1 ./internal/...
go test ./cmd/foundry -run TestWriteFree -count=1
go vet ./...
gofmt -l .

# Medium — generate path changes
go test -count=1 -timeout 15m ./integration/generate/

# Full product bar (local/agent only — NOT CI)
make product-e2e

# Hostile / sentinel
make hostile
make sentinel

# Docs / testscripts
make docs-validate
make lint-testscripts

# Build product binary
CGO_ENABLED=0 go build -o /tmp/foundry ./cmd/foundry
```

Property determinism (also in CI unit job):

```bash
go test -count=10 ./internal/resolve ./internal/plan -run 'Property'
```

---

## 8. Architecture (one screen)

```
spec → catalog/resolve → plan → render → fsx (stage/commit)
     → toolrun (go/git) → verify → report/cli
```

Embedded catalog under `catalog/`. Product entry: `cmd/foundry` → `internal/cli`.  
Generate is the only mutating command; validate/plan are write-free.

---

## 9. CI map (truth)

Primary: [`.github/workflows/ci.yml`](.github/workflows/ci.yml)

- unit (ubuntu + macos), **windows-unit hard gate**, coverage floors, race  
- catalog-digest, golden-matrix, sentinel, hostile-fsx, generate-e2e  

Also: bench-regression, perf-*, flaky (soft), strict (weekly fuzz/govulncheck), darwin-evidence, docs-validate, lint-testscripts.

**Watch after n0y:** first CI runs may fail on Windows hard gate or package coverage floors — fix if red; do not re-soften Windows without a bead + policy decision.

`make product-e2e` is **intentionally not** a CI job.

---

## 10. What NOT to start next

- Another large coverage / wet-style test epic  
- More residual/coverage line-chasing (`coverage_test.go` filler)  
- Wiring product-e2e into CI  
- Mutation testing (low priority)  
- Closing `mpc` from a Linux agent without operator evidence  

Prefer **product/SPEC feature work** once MBP residual is closed (or create explicit beads for any new engineering).

---

## 11. Optional Linux-session work (if MBP not available)

If the operator is not running MBP this session, useful Linux-only tasks (file beads first):

1. Inspect latest GitHub Actions on `main` for `eccaf04` — fix Windows/coverage regressions.  
2. Spot-check flaky workflow artifacts if any flake reports exist.  
3. Real product work from SPEC / phase plan — not more test infrastructure by default.

```bash
bd create --title="..." --description="..." --type=task --priority=2
bd update <id> --claim
```

---

## 12. Key paths

| Path | Role |
| ---- | ---- |
| `docs/02-definitive-foundry-specification-revised-fable-5.md` | Spec authority |
| `docs/dev/testing.md` | Test layers, CI, tags, suite budget |
| `docs/dev/product-e2e-plan.md` | Product E2E inventory + MBP checklist |
| `docs/evidence/product-e2e-linux.md` | Linux product-e2e evidence |
| `docs/evidence/req-traceability.md` / `.json` | REQ→test matrix (125 verified) |
| `docs/evidence/risk-register-status.md` | Residual risks (Darwin PASS; MBP open) |
| `Makefile` | `product-e2e`, `hostile`, `sentinel`, `docs-validate`, … |
| `integration/generate/` | Generate e2e + E8 wrong-Go + concurrent |
| `integration/dogfood/` | Full dogfood / product matrix |
| `internal/testutil/propfixture.go` | Shared property fixtures |
| `catalog/versions.toml` | Go pin, action SHAs, locks |

---

## 13. Persistent memory (bd)

```bash
bd memories post-hardening
# or: bd memories n0y
```

Known memory theme: platforms Linux+macOS; Windows compile hygiene; E8 automated; property fixtures in testutil; residual = `mpc`.

---

## 14. Session close protocol (again)

Work is **not** done until:

1. Issues updated/closed in `bd`  
2. Quality gates green for any code change  
3. `git pull --rebase && bd dolt push && git push`  
4. `git status` shows **up to date with origin**  

Never leave commits only local. Never say “ready to push when you are.”

---

## 15. Suggested first message for next agent

```text
Read HANDOFF.md. Run bd prime and bd ready.

Primary open work is go-foundry-cli-mpc (macOS make product-e2e).
If this session is on Linux only: check CI health for eccaf04 (windows-unit
hard gate + coverage package floors); do not invent a new test epic.
If operator provides MBP results: close mpc and the 874/q8b residual tree.
Use bd for all task tracking. Push before ending.
```
