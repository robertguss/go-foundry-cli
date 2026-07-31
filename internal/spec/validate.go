package spec

import (
	"fmt"
	"log/slog"
	"path"
	"sort"
	"strconv"

	"golang.org/x/mod/module"

	"github.com/robertguss/go-foundry-cli/internal/diagnostic"
)

// fieldDiag is one collected field diagnostic before source-order sort.
type fieldDiag struct {
	field string
	line  int
	col   int
	order int // contract order index for stable sort when position missing
	err   *diagnostic.FoundryError
}

// Validate applies Section 14.3–14.5 field and cross-field rules to raw and
// returns an immutable ValidatedSpecification with defaults applied.
//
// Defaults are applied only when structural validation fully succeeds
// (no field or cross-field errors). Schema physical position is irrelevant
// (FND-013): only the value is checked.
//
// Independent per-field errors are aggregated in source order (Section 14.5).
// Schema version failure (unsupported value) is reported alone for that stage
// before per-field collection.
//
// Profile ID existence is not checked here (resolve.unknown_profile in resolve).
// Duplicate profile IDs fail with spec.duplicate_profile.
func Validate(raw *RawSpecification) (*ValidatedSpecification, error) {
	if raw == nil {
		return nil, diagnostic.New(
			diagnostic.IDSpecInvalidField,
			"raw specification is nil",
			diagnostic.Location{},
		)
	}

	// --- Stage: schema version (Section 14.2 / 14.5) ---
	if raw.Schema != nil && *raw.Schema != SupportedSchema {
		loc := raw.Position("schema")
		if loc.IsZero() {
			loc = diagnostic.SpecLocation(raw.File, 0, 0)
		}
		err := diagnostic.Newf(
			diagnostic.IDSpecUnsupportedSchema,
			loc,
			"schema = %d is not supported; supported set is {%d}",
			*raw.Schema, SupportedSchema,
		)
		logFieldReject("schema", "unsupported_schema", loc, err)
		return nil, err
	}

	// --- Stage: per-field rules (aggregate independent errors) ---
	var diags []fieldDiag
	order := 0
	nextOrder := func() int {
		order++
		return order
	}

	// schema required
	if raw.Schema == nil {
		diags = append(diags, missingField(raw, "schema", nextOrder()))
	}

	// name
	var name string
	var nameOK bool
	if raw.Name == nil {
		diags = append(diags, missingField(raw, "name", nextOrder()))
	} else {
		name = *raw.Name
		if !validName(name) {
			diags = append(diags, fieldReject(raw, "name", nextOrder(),
				diagnostic.IDSpecInvalidField, nameRuleMessage("name", name)))
		} else {
			nameOK = true
		}
	}

	// module (CheckPath + no /vN; final-segment cross-check later)
	var modulePath string
	var moduleOK bool
	if raw.Module == nil {
		diags = append(diags, missingField(raw, "module", nextOrder()))
	} else {
		modulePath = *raw.Module
		if err := module.CheckPath(modulePath); err != nil {
			diags = append(diags, fieldReject(raw, "module", nextOrder(),
				diagnostic.IDSpecInvalidField,
				fmt.Sprintf("module path %q is invalid: %v", modulePath, err)))
		} else if hasSemanticImportVersionSuffix(modulePath) {
			diags = append(diags, fieldReject(raw, "module", nextOrder(),
				diagnostic.IDSpecInvalidField,
				fmt.Sprintf("module path %q has a semantic import-version suffix (%q); applications must not use /vN",
					modulePath, path.Base(modulePath))))
		} else {
			moduleOK = true
		}
	}

	// description
	var description string
	if raw.Description == nil {
		diags = append(diags, missingField(raw, "description", nextOrder()))
	} else {
		trimmed, msg := validateDescription(*raw.Description)
		if msg != "" {
			diags = append(diags, fieldReject(raw, "description", nextOrder(),
				diagnostic.IDSpecInvalidField, msg))
		} else {
			description = trimmed
		}
	}

	// archetype
	var archetype string
	if raw.Archetype == nil {
		diags = append(diags, missingField(raw, "archetype", nextOrder()))
	} else {
		archetype = *raw.Archetype
		if !validArchetype(archetype) {
			diags = append(diags, fieldReject(raw, "archetype", nextOrder(),
				diagnostic.IDSpecInvalidField,
				fmt.Sprintf("archetype must be exactly \"cli\" or \"tui\" (got %q)", archetype)))
		}
	}

	// destination (lexical only; basename cross-check later)
	var destination string
	var destBase string
	var destOK bool
	if raw.Destination == nil {
		diags = append(diags, missingField(raw, "destination", nextOrder()))
	} else {
		destination = *raw.Destination
		base, msg := destinationLexicalOK(destination)
		if msg != "" {
			diags = append(diags, fieldReject(raw, "destination", nextOrder(),
				diagnostic.IDSpecInvalidField, msg))
		} else {
			destBase = base
			destOK = true
		}
	}

	// binary (optional; same character rules as name)
	var binary string
	var binarySet bool
	if raw.Binary != nil {
		binarySet = true
		binary = *raw.Binary
		if !validName(binary) {
			diags = append(diags, fieldReject(raw, "binary", nextOrder(),
				diagnostic.IDSpecInvalidField, nameRuleMessage("binary", binary)))
		}
	}

	// visibility (optional)
	var visibility string
	var visibilitySet bool
	if raw.Visibility != nil {
		visibilitySet = true
		visibility = *raw.Visibility
		if !validVisibility(visibility) {
			diags = append(diags, fieldReject(raw, "visibility", nextOrder(),
				diagnostic.IDSpecInvalidField,
				fmt.Sprintf("visibility must be \"private\" or \"public\" (got %q)", visibility)))
		}
	}

	// profiles (optional; duplicates here; existence in resolve)
	var profiles []string
	if raw.ProfilesSet {
		profiles = append([]string(nil), raw.Profiles...)
		// Duplicate IDs → spec.duplicate_profile naming both indexes.
		seen := make(map[string]int, len(profiles))
		for i, id := range profiles {
			if prev, ok := seen[id]; ok {
				loc := raw.Position("profiles")
				if loc.IsZero() {
					loc = diagnostic.SpecLocation(raw.File, 0, 0)
				}
				msg := fmt.Sprintf("profiles lists duplicate ID %q at indexes %d and %d", id, prev, i)
				fe := diagnostic.New(diagnostic.IDSpecDuplicateProfile, msg, loc)
				diags = append(diags, fieldDiag{
					field: "profiles",
					line:  loc.Line,
					col:   loc.Column,
					order: nextOrder(),
					err:   fe,
				})
				// Continue scanning for additional independent issues? One
				// duplicate is enough; still collect other field errors.
				break
			}
			seen[id] = i
		}
	}

	// git.init (optional bool — any bool is valid)
	var gitInit bool
	var gitInitSet bool
	if raw.GitInit != nil {
		gitInitSet = true
		gitInit = *raw.GitInit
	}

	// git.initial_branch (optional; same character rules as name)
	var gitBranch string
	var gitBranchSet bool
	if raw.GitInitialBranch != nil {
		gitBranchSet = true
		gitBranch = *raw.GitInitialBranch
		if !validName(gitBranch) {
			diags = append(diags, fieldReject(raw, "git.initial_branch", nextOrder(),
				diagnostic.IDSpecInvalidField, nameRuleMessage("git.initial_branch", gitBranch)))
		}
	}

	// --- Stage: cross-field rules ---
	if nameOK && moduleOK {
		seg := moduleFinalSegment(modulePath)
		if seg != name {
			diags = append(diags, fieldReject(raw, "module", nextOrder(),
				diagnostic.IDSpecInvalidField,
				fmt.Sprintf("module final path segment %q must equal name %q", seg, name)))
		}
	}
	if nameOK && destOK {
		if destBase != name {
			diags = append(diags, fieldReject(raw, "destination", nextOrder(),
				diagnostic.IDSpecInvalidField,
				fmt.Sprintf("destination basename %q must equal name %q", destBase, name)))
		}
	}

	if len(diags) > 0 {
		sortDiags(diags)
		errs := make([]*diagnostic.FoundryError, len(diags))
		for i, d := range diags {
			errs[i] = d.err
			logFieldReject(d.field, string(d.err.ID()), diagnostic.Location{
				File: raw.File, Line: d.line, Column: d.col,
			}, d.err)
		}
		return nil, &ValidationError{Errs: errs}
	}

	// --- Defaults only after full structural validation ---
	if !binarySet {
		binary = name
	}
	if !visibilitySet {
		visibility = DefaultVisibility
	}
	if !gitInitSet {
		gitInit = DefaultGitInit
	}
	if !gitBranchSet {
		gitBranch = DefaultGitInitialBranch
	}
	// Always store a non-nil profiles slice (default []).
	// append(nil, empty...) yields nil — allocate explicitly.
	profCopy := make([]string, len(profiles))
	copy(profCopy, profiles)

	return &ValidatedSpecification{
		file:             raw.File,
		schema:           SupportedSchema,
		name:             name,
		module:           modulePath,
		description:      description,
		archetype:        archetype,
		destination:      destination,
		binary:           binary,
		visibility:       visibility,
		profiles:         profCopy,
		gitInit:          gitInit,
		gitInitialBranch: gitBranch,
	}, nil
}

