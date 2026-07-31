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
