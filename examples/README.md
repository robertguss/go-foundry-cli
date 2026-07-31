# Foundry examples

Copy-paste **Project Specifications** for humans and agents. These fixtures are
product surface (not optional docs): use them instead of inventing fields.

**Authority:** [SPEC-FOUNDRY-002](../docs/02-definitive-foundry-specification-revised-fable-5.md)
(Sections 14–15 field contract, Appendix B canonical examples, Appendix D error
ids). Do not invent product behavior outside that document.

## Agent workflow (validate → plan dry-run → generate)

1. **Copy** a valid example (do not start from a blank file).
2. **Edit** only what you need: `name`, `module` (final path segment **must**
   equal `name`), `description`, `destination` (basename **must** equal
   `name`), and optionally `archetype` (`cli` or `tui`).
3. **Never invent profiles.** For MVP set or leave:
   ```toml
   profiles = []
   ```
   The only profile ID defined by the specification is `distribution`
   (post-MVP). `configuration` and `local-persistence` are **not** profile
   IDs — they fail `resolve.unknown_profile`. After generate, owners add config
   or persistence by hand using the Section 21 recipes:
   [`docs/recipes/configuration.md`](../docs/recipes/configuration.md) and
   [`docs/recipes/local-persistence.md`](../docs/recipes/local-persistence.md).
4. **Validate** (no filesystem writes):
   ```bash
   foundry validate --spec examples/minimal-cli.toml
   # or: foundry validate --spec path/to/your.toml
   ```
5. **Plan** — this is the **authoritative dry-run** (Generation Plan JSON;
   still no writes). There is no separate `--dry-run` flag:
   ```bash
   foundry plan --spec examples/minimal-cli.toml
   foundry plan --spec examples/minimal-cli.toml --verify default
   foundry plan --spec examples/minimal-cli.toml --verify strict
   ```
6. **Generate** only after plan looks right (Phase 2+ for CLI; Phase 3+ for TUI):
   ```bash
   foundry generate --spec path/to/your.toml
   # optional: --dest <path> overrides destination (recorded in plan; generate owns writes)
   ```

Until `validate` / `plan` ship in Phase 1, build the scaffold binary from the
repo root (`CGO_ENABLED=0 go build -o foundry ./cmd/foundry`) and re-run the
commands above once those subcommands exist.

## Files

| File | Role | Phase 1 expectation |
| ---- | ---- | ------------------- |
| [`minimal-cli.toml`](minimal-cli.toml) | Fully valid private CLI | `validate` + `plan` succeed |
| [`minimal-tui.toml`](minimal-tui.toml) | Shape-valid private TUI | Schema-valid; plan either succeeds **or** fails with the exact resolution error for an archetype not yet in the embedded catalog (TUI catalog content is Phase 3). Do **not** weaken the schema. |
| [`appendix-b-private-cli.toml`](appendix-b-private-cli.toml) | Appendix B private CLI (canonical) | `validate` succeeds; plan succeeds when CLI catalog is present |
| [`appendix-b-private-tui.toml`](appendix-b-private-tui.toml) | Appendix B private TUI (canonical) | Schema-valid; same Phase 1 TUI note as `minimal-tui.toml` |
| [`appendix-b-public-cli.toml`](appendix-b-public-cli.toml) | Appendix B public + `distribution` | Spec-layer validate OK; plan/resolve rejects `distribution` until that profile ships (`resolve.unknown_profile`) |
| [`invalid-unknown-field.toml`](invalid-unknown-field.toml) | Negative: unknown key | Exit 2, id **`spec.unknown_field`** |
| [`invalid-bad-profile.toml`](invalid-bad-profile.toml) | Negative: non-profile / unimplemented ID | Exit 2, id **`resolve.unknown_profile`** |
| [`invalid-bad-name.toml`](invalid-bad-name.toml) | Negative: name rule | Exit 2, id **`spec.invalid_field`** |

Full per-id negative matrix for e2e lives under
[`cmd/foundry/testdata/specs/`](../cmd/foundry/testdata/specs/) (exported by
P1.2.c / **go-foundry-cli-d0i**).

### Invalid fixtures — exact error ids

| Fixture | Injected fault | Expected `domain.reason` |
| ------- | -------------- | ------------------------ |
| `invalid-unknown-field.toml` | top-level `author` | `spec.unknown_field` |
| `invalid-bad-profile.toml` | `profiles = ["configuration"]` | `resolve.unknown_profile` |
| `invalid-bad-name.toml` | `name = "bad_name"` (underscore) | `spec.invalid_field` |

Comments at the top of each invalid file restate the expected id for e2e
assertions (bead **go-foundry-cli-5an.1** write-free testscripts consume these
paths).

### TUI note (Phase 1 vs Phase 3)

`minimal-tui.toml` uses `archetype = "tui"`, which is a legal Section 14.3
value. Early Phase 1 may not yet embed full TUI archetype catalog content.
Consumers (**5an.1** and later) must accept:

- full `plan` success once TUI is in the catalog, **or**
- a single exact machine-readable resolution failure (not a schema weaken,
  not a silent skip).

CLI (`minimal-cli.toml`) is the Phase 1 green path for validate+plan.

## Field cheatsheet (do not invent keys)

Required: `schema` (exactly `1`), `name`, `module`, `description`, `archetype`,
`destination`.

Optional: `binary` (default `name`), `visibility` (`private`\|`public`,
default `private`), `profiles` (default `[]`), `[git] init` (default `true`),
`[git] initial_branch` (default `"main"`).

Unknown fields and tables are fatal (`spec.unknown_field`). No secrets, no
env interpolation, no includes.

## Related docs

| Doc | Role |
| --- | ---- |
| [SPEC-FOUNDRY-002](../docs/02-definitive-foundry-specification-revised-fable-5.md) | Implementation authority |
| [docs/dev/testing.md](../docs/dev/testing.md) | Unit vs e2e, step logger, goldens, build tags |
| [README.md](../README.md) | Repo quickstart (validate → plan → generate) |
| [Configuration recipe](../docs/recipes/configuration.md) | §21.1 post-generation guidance — **not** a profile ID |
| [Local persistence recipe](../docs/recipes/local-persistence.md) | §21.2 post-generation guidance — **not** a profile ID |

## Consumers

- **go-foundry-cli-5an.1** — write-free e2e testscripts: valid CLI green;
  invalids assert exact error ids; TUI documents plan-or-exact-error.
- **go-foundry-cli-6wj** — validate/plan unit path may also load these fixtures.
