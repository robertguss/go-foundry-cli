package catalog_test

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"sort"
	"strings"
	"testing"

	"github.com/robertguss/go-foundry-cli/internal/catalog"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// TestCoreCanonicalTreeInventory locks Core files against Section 16.2/16.6
// (REQ-009, REQ-060–063; bead go-foundry-cli-a77).
//
// Acceptance checks:
//  1. Tree golden path set equality (Section 16.2)
//  2. Every path has mode + mechanism + catalog source
//  3. Workflow structural: ci.yml has exactly one required job
//  4. Absence: no license/provenance/task runner/demo
//  5. AGENTS.md portable contract sections
//  6. go.mod has no Foundry runtime dependency (core has zero runtime third-party)
//  7. Catalog validate green; step log owner digests
func TestCoreCanonicalTreeInventory(t *testing.T) {
	log := testutil.New(t)
	log.Phase("load")
	log.Fixture("catalog", "embedded")
	log.Fixture("golden", "core_section_16_2_paths.txt")
	log.Fixture("inventory", "core_section_16_2_inventory.txt")

	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	core, ok := c.Manifest("core")
	if !ok || core == nil {
		log.Fail("manifest_core", "core unit missing")
	}
	log.Assert("kind_core", core.Kind == catalog.KindCore, catalog.KindCore, core.Kind)
	log.Assert("id_core", core.ID == "core", "core", core.ID)
	log.Step("digest", testutil.OutcomeOK, "sha256="+string(c.Digest()))
	log.PhaseEnd("load", testutil.OutcomeOK)

	// --- 1. Path set equality (Section 16.2) ---
	log.Phase("path_set")
	want := loadCLILines(t, "core_section_16_2_paths.txt")
	got := make([]string, 0, len(core.Files))
	for _, f := range core.Files {
		got = append(got, f.Path)
	}
	sort.Strings(got)
	log.Step("path_count", testutil.OutcomeOK, "n="+itoa(len(got)))
	log.Assert("path_count", len(got) == len(want), len(want), len(got))
	pathsOK := equalStrings(got, want)
	log.Assert("paths_equal", pathsOK, true, pathsOK)
	if !pathsOK {
		t.Logf("got:\n%s", strings.Join(got, "\n"))
		t.Logf("want:\n%s", strings.Join(want, "\n"))
		t.Logf("got only: %v", diffLeft(got, want))
		t.Logf("want only: %v", diffLeft(want, got))
	}
	// go.mod is typed; not a catalog file contribution.
	log.Assert("no_gomod_path", !contains(got, "go.mod"), true, false)
	log.Assert("no_gosum_path", !contains(got, "go.sum"), true, false)
	log.PhaseEnd("path_set", testutil.OutcomeOK)

	// --- 2. Every path has mode + mechanism + catalog source ---
	log.Phase("mode_mechanism_source")
	wantInv := loadCoreInventoryRows(t)
	log.Assert("inventory_row_count", len(wantInv) == len(core.Files), len(core.Files), len(wantInv))
	byPath := make(map[string]catalog.FileEntry, len(core.Files))
	for _, f := range core.Files {
		byPath[f.Path] = f
	}
	hist := map[string]int{}
	for _, row := range wantInv {
		f, ok := byPath[row.path]
		if !ok {
			log.Fail("missing_path", row.path)
			continue
		}
		log.Assert("mode_"+row.path, f.Mode == row.mode, row.mode, f.Mode)
		log.Assert("render_"+row.path, string(f.Render) == row.render, row.render, string(f.Render))
		log.Assert("source_"+row.path, f.Source == row.source, row.source, f.Source)
		log.Assert("mode_v1_"+row.path, f.Mode == catalog.FileModeV1, catalog.FileModeV1, f.Mode)
		srcPath := path.Join(core.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("source_missing_"+row.path, srcPath+": "+err.Error())
		}
		// Catalog render step logs owner ids + modes + digests for core files.
		digest := sha256.Sum256(raw)
		log.Step("file", testutil.OutcomeOK,
			"owner=core path="+f.Path+
				" render="+string(f.Render)+
				" source="+srcPath+
				" mode="+f.Mode+
				" bytes="+itoa(len(raw))+
				" source_sha256="+hex.EncodeToString(digest[:]))
		hist[string(f.Render)]++
	}
	log.Step("mechanism_histogram", testutil.OutcomeOK,
		"static="+itoa(hist[string(catalog.RenderStatic)])+
			" template="+itoa(hist[string(catalog.RenderTemplate)]))
	log.Step("path_count", testutil.OutcomeOK, "n="+itoa(len(core.Files)))
	// 4 static (dependabot, gitignore, version.go, version_test.go) + 7 templates.
	log.Assert("has_static", hist[string(catalog.RenderStatic)] == 4, 4, hist[string(catalog.RenderStatic)])
	log.Assert("has_template", hist[string(catalog.RenderTemplate)] == 7, 7, hist[string(catalog.RenderTemplate)])
	log.Assert("no_gomod_file_mode", hist["gomod"] == 0, 0, hist["gomod"])
	histSum := hist[string(catalog.RenderStatic)] + hist[string(catalog.RenderTemplate)]
	log.Assert("histogram_sum", histSum == len(core.Files), len(core.Files), histSum)
	log.PhaseEnd("mode_mechanism_source", testutil.OutcomeOK)

	// --- 3. Workflow structural assertions (exactly one required job) ---
	log.Phase("workflow_structure")
	ciSrc := path.Join(core.UnitDir, byPath[".github/workflows/ci.yml"].Source)
	ciRaw, err := c.Read(ciSrc)
	if err != nil {
		log.Fail("read_ci", err.Error())
	}
	ci := string(ciRaw)
	// Job keys under jobs: — only "check" for the required PR workflow.
	jobKeys := yamlTopLevelJobKeys(ci)
	log.Step("ci_job_keys", testutil.OutcomeOK, "keys="+strings.Join(jobKeys, ","))
	log.Assert("ci_single_job", len(jobKeys) == 1, 1, len(jobKeys))
	if len(jobKeys) == 1 {
		log.Assert("ci_job_check", jobKeys[0] == "check", "check", jobKeys[0])
	}
	for _, cmd := range []string{
		"gofmt -l .",
		"go mod verify",
		"go test -count=1 ./...",
		"go vet ./...",
		"go tool staticcheck ./...",
	} {
		present := strings.Contains(ci, cmd)
		log.Assert("ci_has_"+sanitizeCLIAssertName(cmd), present, true, present)
	}
	hasConc := strings.Contains(ci, "concurrency:")
	log.Assert("ci_concurrency", hasConc, true, hasConc)
	hasCancel := strings.Contains(ci, "cancel-in-progress: true")
	log.Assert("ci_cancel", hasCancel, true, hasCancel)
	hasUbuntu := strings.Contains(ci, "ubuntu-latest")
	log.Assert("ci_ubuntu", hasUbuntu, true, hasUbuntu)
	// Action pins match lock (checkout + setup-go).
	checkout, ok := actionByID(c, "checkout")
	log.Assert("lock_checkout", ok, true, ok)
	setupGo, ok := actionByID(c, "setup_go")
	log.Assert("lock_setup_go", ok, true, ok)
	if ok {
		log.Assert("ci_checkout_sha", strings.Contains(ci, checkout.SHA), true, false)
		log.Assert("ci_setup_go_sha", strings.Contains(ci, setupGo.SHA), true, false)
	}

	strictSrc := path.Join(core.UnitDir, byPath[".github/workflows/strict.yml"].Source)
	strictRaw, err := c.Read(strictSrc)
	if err != nil {
		log.Fail("read_strict", err.Error())
	}
	strict := string(strictRaw)
	log.Assert("strict_schedule", strings.Contains(strict, "schedule:"), true, false)
	log.Assert("strict_dispatch", strings.Contains(strict, "workflow_dispatch:"), true, false)
	log.Assert("strict_govulncheck", strings.Contains(strict, "go tool govulncheck ./..."), true, false)
	log.Assert("strict_race", strings.Contains(strict, "CGO_ENABLED"), true, false)
	log.Assert("strict_macos", strings.Contains(strict, "macos-latest"), true, false)
	log.Assert("strict_fuzz", strings.Contains(strict, "Fuzz"), true, false)
	// Strict is not a PR-triggered required gate.
	log.Assert("strict_no_pull_request", !strings.Contains(strict, "pull_request:"), true, false)
	if ok {
		log.Assert("strict_checkout_sha", strings.Contains(strict, checkout.SHA), true, false)
		log.Assert("strict_setup_go_sha", strings.Contains(strict, setupGo.SHA), true, false)
	}
	log.PhaseEnd("workflow_structure", testutil.OutcomeOK)

	// --- 4. Absence: no license/provenance/task runner ---
	log.Phase("absence")
	forbiddenPathSubstrings := []string{
		"LICENSE", "license", "COPYING", "NOTICE",
		"provenance", "Makefile", "Taskfile", ".golangci",
		"pkg/", "util/", "common/", "scripts/",
		"greet", "demo",
	}
	var body strings.Builder
	for _, f := range core.Files {
		lower := strings.ToLower(f.Path)
		for _, bad := range forbiddenPathSubstrings {
			// path segment checks — avoid false positive on "demo" in comments later
			if strings.Contains(lower, strings.ToLower(bad)) {
				// allow "documentation" style words? none of these substrings appear in core paths.
				log.Fail("forbidden_path", f.Path+" contains "+bad)
			}
		}
		srcPath := path.Join(core.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("read_"+srcPath, err.Error())
		}
		body.Write(raw)
		body.WriteByte('\n')
	}
	content := strings.ToLower(body.String())
	// Content must not *implement* forbidden tooling — docs may name them while
	// prohibiting (e.g. "no Makefile/Taskfile"). Check affirmative scaffolding only.
	for _, tok := range []string{
		"internal/greet",
		"package greet",
		"package demo",
		// Persistent Foundry provenance file patterns (REQ-161).
		"foundry-provenance",
		".foundry/provenance",
	} {
		present := strings.Contains(content, tok)
		if present {
			log.Fail("forbidden_content", tok)
		}
		log.Assert("absent_"+sanitizeCLIAssertName(tok), !present, true, !present)
	}
	// Affirmative task-runner files must not appear as paths (already checked);
	// reject recipe-style "include Taskfile" / "include Makefile" generation.
	for _, tok := range []string{
		"include taskfile",
		"include makefile",
		"golangci-lint run",
	} {
		present := strings.Contains(content, tok)
		log.Assert("absent_"+sanitizeCLIAssertName(tok), !present, true, present)
	}
	// No Claude-specific instruction files in Core inventory.
	for _, f := range core.Files {
		base := path.Base(f.Path)
		if base == "CLAUDE.md" || strings.HasPrefix(f.Path, ".claude/") {
			log.Fail("claude_specific", f.Path)
		}
	}
	log.Step("absence_checks", testutil.OutcomeOK, "paths="+itoa(len(core.Files)))
	log.PhaseEnd("absence", testutil.OutcomeOK)

	// --- 5. AGENTS.md portable contract ---
	log.Phase("agents_contract")
	agentsSrc := path.Join(core.UnitDir, byPath["AGENTS.md"].Source)
	agentsRaw, err := c.Read(agentsSrc)
	if err != nil {
		log.Fail("read_agents", err.Error())
	}
	agents := string(agentsRaw)
	for _, section := range []string{
		"Canonical commands",
		"Architecture map",
		"Change-completion report",
		"gofmt -l .",
		"go test -count=1 ./...",
		"go tool staticcheck ./...",
		"go tool govulncheck ./...",
		"Grok Build",
		"Codex",
		"Cursor",
		"Files",
		"Commands",
		"Results",
		"Risks",
	} {
		present := strings.Contains(agents, section)
		log.Assert("agents_"+sanitizeCLIAssertName(section), present, true, present)
	}
	log.Assert("agents_foundry_version_token", strings.Contains(agents, "[[.FoundryVersion]]"), true, false)
	// Portable contract forbids Claude-specific authority files (may name them as banned).
	log.Assert("agents_forbids_claude_authority",
		strings.Contains(agents, "CLAUDE.md") || strings.Contains(agents, "vendor-specific"),
		true, false)
	// Canonical commands also in docs/commands.md and ci.yml.
	cmdsSrc := path.Join(core.UnitDir, byPath["docs/commands.md"].Source)
	cmdsRaw, err := c.Read(cmdsSrc)
	if err != nil {
		log.Fail("read_commands", err.Error())
	}
	cmds := string(cmdsRaw)
	for _, cmd := range []string{"gofmt -l .", "go test -count=1 ./...", "go vet ./...", "go tool staticcheck ./..."} {
		log.Assert("commands_doc_"+sanitizeCLIAssertName(cmd), strings.Contains(cmds, cmd), true, false)
		log.Assert("ci_cmd_"+sanitizeCLIAssertName(cmd), strings.Contains(ci, cmd), true, false)
	}
	log.PhaseEnd("agents_contract", testutil.OutcomeOK)

	// --- 6. Dependencies: go-cmp test only; zero runtime third-party ---
	log.Phase("dependencies")
	log.Step("dep_count", testutil.OutcomeOK, "n="+itoa(len(core.Dependencies)))
	log.Assert("dep_count", len(core.Dependencies) == 1, 1, len(core.Dependencies))
	runtimeDeps := 0
	foundCmp := false
	for _, d := range core.Dependencies {
		if d.Scope == catalog.ScopeRuntime {
			runtimeDeps++
			log.Fail("runtime_dep", d.Module)
		}
		if d.Module == "github.com/google/go-cmp" {
			foundCmp = true
			log.Assert("cmp_version", d.Version == "v0.7.0", "v0.7.0", d.Version)
			log.Assert("cmp_scope", d.Scope == catalog.ScopeTest, catalog.ScopeTest, d.Scope)
		}
	}
	log.Assert("zero_runtime_deps", runtimeDeps == 0, 0, runtimeDeps)
	log.Assert("has_go_cmp", foundCmp, true, foundCmp)
	// No Foundry module path as a generated-project runtime dependency.
	for _, d := range core.Dependencies {
		if strings.Contains(d.Module, "go-foundry-cli") || strings.Contains(d.Module, "foundry") {
			log.Fail("foundry_runtime_dep", d.Module)
		}
	}
	consumed := catalog.LockConsumptionFromManifests(c.Lock(), c.Manifests())
	log.Assert("go_cmp_consumed", consumed["module:go_cmp"] >= 1, 1, consumed["module:go_cmp"])
	log.PhaseEnd("dependencies", testutil.OutcomeOK)

	// --- 7. Manifest validation round-trip ---
	log.Phase("validate")
	ms, err := catalog.ValidateUnitManifests(c.Files(), c.Lock())
	if err != nil {
		log.Fail("validate", err.Error())
	}
	var coreM *catalog.Manifest
	for _, m := range ms {
		if m.ID == "core" {
			coreM = m
			break
		}
	}
	log.Assert("core_present", coreM != nil, true, coreM != nil)
	if coreM != nil {
		log.Assert("file_count", len(coreM.Files) == 11, 11, len(coreM.Files))
		log.Assert("dep_count", len(coreM.Dependencies) == 1, 1, len(coreM.Dependencies))
	}
	log.Step("path_count", testutil.OutcomeOK, "count="+itoa(len(core.Files)))
	log.PhaseEnd("validate", testutil.OutcomeOK)
}

