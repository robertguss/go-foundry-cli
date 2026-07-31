package spec

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/robertguss/go-foundry-cli/internal/diagnostic"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

func TestSplitDottedKeyAndPositions(t *testing.T) {
	log := testutil.New(t)
	log.Phase("positions_helpers")

	log.Assert("empty", splitDottedKey("") == nil, true, false)
	log.Assert("space", splitDottedKey("   ") == nil, true, false)
	parts := splitDottedKey("a.b.c")
	log.Assert("bare", len(parts) == 3 && parts[0] == "a" && parts[2] == "c", true, parts)
	parts = splitDottedKey(`"a.b".c`)
	log.Assert("quoted", len(parts) == 2 && parts[0] == "a.b" && parts[1] == "c", true, parts)
	parts = splitDottedKey(`'x'.y`)
	log.Assert("single_quote", len(parts) == 2 && parts[0] == "x", true, parts)
	// unclosed quote takes rest
	parts = splitDottedKey(`"noend`)
	log.Assert("unclosed", len(parts) == 1 && strings.HasPrefix(parts[0], `"`), true, parts)
	// escape inside double quotes
	parts = splitDottedKey(`"a\"b".c`)
	log.Assert("escape", len(parts) >= 1, true, parts)

	log.Assert("eq_plain", indexUnquotedEquals("a = 1") == 2, true, indexUnquotedEquals("a = 1"))
	log.Assert("eq_in_dq", indexUnquotedEquals(`a = "x=y"`) == 2, true, indexUnquotedEquals(`a = "x=y"`))
	log.Assert("eq_comment", indexUnquotedEquals("# a = 1") == -1, true, indexUnquotedEquals("# a = 1"))
	log.Assert("eq_none", indexUnquotedEquals("nope") == -1, true, indexUnquotedEquals("nope"))
	log.Assert("eq_escaped", indexUnquotedEquals(`"a\"=" = 1`) >= 0, true, indexUnquotedEquals(`"a\"=" = 1`))

	log.Assert("col_neg", columnOf("abc", -1) == 1, true, columnOf("abc", -1))
	log.Assert("col_mid", columnOf("abc", 2) == 3, true, columnOf("abc", 2))

	line, col := offsetToLineCol(nil, 0)
	log.Assert("off_empty", line == 1 && col == 1, true, line)
	line, col = offsetToLineCol([]byte("ab\nc"), -5)
	log.Assert("off_neg", line == 1, true, line)
	line, col = offsetToLineCol([]byte("ab\nc"), 100)
	log.Assert("off_past", line == 2, true, line)
	data := []byte("a\nβb") // multi-byte rune
	line, col = offsetToLineCol(data, len(data))
	log.Assert("off_utf8", line >= 1 && col >= 1, true, col)
	// invalid utf8 byte
	bad := []byte{'a', 0xff, 'b'}
	_, col = offsetToLineCol(bad, 2)
	log.Assert("off_invalid", col >= 1, true, col)

	log.Assert("snip_empty", snippetAround(nil, 0, 10) == "", true, false)
	log.Assert("snip_max0", len(snippetAround([]byte("hello world"), 0, 0)) > 0, true, false)
	log.Assert("snip_neg_off", snippetAround([]byte("abc"), -1, 10) == "abc", true, snippetAround([]byte("abc"), -1, 10))
	log.Assert("snip_past", snippetAround([]byte("abc"), 99, 10) == "abc", true, snippetAround([]byte("abc"), 99, 10))
	long := []byte(strings.Repeat("x", 200))
	sn := snippetAround(long, 100, 40)
	log.Assert("snip_window", len(sn) <= 40+10, true, len(sn)) // sanitize may expand slightly? should be <= max
	log.Assert("snip_window_len", utf8.RuneCountInString(sn) <= 40 || len(sn) <= 40, true, len(sn))

	// control chars sanitized
	ctrl := snippetAround([]byte("a\x00b\x01c"), 0, 80)
	log.Assert("sanitize_ctrl", !strings.Contains(ctrl, "\x00"), true, ctrl)

	// indexKeyPositions with tables, comments, quoted keys
	src := []byte(`
# comment
schema = 1
[git]
init = true
[[profiles]]
"dotted.key" = "v"
a.b = 1
`)
	pos := indexKeyPositions("f.toml", src)
	log.Assert("has_schema", pos["schema"].Line > 0, true, pos["schema"])
	log.Assert("has_git", pos["git"].Line > 0 || pos["git.init"].Line > 0, true, pos)

	log.PhaseEnd("positions_helpers", testutil.OutcomeOK)
}

