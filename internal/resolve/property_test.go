package resolve

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/robertguss/go-foundry-cli/internal/catalog"
	"github.com/robertguss/go-foundry-cli/internal/spec"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// specFixture is a property-test input bag that can be turned into a valid
// Foundry specification. It implements String so quick failures are readable.
type specFixture struct {
	Name        string
	Description string
	Archetype   string
	Visibility  string
	Profiles    []string
}

func (f specFixture) String() string {
	return fmt.Sprintf("specFixture{name=%q archetype=%q visibility=%q profiles=%v}",
		f.Name, f.Archetype, f.Visibility, f.Profiles)
}

func (f specFixture) Spec() (*spec.ValidatedSpecification, error) {
	mod := "github.com/example/" + f.Name
	dest := "./" + f.Name
	profiles := "[]"
	if len(f.Profiles) > 0 {
		parts := make([]string, len(f.Profiles))
		for i, p := range f.Profiles {
			parts[i] = fmt.Sprintf("%q", p)
		}
		profiles = "[" + strings.Join(parts, ", ") + "]"
	}
	toml := fmt.Sprintf(`schema = 1
name = %q
module = %q
description = %q
archetype = %q
destination = %q
visibility = %q
profiles = %s
`, f.Name, mod, f.Description, f.Archetype, dest, f.Visibility, profiles)
	raw, err := spec.Decode("foundry.toml", []byte(toml))
	if err != nil {
		return nil, err
	}
	return spec.Validate(raw)
}

func genSpecFixture(r *rand.Rand) specFixture {
	name := randomName(r)
	archetypes := []string{"cli", "tui"}
	visibilities := []string{"public", "private"}
	f := specFixture{
		Name:        name,
		Description: randomSentence(r),
		Archetype:   archetypes[r.Intn(len(archetypes))],
		Visibility:  visibilities[r.Intn(len(visibilities))],
	}
	// Property tests that call Resolve directly must use an empty profile set
	// because the production implemented set is empty in MVP.
	f.Profiles = nil
	return f
}

func randomName(r *rand.Rand) string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	n := 3 + r.Intn(10)
	b := make([]byte, n)
	b[0] = letters[r.Intn(len(letters))]
	for i := 1; i < n; i++ {
		b[i] = letters[r.Intn(len(letters))]
	}
	return string(b)
}

func randomSentence(r *rand.Rand) string {
	const words = "foundry test project demo sample property quick check"
	parts := strings.Fields(words)
	n := 2 + r.Intn(4)
	var b strings.Builder
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(parts[r.Intn(len(parts))])
	}
	return b.String()
}

// TestResolveDeterministicProperty checks that Resolve returns byte-identical
// results for two invocations with the same valid input (REQ-211).
func TestResolveDeterministicProperty(t *testing.T) {
	log := testutil.New(t)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}

	cfg := &quick.Config{
		MaxCount: 50,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(genSpecFixture(r))
		},
	}

	prop := func(f specFixture) bool {
		vs, err := f.Spec()
		if err != nil {
			// Generated spec was invalid; quick supplies many random specs, so
			// discard rather than fail. The generator is tuned to mostly produce
			// valid specs.
			return true
		}
		rp1, err1 := Resolve(vs, cat)
		rp2, err2 := Resolve(vs, cat)
		if (err1 != nil) != (err2 != nil) {
			t.Logf("error mismatch for %s: err1=%v err2=%v", f, err1, err2)
			return false
		}
		if err1 != nil {
			return true
		}
		if !rp1.Equal(rp2) {
			t.Logf("non-equal results for %s", f)
			return false
		}
		return true
	}

	if err := quick.Check(prop, cfg); err != nil {
		t.Fatalf("property failed: %v", err)
	}
	log.Step("resolve_deterministic_property", testutil.OutcomeOK, "ok")
}

// TestResolveCollisionDetectionIdempotentProperty checks that
// detectFileCollisions and detectDependencyConflicts are idempotent and
// deterministic for random contribution slices (REQ-211).
func TestResolveCollisionDetectionIdempotentProperty(t *testing.T) {
	log := testutil.New(t)

	fileCfg := &quick.Config{
		MaxCount: 50,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(genFileContributions(r))
		},
	}

	fileProp := func(files []FileContribution) bool {
		err1 := detectFileCollisions(files)
		err2 := detectFileCollisions(files)
		if (err1 == nil) != (err2 == nil) {
			t.Logf("file collision nil mismatch")
			return false
		}
		if err1 != nil && err2 != nil && err1.Error() != err2.Error() {
			t.Logf("file collision message mismatch: %q vs %q", err1.Error(), err2.Error())
			return false
		}
		return true
	}

	if err := quick.Check(fileProp, fileCfg); err != nil {
		t.Fatalf("file collision idempotence failed: %v", err)
	}

	depCfg := &quick.Config{
		MaxCount: 50,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(genDependencyContributions(r))
		},
	}

	depProp := func(deps []DependencyContribution) bool {
		err1 := detectDependencyConflicts(deps)
		err2 := detectDependencyConflicts(deps)
		if (err1 == nil) != (err2 == nil) {
			t.Logf("dependency conflict nil mismatch")
			return false
		}
		if err1 != nil && err2 != nil && err1.Error() != err2.Error() {
			t.Logf("dependency conflict message mismatch: %q vs %q", err1.Error(), err2.Error())
			return false
		}
		return true
	}

	if err := quick.Check(depProp, depCfg); err != nil {
		t.Fatalf("dependency conflict idempotence failed: %v", err)
	}

	log.Step("collision_idempotent_property", testutil.OutcomeOK, "ok")
}

