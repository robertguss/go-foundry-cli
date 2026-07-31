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

// TestTUICanonicalTreeInventory locks the TUI archetype file set against
// Section 18.2 (REQ-068–072; bead go-foundry-cli-rrs).
//
// Acceptance checks:
//  1. Path set equality vs Section 18.2 TUI-owned inventory golden
//  2. Every path has mode + mechanism + catalog source
//  3. Absence: no greet/demo, no effects.go/messages.go, no Foundry imports
//  4. Manifest validation via catalog package (Load)
//  5. Single lifecycle owner + debug-log exclusive-create docs/strings
//  6. Step logger: path count, mechanism histogram
//
// Core-owned paths (Section 16.2) are asserted by P2.6.b (a77).
func TestTUICanonicalTreeInventory(t *testing.T) {
	log := testutil.New(t)
	log.Phase("load")
	log.Fixture("catalog", "embedded")
	log.Fixture("golden", "tui_section_18_2_paths.txt")
	log.Fixture("inventory", "tui_section_18_2_inventory.txt")

	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	tui, ok := c.Manifest("tui")
	if !ok || tui == nil {
		log.Fail("manifest_tui", "tui archetype missing")
	}
	log.Assert("kind_archetype", tui.Kind == catalog.KindArchetype, catalog.KindArchetype, tui.Kind)
	log.Assert("id_tui", tui.ID == "tui", "tui", tui.ID)
	log.Step("digest", testutil.OutcomeOK, "sha256="+string(c.Digest()))
	log.PhaseEnd("load", testutil.OutcomeOK)

	// --- 1. Path set equality (Section 18.2 TUI-owned) ---
	log.Phase("path_set")
	want := loadTUILines(t, "tui_section_18_2_paths.txt")
	got := make([]string, 0, len(tui.Files))
	for _, f := range tui.Files {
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
	log.Assert("ui_architecture", contains(got, "docs/ui-architecture.md"), true, false)
	for _, p := range []string{
		"internal/tui/app.go",
		"internal/tui/state.go",
		"internal/tui/update.go",
		"internal/tui/view.go",
		"internal/tui/keymap.go",
		"internal/tui/theme.go",
		"internal/tui/lifecycle_test.go",
	} {
		log.Assert("has_"+sanitizeCLIAssertName(p), contains(got, p), true, false)
	}
	log.PhaseEnd("path_set", testutil.OutcomeOK)

	// --- 2. Every path has mode + mechanism + catalog source ---
	log.Phase("mode_mechanism_source")
	wantInv := loadTUIInventoryRows(t)
	log.Assert("inventory_row_count", len(wantInv) == len(tui.Files), len(tui.Files), len(wantInv))
	byPath := make(map[string]catalog.FileEntry, len(tui.Files))
	for _, f := range tui.Files {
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
		srcPath := path.Join(tui.UnitDir, f.Source)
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
	log.Step("path_count", testutil.OutcomeOK, "n="+itoa(len(tui.Files)))
	// keymap, theme, update, view, lifecycle_test are static; rest templates.
	log.Assert("has_static", hist[string(catalog.RenderStatic)] == 5, 5, hist[string(catalog.RenderStatic)])
	log.Assert("has_template", hist[string(catalog.RenderTemplate)] == 6, 6, hist[string(catalog.RenderTemplate)])
	log.Assert("no_gomod_file_mode", hist["gomod"] == 0, 0, hist["gomod"])
	sum := hist[string(catalog.RenderStatic)] + hist[string(catalog.RenderTemplate)]
	log.Assert("histogram_sum", sum == len(tui.Files), len(tui.Files), sum)
	log.PhaseEnd("mode_mechanism_source", testutil.OutcomeOK)

	// --- 3. Absence checks (FND-014 / Section 18.2) ---
	log.Phase("absence")
	forbiddenPathSubstrings := []string{
		"greet", "demo", "effects.go", "messages.go",
		"internal/app", "internal/service", "internal/domain", "internal/hello",
		"pkg/", "util/",
	}
	var body strings.Builder
	for _, f := range tui.Files {
		base := path.Base(f.Path)
		for _, bad := range forbiddenPathSubstrings {
			if strings.Contains(strings.ToLower(f.Path), bad) || base == bad {
				log.Fail("forbidden_path", f.Path+" matches "+bad)
			}
		}
		// Explicit: no effects.go / messages.go path components.
		if base == "effects.go" || base == "messages.go" {
			log.Fail("forbidden_effect_scaffold", f.Path)
		}
		srcPath := path.Join(tui.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("read_"+srcPath, err.Error())
		}
		body.Write(raw)
		body.WriteByte('\n')
	}
	content := strings.ToLower(body.String())
	for _, tok := range []string{
		"package greet",
		"package demo",
		"github.com/robertguss/go-foundry-cli",
		"internal/foundry",
		"func newgreet",
		"fake loading",
		"synthetic init",
	} {
		present := strings.Contains(content, tok)
		if present {
			log.Fail("forbidden_content", tok)
		}
		log.Assert("absent_"+sanitizeCLIAssertName(tok), !present, true, !present)
	}
	// No second signal owner patterns in generated shell (single owner in main).
	// WithoutCatchPanics must not be *called* (comments may mention it).
	if strings.Contains(body.String(), "tea.WithoutCatchPanics(") ||
		strings.Contains(body.String(), "WithoutCatchPanics()") {
		log.Fail("without_catch_panics_call", "WithoutCatchPanics must not be called")
	}
	// No app-domain packages beyond internal/tui (Core owns internal/version).
	for _, f := range tui.Files {
		if strings.HasPrefix(f.Path, "internal/") &&
			!strings.HasPrefix(f.Path, "internal/tui/") {
			log.Fail("extra_internal_package", f.Path)
		}
	}
	log.Step("absence_checks", testutil.OutcomeOK, "paths="+itoa(len(tui.Files)))
	log.PhaseEnd("absence", testutil.OutcomeOK)

	// --- 4. Dependencies: bubbletea + bubbles + lipgloss (Section 12.4) ---
	log.Phase("dependencies")
	log.Step("dep_count", testutil.OutcomeOK, "n="+itoa(len(tui.Dependencies)))
	log.Assert("dep_count", len(tui.Dependencies) == 3, 3, len(tui.Dependencies))
	foundBT, foundBubbles, foundLG := false, false, false
	for _, d := range tui.Dependencies {
		switch d.Module {
		case "charm.land/bubbletea/v2":
			foundBT = true
			log.Assert("bubbletea_version", d.Version == "v2.0.8", "v2.0.8", d.Version)
			log.Assert("bubbletea_scope", d.Scope == catalog.ScopeRuntime, catalog.ScopeRuntime, d.Scope)
		case "charm.land/bubbles/v2":
			foundBubbles = true
			log.Assert("bubbles_version", d.Version == "v2.1.1", "v2.1.1", d.Version)
			log.Assert("bubbles_scope", d.Scope == catalog.ScopeRuntime, catalog.ScopeRuntime, d.Scope)
		case "charm.land/lipgloss/v2":
			foundLG = true
			log.Assert("lipgloss_version", d.Version == "v2.0.5", "v2.0.5", d.Version)
			log.Assert("lipgloss_scope", d.Scope == catalog.ScopeRuntime, catalog.ScopeRuntime, d.Scope)
		default:
			log.Fail("unexpected_dep", d.Module)
		}
	}
	log.Assert("has_bubbletea", foundBT, true, foundBT)
	log.Assert("has_bubbles", foundBubbles, true, foundBubbles)
	log.Assert("has_lipgloss", foundLG, true, foundLG)
	consumed := catalog.LockConsumptionFromManifests(c.Lock(), c.Manifests())
	log.Assert("bubbletea_consumed", consumed["module:bubbletea"] >= 1, 1, consumed["module:bubbletea"])
	log.Assert("bubbles_consumed", consumed["module:bubbles"] >= 1, 1, consumed["module:bubbles"])
	log.Assert("lipgloss_consumed", consumed["module:lipgloss"] >= 1, 1, consumed["module:lipgloss"])
	log.PhaseEnd("dependencies", testutil.OutcomeOK)

	// --- 5. Lifecycle owner + debug-log exclusive-create contract in sources ---
	log.Phase("lifecycle_debug_contract")
	mainSrc, err := c.Read(path.Join(tui.UnitDir, byPath["cmd/{{binary}}/main.go"].Source))
	if err != nil {
		log.Fail("read_main", err.Error())
	}
	mainBody := string(mainSrc)
	for _, want := range []string{
		"signal.NotifyContext",
		"os.Interrupt",
		"syscall.SIGTERM",
		"--version",
		"--no-color",
		"--debug-log",
		"O_CREATE",
		"O_EXCL",
		"0o600",
		"validateDebugLogBasename",
	} {
		present := strings.Contains(mainBody, want)
		log.Assert("main_"+sanitizeCLIAssertName(want), present, true, present)
	}
	appSrc, err := c.Read(path.Join(tui.UnitDir, byPath["internal/tui/app.go"].Source))
	if err != nil {
		log.Fail("read_app", err.Error())
	}
	appBody := string(appSrc)
	for _, want := range []string{
		"tea.WithContext",
		"tea.WithoutSignalHandler",
		"MapExitCode",
		"ExitSignal",
	} {
		present := strings.Contains(appBody, want)
		log.Assert("app_"+sanitizeCLIAssertName(want), present, true, present)
	}
	uiSrc, err := c.Read(path.Join(tui.UnitDir, byPath["docs/ui-architecture.md"].Source))
	if err != nil {
		log.Fail("read_ui_arch", err.Error())
	}
	uiBody := string(uiSrc)
	uiLower := strings.ToLower(uiBody)
	for _, want := range []string{
		"single lifecycle owner",
		"withoutsignalhandler",
		"o_create|o_excl|o_wronly",
		"0600",
		"cooperative",
		"safe basename",
		"effects.go",
		"messages.go",
	} {
		present := strings.Contains(uiLower, strings.ToLower(want))
		log.Assert("ui_arch_"+sanitizeCLIAssertName(want), present, true, present)
	}
	// Core AGENTS.md documents lifecycle owner for tui archetype.
	core, ok := c.Manifest("core")
	if !ok || core == nil {
		log.Fail("core_missing", "core unit missing")
	}
	agentsPath := ""
	for _, f := range core.Files {
		if f.Path == "AGENTS.md" {
			agentsPath = path.Join(core.UnitDir, f.Source)
			break
		}
	}
	agentsRaw, err := c.Read(agentsPath)
	if err != nil {
		log.Fail("read_agents", err.Error())
	}
	agents := string(agentsRaw)
	log.Assert("agents_tui_lifecycle", strings.Contains(agents, "Single lifecycle owner"), true, false)
	log.Assert("agents_tui_debug_log", strings.Contains(agents, "--debug-log"), true, false)
	log.Assert("agents_tui_ui_arch", strings.Contains(agents, "ui-architecture.md"), true, false)
	log.PhaseEnd("lifecycle_debug_contract", testutil.OutcomeOK)

	// --- 6. Single primary binary name matches project name token ---
	log.Phase("binary_contract")
	mainCount := 0
	for _, f := range tui.Files {
		if strings.HasPrefix(f.Path, "cmd/") && strings.HasSuffix(f.Path, "/main.go") {
			mainCount++
			log.Assert("main_uses_binary_token", f.Path == "cmd/{{binary}}/main.go",
				"cmd/{{binary}}/main.go", f.Path)
		}
	}
	log.Assert("single_main", mainCount == 1, 1, mainCount)
	log.PhaseEnd("binary_contract", testutil.OutcomeOK)
}

// TestTUICatalogSourcesShape validates every TUI catalog source is non-empty,
// LF-only, and free of demo registration / Foundry imports.
func TestTUICatalogSourcesShape(t *testing.T) {
	log := testutil.New(t)
	log.Phase("source_shape")

	c, err := catalog.Load()
	if err != nil {
		log.Fail("load", err.Error())
	}
	tui, ok := c.Manifest("tui")
	if !ok || tui == nil {
		log.Fail("manifest", "tui missing")
	}

	templates, statics := 0, 0
	for _, f := range tui.Files {
		srcPath := path.Join(tui.UnitDir, f.Source)
		raw, err := c.Read(srcPath)
		if err != nil {
			log.Fail("read", srcPath)
		}
		log.Assert("non_empty_"+f.Path, len(raw) > 0, true, len(raw) > 0)
		if bytesContainsCR(raw) {
			log.Fail("cr_in_source", srcPath)
		}
		s := string(raw)
		if strings.Contains(s, "github.com/robertguss/go-foundry-cli") {
			log.Fail("foundry_import", srcPath)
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
	log.Assert("template_count", templates == 6, 6, templates)
	log.Assert("static_count", statics == 5, 5, statics)
	log.Assert("all_files_covered", templates+statics == len(tui.Files), len(tui.Files), templates+statics)
	log.PhaseEnd("source_shape", testutil.OutcomeOK)
}

// TestTUIManifestValidationRoundTrip ensures the TUI unit survives full
// ValidateUnitManifests + lock pin matching after the tree expansion.
func TestTUIManifestValidationRoundTrip(t *testing.T) {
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
	var tui *catalog.Manifest
	for _, m := range ms {
		if m.ID == "tui" {
			tui = m
			break
		}
	}
	log.Assert("tui_present", tui != nil, true, tui != nil)
	if tui == nil {
		log.Fail("tui_missing", "tui unit not in validated manifests")
	}
	log.Assert("file_count", len(tui.Files) == 11, 11, len(tui.Files))
	log.Assert("dep_count", len(tui.Dependencies) == 3, 3, len(tui.Dependencies))
	log.Step("path_count", testutil.OutcomeOK, "count="+itoa(len(tui.Files)))
	log.PhaseEnd("validate", testutil.OutcomeOK)
}

type tuiInvRow struct {
	path   string
	render string
	mode   string
	source string
}

func loadTUILines(t *testing.T, name string) []string {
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

func loadTUIInventoryRows(t *testing.T) []tuiInvRow {
	t.Helper()
	lines := loadTUILines(t, "tui_section_18_2_inventory.txt")
	out := make([]tuiInvRow, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 {
			t.Fatalf("inventory golden: want 4 tab fields, got %d in %q", len(parts), line)
		}
		out = append(out, tuiInvRow{
			path:   parts[0],
			render: parts[1],
			mode:   parts[2],
			source: parts[3],
		})
	}
	return out
}
