package catalog_test

import (
	"path"
	"sort"
	"strings"
	"testing"

	"github.com/robertguss/go-foundry-cli/internal/catalog"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// TestDistributionProfileTree locks Section 20 owned files (bead chf / REQ-076).
func TestDistributionProfileTree(t *testing.T) {
	log := testutil.New(t)
	log.Phase("distribution_tree")
	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	dist, ok := c.Manifest("distribution")
	if !ok || dist == nil {
		log.Fail("manifest", "distribution missing")
	}
	log.Assert("kind", dist.Kind == catalog.KindProfile, catalog.KindProfile, dist.Kind)
	want := []string{
		".github/workflows/dependency-review.yml",
		".github/workflows/release.yml",
		".goreleaser.yaml",
		"CONTRIBUTING.md",
		"SECURITY.md",
		"docs/releasing.md",
	}
	sort.Strings(want)
	got := make([]string, 0, len(dist.Files))
	for _, f := range dist.Files {
		got = append(got, f.Path)
		src := path.Join(dist.UnitDir, f.Source)
		if _, err := c.Read(src); err != nil {
			log.Fail("source", src+": "+err.Error())
		}
	}
	sort.Strings(got)
	log.Assert("paths_equal", equalStrings(got, want), true, equalStrings(got, want))
	log.Assert("no_runtime_deps", len(dist.Dependencies) == 0, 0, len(dist.Dependencies))
	// releasing.md must block publication without license.
	raw, _ := c.Read(path.Join(dist.UnitDir, "files/releasing.md"))
	log.Assert("license_block", strings.Contains(string(raw), "LICENSE"), true, false)
	log.Assert("compat_cli_tui", len(dist.CompatibleArchetypes) == 2, 2, len(dist.CompatibleArchetypes))
	log.Assert("requires_public", dist.RequiresVisibility == "public", "public", dist.RequiresVisibility)
	log.Step("path_count", testutil.OutcomeOK, "n="+itoa(len(got)))
	log.PhaseEnd("distribution_tree", testutil.OutcomeOK)
}
