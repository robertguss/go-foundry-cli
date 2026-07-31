# Foundry CLI dogfood (Section 52 / REQ-242 / REQ-245 / REQ-247)

Early Phase 2 dogfood begins the moment one CLI fixture passes real-platform
transaction + default verification. This directory holds **Foundry-owned inputs**
for that exercise — not the independent dogfood repositories themselves.

**Authority:** [SPEC-FOUNDRY-002](../docs/02-definitive-foundry-specification-revised-fable-5.md)
Sections 49, 52, 60; REQ-242, REQ-245, REQ-247.

## Sequence

| Step | Artifact | Role |
| ---- | -------- | ---- |
| 1 | `integration/fixtures/foundry-smoke-cli/` | Disposable generate → build → test → help/version |
| 2 | [`repo-map/`](repo-map/) | Real project: inventory CLI; first domain command added **manually** after generate |

## Independence (normative)

- Dogfood repositories stay **independent** and evolve manually after first generate.
- Foundry **never** modifies an existing project; comparisons use freshly generated siblings.
- Generated trees are written to a **custody-safe temp parent** (`0700` under sticky `/tmp`), not into this repository.
- Spec + post-generate overlay sources live here for reproducibility; they are not catalog content.

## Automated support

```bash
# Script: generate smoke-cli into a temp parent, run its tests, exercise help/version
./scripts/dogfood-cli.sh

# Go tests with step logger (complements j8h.2; does not replace it)
go test -count=1 -timeout 10m ./integration/dogfood/
```

Evidence lands under [`docs/evidence/dogfood-cli-*.md`](../docs/evidence/) and
[`docs/evidence/dogfood-cli-logs/`](../docs/evidence/dogfood-cli-logs/).

## Non-goals

- Not a substitute for the full generate e2e matrix (`j8h.2`) or hostile suite (`qd8`).
- Not TUI dogfood (`foundry-smoke-tui` / `worktree-status` — Phase 3).
- Not absolute performance gates (Section 49 baselines are **seeded** here; full capture scripts are `j8h.1`).
- Not agent acceptance scenarios (Section 52.3 / `k0o`).
