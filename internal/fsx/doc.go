// Package fsx owns descriptor-relative destination filesystem operations
// (SPEC-FOUNDRY-002 Section 31, Sections 15.3–15.4; REQ-003/044/124–131/184).
//
// This is the ONLY package that mutates destination or staging filesystem
// state. It acquires the destination parent through a no-follow component
// walk with an explicit namespace-custody check, retains the parent directory
// descriptor for the transaction's life, and performs all existence checks,
// stage creation, and commit relative to that handle.
//
// Scope of P2.1.a (this leaf):
//
//   - No-follow parent component walk (Section 31.2)
//   - Namespace custody: reject shared-writable non-sticky → fs.namespace_not_private (31.3)
//   - Destination must not exist in any form (15.3, 31.4, REQ-003)
//   - Pre-commit parent reobservation → fs.parent_moved (REQ-124)
//
// Later leaves add stage create/rooted writer (P2.1.b), exclusive commit
// (P2.1.c), and preservation reporting (P2.1.d).
//
// Explicitly forbidden:
//
//   - Path-based MkdirTemp / RemoveAll for transactional steps
//   - Path-only check followed by path-based mutation
//   - Automatic stage deletion (Section 31.6)
//   - Following symbolic links among parent components
//
// Errors use internal/diagnostic identifiers (Appendix D). Logging records
// component basenames, open flags, custody verdicts, and refusal classes —
// never secrets or host home paths in golden streams.
//
// Layering (Section 42.3): may import diagnostic only among product packages.
// Must not import plan, render, toolrun, generate, cli, or testutil.
package fsx
