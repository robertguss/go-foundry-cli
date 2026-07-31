// Package fsx owns descriptor-relative destination filesystem operations
// (SPEC-FOUNDRY-002 Section 31, Sections 15.3–15.4; REQ-003/044/124–131/184).
//
// This is the ONLY package that mutates destination or staging filesystem
// state. It acquires the destination parent through a no-follow component
// walk with an explicit namespace-custody check, retains the parent directory
// descriptor for the transaction's life, and performs all existence checks,
// stage creation, and commit relative to that handle.
//
// Implemented (P2.1.a + P2.1.b):
//
//   - No-follow parent component walk (Section 31.2)
//   - Namespace custody: reject shared-writable non-sticky → fs.namespace_not_private (31.3)
//   - Destination must not exist in any form (15.3, 31.4, REQ-003)
//   - Pre-commit parent reobservation → fs.parent_moved (REQ-124)
//   - Exclusive stage create relative to parent fd: 0700, `.foundry-<name>-<random>`,
//     bounded EEXIST retries (16) (Section 31.5 / REQ-125)
//   - RootedWriter bound to stage object (os.Root / openat family); identity
//     verified before writes; exact modes via fchmod (REQ-125/184)
//
// Later leaves add exclusive commit (P2.1.c) and preservation reporting (P2.1.d).
//
// Explicitly forbidden:
//
//   - Path-based MkdirTemp / RemoveAll for transactional steps
//   - Path-only check followed by path-based mutation
//   - Automatic stage deletion (Section 31.6) — Stage has no Delete/Remove API
//   - Following symbolic links among parent components
//   - Exposing raw host paths for mutation through RootedWriter
//
// Errors use internal/diagnostic identifiers (Appendix D). Logging records
// component basenames, open flags, custody verdicts, refusal classes, stage
// basenames, attempt counts, and identities (dev/ino) — never secrets or
// host home paths in golden streams.
//
// Layering (Section 42.3): may import diagnostic only among product packages.
// Must not import plan, render, toolrun, generate, cli, or testutil.
package fsx