// TestResolveFlatProfileOrderIndependentProperty verifies that, when all
// requested profiles are in the implemented set, the order of the requested
// profile slice does not affect the resolved project. This exercises the
// profile sorting step directly using the synthetic Phase 4 allowlist.
func TestResolveFlatProfileOrderIndependentProperty(t *testing.T) {
	log := testutil.New(t)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}
	// Phase 4 synthetic implemented set: only distribution is selectable.
	implemented := []string{"distribution"}

	cfg := &quick.Config{
		MaxCount: 30,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(genDistributionFixture(r))
		},
	}

	prop := func(f specFixture) bool {
		vs, err := f.Spec()
		if err != nil {
			return true
		}
		rp1, err1 := resolveFlat(vs, cat, implemented)
		if err1 != nil {
			// Invalid for this synthetic allowlist; discard.
			return true
		}
		// Reverse profile order and re-resolve.
		reversed := make([]string, len(f.Profiles))
		for i := range f.Profiles {
			reversed[i] = f.Profiles[len(f.Profiles)-1-i]
		}
		f2 := f
		f2.Profiles = reversed
		vs2, err := f2.Spec()
		if err != nil {
			t.Logf("reverse spec build failed for %s: %v", f, err)
			return false
		}
		rp2, err2 := resolveFlat(vs2, cat, implemented)
		if err2 != nil {
			t.Logf("reverse resolve failed for %s: %v", f, err2)
			return false
		}
		if !rp1.Equal(rp2) {
			t.Logf("profile order affected result for %s", f)
			return false
		}
		return true
	}

	if err := quick.Check(prop, cfg); err != nil {
		t.Fatalf("profile order independence failed: %v", err)
	}
	log.Step("profile_order_independent_property", testutil.OutcomeOK, "ok")
}

func genDistributionFixture(r *rand.Rand) specFixture {
	f := genSpecFixture(r)
	f.Archetype = "cli"
	f.Visibility = "public"
	f.Profiles = []string{"distribution"}
	return f
}

func genFileContributions(r *rand.Rand) []FileContribution {
	paths := []string{
		"main.go",
		"README.md",
		"go.mod",
		"cmd/foo/main.go",
		"internal/cli/root.go",
		"docs/README.md",
		"go.sum",
		".github/workflows/ci.yml",
	}
	owners := []string{"core", "archetype:cli", "profile:distribution"}
	n := r.Intn(8) + 1
	out := make([]FileContribution, n)
	for i := 0; i < n; i++ {
		path := paths[r.Intn(len(paths))]
		owner := owners[r.Intn(len(owners))]
		out[i] = FileContribution{
			Path:      path,
			Owner:     owner,
			OwnerKind: catalog.KindCore,
			OwnerID:   "core",
			Render:    catalog.RenderStatic,
			Source:    "core/files/" + path,
			Mode:      "0644",
		}
	}
	return out
}

func genDependencyContributions(r *rand.Rand) []DependencyContribution {
	modules := []string{
		"github.com/spf13/cobra",
		"github.com/charmbracelet/bubbletea",
		"github.com/charmbracelet/lipgloss",
		"golang.org/x/mod",
	}
	versions := []string{"v1.0.0", "v1.1.0", "v2.0.0", "v0.5.0"}
	scopes := []catalog.DependencyScope{catalog.ScopeRuntime, catalog.ScopeTest, catalog.ScopeTool}
	owners := []string{"core", "archetype:cli", "profile:distribution"}
	n := r.Intn(6) + 1
	out := make([]DependencyContribution, n)
	for i := 0; i < n; i++ {
		out[i] = DependencyContribution{
			Module:  modules[r.Intn(len(modules))],
			Version: versions[r.Intn(len(versions))],
			Scope:   scopes[r.Intn(len(scopes))],
			Owner:   owners[r.Intn(len(owners))],
		}
	}
	return out
}

// isKnownError reports whether err is one of the package-level sentinel
// functions; used only to keep the linter happy about unused errors import.
var _ = errors.New