// TestCoreCatalogSourcesShape validates every Core catalog source is non-empty,
// LF-only, and render-mode consistent (templates carry [[; statics do not).
func TestCoreCatalogSourcesShape(t *testing.T) {
	log := testutil.New(t)
	log.Phase("source_shape")

	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	core, ok := c.Manifest("core")
	if !ok || core == nil {
		log.Fail("manifest", "core missing")
	}

	templates, statics := 0, 0
	for _, f := range core.Files {
		srcPath := path.Join(core.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("read", srcPath)
		}
		log.Assert("non_empty_"+f.Path, len(raw) > 0, true, len(raw) > 0)
		if bytesContainsCR(raw) {
			log.Fail("cr_in_source", srcPath)
		}
		s := string(raw)
		switch f.Render {
		case catalog.RenderTemplate:
			if !strings.Contains(s, "[[") {
				log.Fail("template_missing_delims", srcPath)
			}
			templates++
			log.Step("template", testutil.OutcomeOK, "path="+srcPath+" bytes="+itoa(len(raw)))
		case catalog.RenderStatic:
			if strings.Contains(s, "[[") || strings.Contains(s, "]]") {
				log.Fail("static_has_template_token", srcPath)
			}
			statics++
			log.Step("static", testutil.OutcomeOK, "path="+f.Path+" bytes="+itoa(len(raw)))
		default:
			log.Fail("unknown_render", f.Path+" render="+string(f.Render))
		}
		log.Step("source_ok", testutil.OutcomeOK, "path="+srcPath+" bytes="+itoa(len(raw)))
	}
	log.Assert("template_count", templates == 7, 7, templates)
	log.Assert("static_count", statics == 4, 4, statics)
	log.Assert("all_files_covered", templates+statics == len(core.Files), len(core.Files), templates+statics)
	log.PhaseEnd("source_shape", testutil.OutcomeOK)
}