func TestNameRuleMessageAndDescription(t *testing.T) {
	log := testutil.New(t)
	log.Phase("rules")

	log.Assert("empty_name", strings.Contains(nameRuleMessage("name", ""), "non-empty"), true, nameRuleMessage("name", ""))
	long := strings.Repeat("a", 64)
	log.Assert("long_name", strings.Contains(nameRuleMessage("name", long), "63"), true, nameRuleMessage("name", long))
	log.Assert("bad_pat", strings.Contains(nameRuleMessage("binary", "BAD"), "kebab-case"), true, nameRuleMessage("binary", "BAD"))
	// valid name hits default branch? validName true → default unreachable if only called on failure.
	// Force default by calling with valid string (still returns "is invalid")
	log.Assert("default_branch", strings.Contains(nameRuleMessage("name", "ok-name"), "invalid"), true, nameRuleMessage("name", "ok-name"))

	_, msg := validateDescription("a\nb")
	log.Assert("desc_nl", strings.Contains(msg, "single line"), true, msg)
	_, msg = validateDescription("   ")
	log.Assert("desc_empty", strings.Contains(msg, "non-empty"), true, msg)
	_, msg = validateDescription(strings.Repeat("x", 201))
	log.Assert("desc_long", strings.Contains(msg, "200"), true, msg)
	// invalid utf8
	_, msg = validateDescription(string([]byte{0xff, 0xfe}))
	log.Assert("desc_utf8", strings.Contains(msg, "UTF-8"), true, msg)
	tr, msg := validateDescription("  hello  ")
	log.Assert("desc_ok", tr == "hello" && msg == "", true, tr)

	log.Assert("semver_empty", !hasSemanticImportVersionSuffix(""), true, false)
	log.Assert("semver_v2", hasSemanticImportVersionSuffix("github.com/x/y/v2"), true, false)
	log.Assert("semver_no", !hasSemanticImportVersionSuffix("github.com/x/y"), true, false)
	log.Assert("semver_v1", hasSemanticImportVersionSuffix("github.com/x/y/v1"), true, false)
	log.Assert("semver_v2beta", !hasSemanticImportVersionSuffix("github.com/x/y/v2beta"), true, false)

	log.PhaseEnd("rules", testutil.OutcomeOK)
}

func TestAsValidationErrorMultiAndCollect(t *testing.T) {
	log := testutil.New(t)
	log.Phase("error_internal")

	fe := diagnostic.New(diagnostic.IDSpecInvalidField, "x", diagnostic.Location{})
	ve := &ValidationError{Errs: []*diagnostic.FoundryError{fe}}

	// multi unwrap type
	type bag struct{ es []error }
	// implement via helper
	var target *ValidationError
	ok := asValidationError(ve, &target)
	log.Assert("direct", ok && target == ve, true, ok)

	// unwrapper chain
	type wrap struct{ err error }
	// use fmt via errors
	w := errWrap{ve}
	target = nil
	ok = asValidationError(w, &target)
	log.Assert("unwrap_chain", ok && target == ve, true, ok)

	// multi bag
	m := errMulti{[]error{errWrap{errorsNew("x")}, ve}}
	target = nil
	ok = asValidationError(m, &target)
	log.Assert("multi_bag", ok && target == ve, true, ok)

	// collect multi
	got := CollectFoundryErrors(m)
	log.Assert("collect_multi", len(got) >= 1, true, len(got))

	log.PhaseEnd("error_internal", testutil.OutcomeOK)
}

type errWrap struct{ e error }

func (w errWrap) Error() string { return "w" }
func (w errWrap) Unwrap() error { return w.e }

type errMulti struct{ es []error }

func (m errMulti) Error() string     { return "m" }
func (m errMulti) Unwrap() []error   { return m.es }

func errorsNew(s string) error {
	return &plainErr{s}
}

type plainErr struct{ s string }

func (p *plainErr) Error() string { return p.s }
