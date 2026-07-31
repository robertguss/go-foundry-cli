package generatee2e_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/robertguss/go-foundry-cli/internal/cli"
	"github.com/robertguss/go-foundry-cli/internal/diagnostic"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// TestGenerateConcurrentDestinationConflict runs two generates targeting the
// same destination concurrently. Exactly one must succeed and commit; the other
// must fail deterministically without overwriting the committed destination
// (bead go-foundry-cli-wet.3.5).
func TestGenerateConcurrentDestinationConflict(t *testing.T) {
	log := testutil.New(t)
	log.Phase("concurrent_dest_conflict")

	parent := privateParent(t)
	dest := filepath.Join(parent, "minimal-cli")
	spec := examplesSpec(t, "minimal-cli.toml")

	const n = 2
	var wg sync.WaitGroup
	wg.Add(n)
	results := make([]proc, n)
	for i := 0; i < n; i++ {
		go func(idx int) {
			defer wg.Done()
			results[idx] = runCLI(t, context.Background(), cli.Options{}, nil,
				"generate", "--spec", spec, "--dest", dest, "--output", "json")
		}(i)
	}
	wg.Wait()

	successes := 0
	failures := 0
	for i, res := range results {
		log.Subprocess("generate_"+itoa(i), res.Args, "-", res.Code, len(res.Stdout), len(res.Stderr),
			firstLine(res.Stdout+res.Stderr), lastLine(res.Stdout+res.Stderr), false)
		log.Step("generate_"+itoa(i)+"_timing", testutil.OutcomeInfo,
			"elapsed_ms="+itoa(int(res.Duration.Milliseconds())))
		if res.Code == 0 {
			successes++
			if commitOutcomeFromEnvelope(mustEnvelope(t, log, res.Stdout)) != "committed" {
				t.Fatalf("successful run did not commit: %s", res.Stdout)
			}
		} else {
			failures++
			env := mustEnvelope(t, log, res.Stdout)
			id := errorIDFromEnvelope(env)
			if id != "fs.destination_exists" && id != "fs.parent_conflict" && !strings.Contains(res.Stderr, "destination") && !strings.Contains(res.Stderr, "parent") {
				t.Fatalf("unexpected concurrent failure error id: %q stderr=%q", id, res.Stderr)
			}
		}
	}
	log.Assert("one_success", successes == 1, 1, successes)
	log.Assert("one_failure", failures == 1, 1, failures)

	if _, err := os.Stat(filepath.Join(dest, "go.mod")); err != nil {
		log.Fail("committed_dest_intact", err.Error())
	}
	log.PhaseEnd("concurrent_dest_conflict", testutil.OutcomeOK)
}

// TestGenerateSpecMutationDetected plans with the original spec, mutates a
// non-identity field (description), and verifies the plan digest changes.
// A subsequent generate into the existing destination is refused with
// fs.destination_exists, proving the mutation is harmless but overwrite is
// still forbidden (bead go-foundry-cli-wet.3.5).
func TestGenerateSpecMutationDetected(t *testing.T) {
	log := testutil.New(t)
	log.Phase("spec_mutation_detected")

	parent := privateParent(t)
	dest := filepath.Join(parent, "minimal-cli")
	spec := examplesSpec(t, "minimal-cli.toml")

	res1 := runCLI(t, context.Background(), cli.Options{}, nil,
		"generate", "--spec", spec, "--dest", dest, "--output", "json")
	logProc(log, "generate_original", res1, 0)
	shaOrig := planSHAFromEnvelope(mustEnvelope(t, log, res1.Stdout))

	body, err := os.ReadFile(spec)
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	mutated := strings.ReplaceAll(string(body), "Minimal Foundry CLI example for validate, plan, and generate", "Mutated description for e2e")
	mutatedPath := filepath.Join(parent, "mutated.toml")
	if err := os.WriteFile(mutatedPath, []byte(mutated), 0o644); err != nil {
		t.Fatalf("write mutated spec: %v", err)
	}

	resPlan := runCLI(t, context.Background(), cli.Options{}, nil,
		"plan", "--spec", mutatedPath, "--dest", dest, "--output", "json")
	logProc(log, "plan_mutated", resPlan, 0)
	shaMut := planSHAFromEnvelope(mustEnvelope(t, log, resPlan.Stdout))
	log.Assert("plan_digest_changes", shaMut != shaOrig, true, shaMut != shaOrig)

	res2 := runCLI(t, context.Background(), cli.Options{}, nil,
		"generate", "--spec", mutatedPath, "--dest", dest, "--output", "json")
	logProc(log, "generate_mutated", res2, diagnostic.ExitUsage)
	env := mustEnvelope(t, log, res2.Stdout)
	id := errorIDFromEnvelope(env)
	log.Assert("error_id", id == "fs.destination_exists", "fs.destination_exists", id)

	if _, err := os.Stat(filepath.Join(dest, "go.mod")); err != nil {
		log.Fail("dest_intact", err.Error())
	}
	log.PhaseEnd("spec_mutation_detected", testutil.OutcomeOK)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	bp := len(b)
	for i > 0 {
		bp--
		b[bp] = byte('0' + i%10)
		i /= 10
	}
	return string(b[bp:])
}
