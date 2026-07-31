package catalog_test

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/robertguss/go-foundry-cli/internal/catalog"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// TestCLICanonicalTreeInventory locks the CLI archetype file set against
// Section 17.2 (REQ-064–067; bead go-foundry-cli-2gi).
//
// Acceptance checks:
//  1. Path set equality vs Section 17.2 CLI-owned inventory golden
//  2. Every path has mode + mechanism + catalog source
//  3. Absence: no greet/demo/Viper/app-domain packages
//  4. Manifest validation via catalog package (Load)
//  5. Step logger: path count, mechanism histogram
//
// Core-owned paths (Section 16.2) are asserted by P2.6.b (a77).
func TestCLICanonicalTreeInventory(t *testing.T) {
	log := testutil.New(t)
	log.Phase("load")
	log.Fixture("catalog", "embedded")
	log.Fixture("golden", "cli_section_17_2_paths.txt")
	log.Fixture("inventory", "cli_section_17_2_inventory.txt")

	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	cli, ok := c.Manifest("cli")
	if !ok || cli == nil {
		log.Fail("manifest_cli", "cli archetype missing")
	}
	log.Assert("kind_archetype", cli.Kind == catalog.KindArchetype, catalog.KindArchetype, cli.Kind)
	log.Assert("id_cli", cli.ID == "cli", "cli", cli.ID)
	log.Step("digest", testutil.OutcomeOK, "sha256="+string(c.Digest()))
	log.PhaseEnd("load", testutil.OutcomeOK)

	// --- 1. Path set equality (Section 17.2 CLI-owned) ---
	log.Phase("path_set")
	want := loadCLILines(t, "cli_section_17_2_paths.txt")
	got := make([]string, 0, len(cli.Files))
	for _, f := range cli.Files {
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
	log.Assert("main_entrypoint", contains(got, "cmd/{{binary}}/main.go"), true, false)
	log.PhaseEnd("path_set", testutil.OutcomeOK)

	// --- 2. Every path has mode + mechanism + catalog source ---
	log.Phase("mode_mechanism_source")
	wantInv := loadCLIInventoryRows(t)
	log.Assert("inventory_row_count", len(wantInv) == len(cli.Files), len(cli.Files), len(wantInv))
	byPath := make(map[string]catalog.FileEntry, len(cli.Files))
	for _, f := range cli.Files {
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
		srcPath := path.Join(cli.UnitDir, f.Source)
		if _, err := c.Read(srcPath); err != nil {
			log.Fail("source_missing_"+row.path, srcPath+": "+err.Error())
		}
		hist[string(f.Render)]++
		log.Step("file", testutil.OutcomeOK,
			"path="+f.Path+" render="+string(f.Render)+" source="+srcPath+" mode="+f.Mode)
	}
	log.Step("mechanism_histogram", testutil.OutcomeOK,
		"static="+itoa(hist[string(catalog.RenderStatic)])+
			" template="+itoa(hist[string(catalog.RenderTemplate)]))
	log.Step("path_count", testutil.OutcomeOK, "n="+itoa(len(cli.Files)))
	// completion.go is static (no tokens); remaining shell files are templates.
	// go.mod is typed gomod (not a catalog [[files]] entry); Core files are a77.
	log.Assert("has_static", hist[string(catalog.RenderStatic)] == 1, 1, hist[string(catalog.RenderStatic)])
	log.Assert("has_template", hist[string(catalog.RenderTemplate)] == 8, 8, hist[string(catalog.RenderTemplate)])
	log.Assert("no_gomod_file_mode", hist["gomod"] == 0, 0, hist["gomod"])
	sum := hist[string(catalog.RenderStatic)] + hist[string(catalog.RenderTemplate)]
	log.Assert("histogram_sum", sum == len(cli.Files), len(cli.Files), sum)
	log.PhaseEnd("mode_mechanism_source", testutil.OutcomeOK)

	// --- 3. Absence checks (FND-014 / Section 17.2) ---
	log.Phase("absence")
	forbiddenPathSubstrings := []string{
		"greet", "demo", "viper",
		"internal/app", "internal/service", "internal/domain", "internal/hello",
		"pkg/", "util/",
	}
	var body strings.Builder
	for _, f := range cli.Files {
		for _, bad := range forbiddenPathSubstrings {
			if strings.Contains(strings.ToLower(f.Path), bad) {
				log.Fail("forbidden_path", f.Path+" contains "+bad)
			}
		}
		srcPath := path.Join(cli.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("read_"+srcPath, err.Error())
		}
		body.Write(raw)
		body.WriteByte('\n')
	}
	content := strings.ToLower(body.String())
	for _, tok := range []string{
		"internal/greet",
		"package greet",
		"package demo",
		"github.com/spf13/viper",
		"\"viper\"",
		"func newgreet",
		"func greetcmd",
	} {
		present := strings.Contains(content, tok)
		if present {
			log.Fail("forbidden_content", tok)
		}
		log.Assert("absent_"+sanitizeCLIAssertName(tok), !present, true, !present)
	}
	// No app-domain packages beyond internal/cli (Core owns internal/version).
	for _, f := range cli.Files {
		if strings.HasPrefix(f.Path, "internal/") &&
			!strings.HasPrefix(f.Path, "internal/cli/") {
			log.Fail("extra_internal_package", f.Path)
		}
	}
	log.Step("absence_checks", testutil.OutcomeOK, "paths="+itoa(len(cli.Files)))
	log.PhaseEnd("absence", testutil.OutcomeOK)

	// --- 4. Dependencies: cobra runtime + testscript test (Section 12.3) ---
	log.Phase("dependencies")
	log.Step("dep_count", testutil.OutcomeOK, "n="+itoa(len(cli.Dependencies)))
	log.Assert("dep_count", len(cli.Dependencies) == 2, 2, len(cli.Dependencies))
	foundCobra, foundTS := false, false
	for _, d := range cli.Dependencies {
		switch d.Module {
		case "github.com/spf13/cobra":
			foundCobra = true
			log.Assert("cobra_version", d.Version == "v1.10.2", "v1.10.2", d.Version)
			log.Assert("cobra_scope", d.Scope == catalog.ScopeRuntime, catalog.ScopeRuntime, d.Scope)
		case "github.com/rogpeppe/go-internal":
			foundTS = true
			log.Assert("testscript_version", d.Version == "v1.15.0", "v1.15.0", d.Version)
			log.Assert("testscript_scope", d.Scope == catalog.ScopeTest, catalog.ScopeTest, d.Scope)
		default:
			log.Fail("unexpected_dep", d.Module)
		}
	}
	log.Assert("has_cobra", foundCobra, true, foundCobra)
	log.Assert("has_testscript", foundTS, true, foundTS)
	consumed := catalog.LockConsumptionFromManifests(c.Lock(), c.Manifests())
	log.Assert("cobra_consumed", consumed["module:cobra"] >= 1, 1, consumed["module:cobra"])
	log.Assert("testscript_consumed", consumed["module:testscript"] >= 1, 1, consumed["module:testscript"])
	log.PhaseEnd("dependencies", testutil.OutcomeOK)

	// --- 5. Single primary binary name matches project name token ---
	log.Phase("binary_contract")
	mainCount := 0
	for _, f := range cli.Files {
		if strings.HasPrefix(f.Path, "cmd/") && strings.HasSuffix(f.Path, "/main.go") {
			mainCount++
			log.Assert("main_uses_binary_token", f.Path == "cmd/{{binary}}/main.go",
				"cmd/{{binary}}/main.go", f.Path)
		}
	}
	log.Assert("single_main", mainCount == 1, 1, mainCount)
	log.PhaseEnd("binary_contract", testutil.OutcomeOK)
}

// TestCLICatalogSourcesShape validates every CLI catalog source is non-empty,
// LF-only, and free of demo registration. Restricted-template execution is
// covered by internal/render (TestHostileTemplateCatalogValidation); catalog
// tests must not import higher layer render (Section 42.3).
func TestCLICatalogSourcesShape(t *testing.T) {
	log := testutil.New(t)
	log.Phase("source_shape")

	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	cli, ok := c.Manifest("cli")
	if !ok || cli == nil {
		log.Fail("manifest", "cli missing")
	}

	templates, statics := 0, 0
	for _, f := range cli.Files {
		srcPath := path.Join(cli.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("read", srcPath)
		}
		log.Assert("non_empty_"+f.Path, len(raw) > 0, true, len(raw) > 0)
		if bytesContainsCR(raw) {
			log.Fail("cr_in_source", srcPath)
		}
		s := string(raw)
		if strings.Contains(s, "newGreet") || strings.Contains(s, "GreetCmd") {
			log.Fail("demo_registration", srcPath)
		}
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
	log.Assert("template_count", templates == 8, 8, templates)
	log.Assert("static_count", statics == 1, 1, statics)
	log.Assert("all_files_covered", templates+statics == len(cli.Files), len(cli.Files), templates+statics)
	log.PhaseEnd("source_shape", testutil.OutcomeOK)
}

// TestCLIManifestValidationRoundTrip ensures the CLI unit survives full
// ValidateUnitManifests + lock pin matching after the tree expansion.
func TestCLIManifestValidationRoundTrip(t *testing.T) {
	log := testutil.New(t)
	log.Phase("validate")
	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	ms, err := catalog.ValidateUnitManifests(c.Files(), c.Lock())
	if err != nil {
		log.Fail("validate", err.Error())
	}
	var cli *catalog.Manifest
	for _, m := range ms {
		if m.ID == "cli" {
			cli = m
			break
		}
	}
	log.Assert("cli_present", cli != nil, true, cli != nil)
	if cli == nil {
		log.Fail("cli_missing", "cli unit not in validated manifests")
	}
	log.Assert("file_count", len(cli.Files) == 9, 9, len(cli.Files))
	log.Assert("dep_count", len(cli.Dependencies) == 2, 2, len(cli.Dependencies))
	log.Step("path_count", testutil.OutcomeOK, "count="+itoa(len(cli.Files)))
	log.PhaseEnd("validate", testutil.OutcomeOK)
}

type cliInvRow struct {
	path   string
	render string
	mode   string
	source string
}

func loadCLILines(t *testing.T, name string) []string {
	t.Helper()
	p := filepath.Join(testdataDir(t), name)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

func loadCLIInventoryRows(t *testing.T) []cliInvRow {
	t.Helper()
	lines := loadCLILines(t, "cli_section_17_2_inventory.txt")
	out := make([]cliInvRow, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 {
			t.Fatalf("inventory golden: want 4 tab fields, got %d in %q", len(parts), line)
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

func sanitizeCLIAssertName(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		default:
			return '_'
		}
	}, s)
	if len(s) > 40 {
		return s[:40]
	}
	return s
}

func bytesContainsCR(b []byte) bool {
	for _, v := range b {
		if v == '\r' {
			return true
		}
	}
	return false
}
