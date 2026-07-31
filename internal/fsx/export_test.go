//go:build unix

package fsx

import "testing"

// SetStageSuffixForTest replaces the stage name suffix generator with a
// fixed sequence (for EEXIST retry / exhaust tests). Returns a restore func.
// Not part of the production API surface.
func SetStageSuffixForTest(t *testing.T, suffixes []string) (restore func()) {
	t.Helper()
	prev := stageSuffix
	i := 0
	stageSuffix = func() (string, error) {
		if i >= len(suffixes) {
			// Fall back to real randomness after the scripted sequence.
			return randomHex(8)
		}
		s := suffixes[i]
		i++
		return s, nil
	}
	return func() { stageSuffix = prev }
}

// SetExclusiveRenameForTest replaces the exclusive no-replace rename primitive
// (for ENOTSUP/EXDEV/false-success injection). Returns a restore func.
// Not part of the production API surface.
func SetExclusiveRenameForTest(t *testing.T, fn func(parentFd int, stageName, destName string) error) (restore func()) {
	t.Helper()
	prev := exclusiveRenameFn
	exclusiveRenameFn = fn
	return func() { exclusiveRenameFn = prev }
}

// ObserveCommitForTest exposes observeCommit for classification injection tests.
func ObserveCommitForTest(parent *ParentHandle, stageName, destName string, recorded FileID, sysErr error) CommitObservation {
	return observeCommit(parent, stageName, destName, recorded, sysErr)
}

// MapUncommittedErrorForTest exposes errno → id mapping for unit tests.
func MapUncommittedErrorForTest(err error, stageName, destName string) (Identifier string, msg string) {
	id, m := mapUncommittedError(err, stageName, destName)
	return string(id), m
}