func missingField(raw *RawSpecification, field string, order int) fieldDiag {
	loc := diagnostic.SpecLocation(raw.File, 0, 0)
	fe := diagnostic.Newf(
		diagnostic.IDSpecInvalidField,
		loc,
		"required field %q is missing",
		field,
	)
	return fieldDiag{field: field, line: 0, col: 0, order: order, err: fe}
}

func fieldReject(raw *RawSpecification, field string, order int, id diagnostic.Identifier, msg string) fieldDiag {
	loc := raw.Position(field)
	if loc.IsZero() {
		loc = diagnostic.SpecLocation(raw.File, 0, 0)
	}
	fe := diagnostic.New(id, msg, loc)
	return fieldDiag{
		field: field,
		line:  loc.Line,
		col:   loc.Column,
		order: order,
		err:   fe,
	}
}

func sortDiags(diags []fieldDiag) {
	sort.SliceStable(diags, func(i, j int) bool {
		a, b := diags[i], diags[j]
		// Present source positions (line > 0) sort before missing (line 0),
		// then by line, column, then contract order for stability.
		aPos := a.line > 0
		bPos := b.line > 0
		if aPos != bPos {
			return aPos // positioned first
		}
		if a.line != b.line {
			return a.line < b.line
		}
		if a.col != b.col {
			return a.col < b.col
		}
		return a.order < b.order
	})
}

func logFieldReject(field, ruleID string, loc diagnostic.Location, err *diagnostic.FoundryError) {
	if err == nil {
		return
	}
	slog.Debug("spec.field_reject",
		"field", field,
		"rule_id", ruleID,
		"error_id", string(err.ID()),
		"line", loc.Line,
		"column", loc.Column,
		"message", err.Message(),
	)
}

// FormatValidationFailure returns a one-line summary for tests and step logs:
// error count + ids + first field position.
func FormatValidationFailure(err error) string {
	if err == nil {
		return "ok"
	}
	errs := CollectFoundryErrors(err)
	if len(errs) == 0 {
		return err.Error()
	}
	ids := make([]string, len(errs))
	for i, fe := range errs {
		ids[i] = string(fe.ID())
	}
	first := errs[0]
	loc := first.Location()
	return "count=" + strconv.Itoa(len(errs)) +
		" ids=" + joinComma(ids) +
		" first_line=" + strconv.Itoa(loc.Line) +
		" first_col=" + strconv.Itoa(loc.Column)
}

func joinComma(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	out := ss[0]
	for i := 1; i < len(ss); i++ {
		out += "," + ss[i]
	}
	return out
}
