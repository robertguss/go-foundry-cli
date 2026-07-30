package main_test

import (
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// TestScripts is the testscript harness skeleton (REQ-218).
// Real scripts under testdata/ are filled by P1 write-free e2e (5an.1) and
// later generate e2e beads. Until then this test is a deliberate skip so the
// BOM pin for rogpeppe/go-internal remains referenced and the harness compiles.
func TestScripts(t *testing.T) {
	t.Skip("testscript suites land with P1 e2e (5an.1); testdata/scaffold.txt is a placeholder")
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
	})
}