func loadCoreInventoryRows(t *testing.T) []cliInvRow {
	t.Helper()
	lines := loadCLILines(t, "core_section_16_2_inventory.txt")
	out := make([]cliInvRow, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 {
			t.Fatalf("core inventory golden: want 4 tab fields, got %d in %q", len(parts), line)
		}
		out = append(out, cliInvRow{
			path:   parts[0],
			render: parts[1],
			mode:   parts[2],
			source: parts[3],
		})
	}
	return out
}

func actionByID(c *catalog.Catalog, id string) (catalog.LockAction, bool) {
	lock := c.Lock()
	if lock == nil {
		return catalog.LockAction{}, false
	}
	for _, a := range lock.Actions {
		if a.ID == id {
			return a, true
		}
	}
	return catalog.LockAction{}, false
}

// yamlTopLevelJobKeys returns job IDs under the top-level "jobs:" mapping.
// Intentional lightweight scan (not a full YAML parser): Core templates use
// two-space indent and "  <id>:" under jobs.
func yamlTopLevelJobKeys(body string) []string {
	lines := strings.Split(body, "\n")
	inJobs := false
	var keys []string
	for _, line := range lines {
		trim := strings.TrimRight(line, " \t")
		if !inJobs {
			if strings.TrimSpace(trim) == "jobs:" {
				inJobs = true
			}
			continue
		}
		// End of jobs block: next top-level key (column 0, non-empty, not comment).
		if len(trim) > 0 && trim[0] != ' ' && trim[0] != '\t' && !strings.HasPrefix(strings.TrimSpace(trim), "#") {
			break
		}
		// Job id lines: exactly two spaces, then id, then colon.
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") {
			rest := strings.TrimSpace(line)
			if strings.HasPrefix(rest, "#") {
				continue
			}
			if i := strings.Index(rest, ":"); i > 0 {
				key := rest[:i]
				// Skip YAML list items / special keys.
				if key != "" && !strings.Contains(key, " ") {
					keys = append(keys, key)
				}
			}
		}
	}
	return keys
}

