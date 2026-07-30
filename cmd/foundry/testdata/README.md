# testscript fixtures (`cmd/foundry/testdata`)

Skeleton for end-to-end `testscript` suites that drive the real `foundry`
binary (REQ-218 / Section 45.1).

Scripts are filled by later beads:

- **P1.8.a / `5an.1`** — write-free e2e: `validate`, `plan`, `catalog`, `version`
- **`j8h.2`** — generate e2e (cancel/failure/double-generation paths)
- Phase 3 — cross-platform expansion

Do not add product scripts here until the corresponding command constructors
exist. A placeholder `scaffold.txt` keeps the directory non-empty for
discoverability; it is not executed until a `TestScript` harness lands.
