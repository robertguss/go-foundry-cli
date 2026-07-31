package plan_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/robertguss/go-foundry-cli/internal/catalog"
	"github.com/robertguss/go-foundry-cli/internal/plan"
	"github.com/robertguss/go-foundry-cli/internal/spec"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// specFixture is a property-test input bag that can be turned into a valid
// Foundry specification. It matches the shape used by the resolve property
// tests so the two suites stay aligned.
type specFixture struct {
	Name        string
	Description string
	Archetype   string
	Visibility  string
	// MVP: profiles are always empty because the production implemented set is
	// empty. Permutation tests below still exercise Validate/Pipeline determinism.
	Profiles []string
}

func (f specFixture) String() string {
	return fmt.Sprintf("specFixture{name=%q archetype=%q visibility=%q profiles=%v}",
		f.Name, f.Archetype, f.Visibility, f.Profiles)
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

func genSpecFixture(r *rand.Rand) specFixture {
	archetypes := []string{"cli", "tui"}
	visibilities := []string{"public", "private"}
	return specFixture{
		Name:        randomName(r),
		Description: randomSentence(r),
		Archetype:   archetypes[r.Intn(len(archetypes))],
		Visibility:  visibilities[r.Intn(len(visibilities))],
		Profiles:    nil,
	}
}

func (f specFixture) toTOML(order []string) (string, error) {
	mod := "github.com/example/" + f.Name
	dest := "./" + f.Name
	fields := map[string]string{
		"schema":      "1",
		"name":        fmt.Sprintf("%q", f.Name),
		"module":      fmt.Sprintf("%q", mod),
		"description": fmt.Sprintf("%q", f.Description),
		"archetype":   fmt.Sprintf("%q", f.Archetype),
		"destination": fmt.Sprintf("%q", dest),
		"visibility":  fmt.Sprintf("%q", f.Visibility),
		"profiles":    "[]",
	}
	if len(f.Profiles) > 0 {
		parts := make([]string, len(f.Profiles))
		for i, p := range f.Profiles {
			parts[i] = fmt.Sprintf("%q", p)
		}
		fields["profiles"] = "[" + strings.Join(parts, ", ") + "]"
	}

	var b strings.Builder
	for _, k := range order {
		v, ok := fields[k]
		if !ok {
			return "", fmt.Errorf("unknown field %q", k)
		}
		b.WriteString(k)
		b.WriteString(" = ")
		b.WriteString(v)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

func (f specFixture) validate(t *testing.T, order []string) *spec.ValidatedSpecification {
	t.Helper()
	toml, err := f.toTOML(order)
	if err != nil {
		t.Fatalf("toTOML: %v", err)
	}
	raw, err := spec.Decode("foundry.toml", []byte(toml))
	if err != nil {
		t.Fatalf("spec.Decode: %v", err)
	}
	vs, err := spec.Validate(raw)
	if err != nil {
		t.Fatalf("spec.Validate for %s: %v", f, err)
	}
	return vs
}

// TestPlanDeterministicProperty verifies that the canonical plan JSON is
// identical for two separate Pipeline invocations with the same valid spec
// (REQ-211 / Section 28).
func TestPlanDeterministicProperty(t *testing.T) {
	log := testutil.New(t)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}

	cfg := &quick.Config{
		MaxCount: 30,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(genSpecFixture(r))
		},
	}

	prop := func(f specFixture) bool {
		vs := f.validate(t, fieldOrderA)
		dest := fixedDestination(vs.Destination(), plan.ObservationAbsent)
		opts := defaultPipelineOpts(dest)
		p1, err := plan.Pipeline(vs, cat, opts)
		if err != nil {
			t.Logf("Pipeline failed for %s: %v", f, err)
			return false
		}
		p2, err := plan.Pipeline(vs, cat, opts)
		if err != nil {
			t.Logf("Pipeline failed on second run for %s: %v", f, err)
			return false
		}
		if !p1.Equal(p2) {
			t.Logf("plan equality failed for %s", f)
			return false
		}
		return true
	}

	if err := quick.Check(prop, cfg); err != nil {
		t.Fatalf("property failed: %v", err)
	}
	log.Step("plan_deterministic_property", testutil.OutcomeOK, "ok")
}

// TestPlanFieldOrderIndependentProperty verifies that permuting the order of
// top-level TOML fields in the spec does not change the canonical plan JSON,
// confirming that Validate normalizes input shape before Pipeline consumes it
// (REQ-211).
func TestPlanFieldOrderIndependentProperty(t *testing.T) {
	log := testutil.New(t)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}

	cfg := &quick.Config{
		MaxCount: 30,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(genSpecFixture(r))
		},
	}

	prop := func(f specFixture) bool {
		vsA := f.validate(t, fieldOrderA)
		vsB := f.validate(t, fieldOrderB)
		dest := fixedDestination(vsA.Destination(), plan.ObservationAbsent)
		opts := defaultPipelineOpts(dest)
		pA, err := plan.Pipeline(vsA, cat, opts)
		if err != nil {
			t.Logf("Pipeline failed for order A %s: %v", f, err)
			return false
		}
		pB, err := plan.Pipeline(vsB, cat, opts)
		if err != nil {
			t.Logf("Pipeline failed for order B %s: %v", f, err)
			return false
		}
		if !pA.Equal(pB) {
			t.Logf("plan equality failed across field orders for %s", f)
			return false
		}
		return true
	}

	if err := quick.Check(prop, cfg); err != nil {
		t.Fatalf("property failed: %v", err)
	}
	log.Step("plan_field_order_independent_property", testutil.OutcomeOK, "ok")
}

var fieldOrderA = []string{
	"schema", "name", "module", "description",
	"archetype", "destination", "visibility", "profiles",
}

var fieldOrderB = []string{
	"schema", "description", "archetype", "name",
	"module", "profiles", "destination", "visibility",
}
