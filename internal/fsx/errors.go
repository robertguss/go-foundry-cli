package fsx

import (
	"github.com/robertguss/go-foundry-cli/internal/diagnostic"
)

// Convenience constructors for Appendix D fs.* errors. Location is always a
// path (Section 38.2). Remediation defaults come from the diagnostic registry.

func errUnsafePath(path, msg string) *diagnostic.FoundryError {
	return diagnostic.New(diagnostic.IDFSUnsafePath, msg, diagnostic.PathLocation(path))
}

func errParentMissing(path, msg string) *diagnostic.FoundryError {
	return diagnostic.New(diagnostic.IDFSParentMissing, msg, diagnostic.PathLocation(path))
}

func errNamespaceNotPrivate(path, msg string) *diagnostic.FoundryError {
	return diagnostic.New(diagnostic.IDFSNamespaceNotPrivate, msg, diagnostic.PathLocation(path))
}

func errDestinationExists(path, msg string) *diagnostic.FoundryError {
	return diagnostic.New(diagnostic.IDFSDestinationExists, msg, diagnostic.PathLocation(path))
}

func errParentMoved(path, msg string) *diagnostic.FoundryError {
	return diagnostic.New(diagnostic.IDFSParentMoved, msg, diagnostic.PathLocation(path))
}

// wrapCause attaches a low-level cause without changing the identifier.
func wrapCause(fe *diagnostic.FoundryError, cause error) *diagnostic.FoundryError {
	if fe == nil || cause == nil {
		return fe
	}
	return diagnostic.Wrap(fe.ID(), fe.Message(), fe.Location(), cause)
}
