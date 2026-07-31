// Process-boundary testscript harness for the real foundry binary (REQ-218).
//
// Write-free e2e lives under testdata/writefree/ and is owned by bead
// go-foundry-cli-5an.1 (P1.8.a). Generate e2e lands later (j8h.2).
package main_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/robertguss/go-foundry-cli/internal/cli"
	"github.com/rogpeppe/go-internal/testscript"
)

// TestMain registers the in-process foundry command so testscripts can
// `exec foundry …` without installing a separate binary on PATH.
func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"foundry": foundryMain,
	})
}

// foundryMain is the process entry for the testscript-registered foundry.
// Mirrors cmd/foundry/main.go without SIGPIPE/NotifyContext (test harness
// owns lifecycle); exits with the same codes as production.
func foundryMain() {
	code := cli.Run(context.Background(), os.Args[1:], cli.Streams{
		In:  os.Stdin,
		Out: os.Stdout,
		Err: os.Stderr,
	}, cli.Options{})
	os.Exit(code)
}

// TestWriteFree runs process-boundary write-free e2e scripts (P1.8.a / 5an.1).
//
// Coverage (see testdata/writefree/*.txt):
//
//	version, catalog list/show, validate, plan, flags, stdin, profiles,
//	generate pure-path refusal, purity snapshot, help/dry-run contract.
//
// Run: go test ./cmd/foundry -run TestWriteFree
func TestWriteFree(t *testing.T) {
	repo, err := findRepoRoot()
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	t.Logf("STEPLOG package=cmd/foundry test=%s level=PHASE name=writefree_setup outcome=start detail=repo=%s",
		t.Name(), filepath.Base(repo))

	testscript.Run(t, testscript.Params{
		Dir: filepath.Join("testdata", "writefree"),
		Setup: func(e *testscript.Env) error {
			return writeFreeSetup(e, repo)
		},
		Cmds: writeFreeCmds(),
		// Explicit exec keeps process-boundary intent obvious in scripts.
		RequireExplicitExec: true,
	})
}

// TestPlanGenerateEquality runs process-boundary plan/generate plan_sha256
// equality scripts (Section 13.3 / j8h.4 / REQ-033).
//
// Coverage (testdata/plan_generate/*.txt):
//
//	default + strict verify, --dest override, smoke-cli fixture.
//
// Requires a working Go toolchain on PATH (real generate commits).
// Run: go test ./cmd/foundry -run TestPlanGenerateEquality
func TestPlanGenerateEquality(t *testing.T) {
	repo, err := findRepoRoot()
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	t.Logf("STEPLOG package=cmd/foundry test=%s level=PHASE name=plan_generate_equality_setup outcome=start detail=repo=%s",
		t.Name(), filepath.Base(repo))

	testscript.Run(t, testscript.Params{
		Dir: filepath.Join("testdata", "plan_generate"),
		Setup: func(e *testscript.Env) error {
			return planGenerateSetup(e, repo)
		},
		Cmds:                writeFreeCmds(),
		RequireExplicitExec: true,
	})
}

// planGenerateSetup seeds examples/ + smoke fixture for mutating e2e.
// Destinations must sit under a custody-safe parent (fsx 31.3): sticky /tmp
// plus a 0700 child — $WORK itself is typically 0775 and is refused.
//
// testscript defaults HOME=/no-home which empties module caches in the plan
// tool env; restore a real HOME + GO* cache roots so go mod tidy can run.
func planGenerateSetup(e *testscript.Env, repo string) error {
	if err := writeFreeSetup(e, repo); err != nil {
		return err
	}
	// Integration smoke-cli fixture (plan golden source for Section 13.3).
	src := filepath.Join(repo, "integration", "fixtures", "foundry-smoke-cli")
	dst := filepath.Join(e.WorkDir, "fixtures", "foundry-smoke-cli")
	if err := copyDir(src, dst); err != nil {
		return fmt.Errorf("copy smoke-cli fixture: %w", err)
	}
	// Private parent tree under sticky /tmp for exclusive generate placement.
	eqRoot, err := os.MkdirTemp("/tmp", "foundry-eq-")
	if err != nil {
		return fmt.Errorf("mktemp equality parent: %w", err)
	}
	if err := os.Chmod(eqRoot, 0o700); err != nil {
		_ = os.RemoveAll(eqRoot)
		return fmt.Errorf("chmod equality parent: %w", err)
	}
	e.Setenv("EQ_ROOT", eqRoot)
	e.Defer(func() { _ = os.RemoveAll(eqRoot) })

	// Real host identity for closed tool envs (Section 34.2 / generate tools).
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "/tmp"
	}
	e.Setenv("HOME", home)
	if v := os.Getenv("GOMODCACHE"); v != "" {
		e.Setenv("GOMODCACHE", v)
	} else {
		e.Setenv("GOMODCACHE", filepath.Join(home, "go", "pkg", "mod"))
	}
	if v := os.Getenv("GOCACHE"); v != "" {
		e.Setenv("GOCACHE", v)
	} else {
		e.Setenv("GOCACHE", filepath.Join(home, ".cache", "go-build"))
	}
	if v := os.Getenv("GOPATH"); v != "" {
		e.Setenv("GOPATH", v)
	} else {
		e.Setenv("GOPATH", filepath.Join(home, "go"))
	}
	if v := os.Getenv("GOPROXY"); v != "" {
		e.Setenv("GOPROXY", v)
	} else {
		e.Setenv("GOPROXY", "https://proxy.golang.org,direct")
	}
	if v := os.Getenv("GOSUMDB"); v != "" {
		e.Setenv("GOSUMDB", v)
	} else {
		e.Setenv("GOSUMDB", "sum.golang.org")
	}
	// Prefer a writable TMPDIR under EQ_ROOT (avoids WORK permission noise).
	tmp := filepath.Join(eqRoot, "tmp")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	e.Setenv("TMPDIR", tmp)
	return nil
}

// writeFreeSetup seeds $WORK with examples/ + specs/ fixtures and env vars
// so scripts never depend on absolute host homes in golden streams.
func writeFreeSetup(e *testscript.Env, repo string) error {
	e.Setenv("REPO", repo)
	e.Setenv("EXAMPLES", filepath.Join(repo, "examples"))
	e.Setenv("SPECS", filepath.Join(repo, "cmd", "foundry", "testdata", "specs"))
	e.Setenv("GOOS", runtime.GOOS)
	e.Setenv("GOARCH", runtime.GOARCH)

	// Copy product fixtures into the workdir so --spec uses relative paths
	// (host-independent logs; matches agent copy-paste workflow).
	if err := copyDir(
		filepath.Join(repo, "examples"),
		filepath.Join(e.WorkDir, "examples"),
	); err != nil {
		return fmt.Errorf("copy examples: %w", err)
	}
	if err := copyDir(
		filepath.Join(repo, "cmd", "foundry", "testdata", "specs"),
		filepath.Join(e.WorkDir, "specs"),
	); err != nil {
		return fmt.Errorf("copy specs: %w", err)
	}

	// Sentinel tree for purity / hard-stop mutation checks.
	sentinel := filepath.Join(e.WorkDir, "sentinel")
	if err := os.MkdirAll(sentinel, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(sentinel, "marker"), []byte("pure\n"), 0o644); err != nil {
		return err
	}
	e.Setenv("SENTINEL", sentinel)
	return nil
}

// writeFreeCmds adds diagnosis helpers so failure output names exit codes,
// digests, plan_sha256, and error ids without a debugger.
func writeFreeCmds() map[string]func(ts *testscript.TestScript, neg bool, args []string) {
	return map[string]func(ts *testscript.TestScript, neg bool, args []string){
		// dump_digest path — print sha256 + byte length (basenames only in logs).
		"dump_digest": func(ts *testscript.TestScript, neg bool, args []string) {
			if neg {
				ts.Fatalf("dump_digest does not support !")
			}
			if len(args) != 1 {
				ts.Fatalf("usage: dump_digest <file|stdout|stderr>")
			}
			data := readScriptFile(ts, args[0])
			sum := sha256.Sum256(data)
			ts.Logf("STEPLOG level=STEP name=dump_digest outcome=ok detail=path=%s bytes=%d sha256=%s",
				filepath.Base(args[0]), len(data), hex.EncodeToString(sum[:]))
		},
		// assert_plan_sha256_eq a.json b.json — equal plan_sha256 in two plan envelopes.
		"assert_plan_sha256_eq": func(ts *testscript.TestScript, neg bool, args []string) {
			if neg {
				ts.Fatalf("assert_plan_sha256_eq does not support !")
			}
			if len(args) != 2 {
				ts.Fatalf("usage: assert_plan_sha256_eq <file1> <file2>")
			}
			a := extractPlanSHA256(ts, readScriptFile(ts, args[0]))
			b := extractPlanSHA256(ts, readScriptFile(ts, args[1]))
			if a == "" || b == "" {
				ts.Fatalf("missing plan_sha256 a=%q b=%q", a, b)
			}
			if a != b {
				ts.Fatalf("plan_sha256 mismatch: %s=%s %s=%s", args[0], a, args[1], b)
			}
			ts.Logf("STEPLOG level=ASSERT name=plan_sha256_eq outcome=ok detail=sha=%s", a)
		},
		// assert_plan_sha256_ne a.json b.json — strict vs default must differ.
		"assert_plan_sha256_ne": func(ts *testscript.TestScript, neg bool, args []string) {
			if neg {
				ts.Fatalf("assert_plan_sha256_ne does not support !")
			}
			if len(args) != 2 {
				ts.Fatalf("usage: assert_plan_sha256_ne <file1> <file2>")
			}
			a := extractPlanSHA256(ts, readScriptFile(ts, args[0]))
			b := extractPlanSHA256(ts, readScriptFile(ts, args[1]))
			if a == "" || b == "" {
				ts.Fatalf("missing plan_sha256 a=%q b=%q", a, b)
			}
			if a == b {
				ts.Fatalf("plan_sha256 unexpectedly equal (%s): verify modes should differ", a)
			}
			ts.Logf("STEPLOG level=ASSERT name=plan_sha256_ne outcome=ok detail=a=%s b=%s", a, b)
		},
		// assert_error_id file id — JSON envelope or text stderr contains error id.
		"assert_error_id": func(ts *testscript.TestScript, neg bool, args []string) {
			if len(args) != 2 {
				ts.Fatalf("usage: [!] assert_error_id <file|stdout|stderr> <error_id>")
			}
			body := string(readScriptFile(ts, args[0]))
			id := args[1]
			found := strings.Contains(body, id)
			if neg {
				if found {
					ts.Fatalf("unexpected error id %q in %s", id, args[0])
				}
				return
			}
			if !found {
				// Cap body for diagnose-without-debugger requirement.
				ts.Fatalf("missing error id %q in %s; body_head=%q", id, args[0], truncateForLog(body, 400))
			}
			ts.Logf("STEPLOG level=ASSERT name=error_id outcome=ok detail=id=%s source=%s", id, args[0])
		},
		// list_tree dir — log relative entries (failure diagnosis / purity).
		"list_tree": func(ts *testscript.TestScript, neg bool, args []string) {
			if neg {
				ts.Fatalf("list_tree does not support !")
			}
			if len(args) != 1 {
				ts.Fatalf("usage: list_tree <dir>")
			}
			dir := ts.MkAbs(args[0])
			var entries []string
			_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				rel, _ := filepath.Rel(dir, path)
				if rel == "." {
					return nil
				}
				entries = append(entries, rel)
				return nil
			})
			ts.Logf("STEPLOG level=STEP name=list_tree outcome=ok detail=dir=%s n=%d entries=%v",
				filepath.Base(args[0]), len(entries), entries)
		},
		// assert_tree_unchanged dir snapshot_file — purity: no new/removed paths.
		"assert_tree_unchanged": func(ts *testscript.TestScript, neg bool, args []string) {
			if neg {
				ts.Fatalf("assert_tree_unchanged does not support !")
			}
			if len(args) != 2 {
				ts.Fatalf("usage: assert_tree_unchanged <dir> <snapshot_file>")
			}
			dir := ts.MkAbs(args[0])
			want := strings.TrimSpace(string(readScriptFile(ts, args[1])))
			got := strings.Join(listRelSorted(ts, dir), "\n")
			if got != want {
				ts.Fatalf("tree changed under %s\n--- want ---\n%s\n--- got ---\n%s",
					args[0], want, got)
			}
			ts.Logf("STEPLOG level=ASSERT name=tree_unchanged outcome=ok detail=dir=%s", args[0])
		},
		// snapshot_tree dir out_file — write sorted relative listing.
		"snapshot_tree": func(ts *testscript.TestScript, neg bool, args []string) {
			if neg {
				ts.Fatalf("snapshot_tree does not support !")
			}
			if len(args) != 2 {
				ts.Fatalf("usage: snapshot_tree <dir> <out_file>")
			}
			dir := ts.MkAbs(args[0])
			body := strings.Join(listRelSorted(ts, dir), "\n")
			if body != "" {
				body += "\n"
			}
			ts.Check(os.WriteFile(ts.MkAbs(args[1]), []byte(body), 0o644))
			ts.Logf("STEPLOG level=FIXTURE name=snapshot_tree outcome=ok detail=dir=%s out=%s",
				args[0], args[1])
		},
	}
}

func readScriptFile(ts *testscript.TestScript, name string) []byte {
	switch name {
	case "stdout":
		return []byte(ts.ReadFile("stdout"))
	case "stderr":
		return []byte(ts.ReadFile("stderr"))
	default:
		return []byte(ts.ReadFile(name))
	}
}

func extractPlanSHA256(ts *testscript.TestScript, raw []byte) string {
	// Prefer JSON envelope result.plan_sha256; fall back to text "plan_sha256=".
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err == nil {
		if result, ok := env["result"].(map[string]any); ok {
			if sha, ok := result["plan_sha256"].(string); ok {
				return sha
			}
		}
		// Some success envelopes nest differently; scan top-level too.
		if sha, ok := env["plan_sha256"].(string); ok {
			return sha
		}
	}
	s := string(raw)
	const key = "plan_sha256="
	if i := strings.Index(s, key); i >= 0 {
		rest := s[i+len(key):]
		rest = strings.TrimSpace(rest)
		// Take hex run.
		j := 0
		for j < len(rest) && isHex(rest[j]) {
			j++
		}
		if j == 64 {
			return rest[:j]
		}
	}
	// JSON substring fallback.
	const jkey = `"plan_sha256":"`
	if i := strings.Index(s, jkey); i >= 0 {
		rest := s[i+len(jkey):]
		if k := strings.IndexByte(rest, '"'); k == 64 {
			return rest[:k]
		}
	}
	ts.Logf("STEPLOG level=FAIL name=extract_plan_sha256 outcome=fail detail=body_head=%q", truncateForLog(s, 200))
	return ""
}

func isHex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func listRelSorted(ts *testscript.TestScript, dir string) []string {
	var entries []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		// Normalize to slash for cross-platform snapshot equality.
		entries = append(entries, filepath.ToSlash(rel))
		return nil
	})
	ts.Check(err)
	sort.Strings(entries)
	return entries
}

func truncateForLog(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func findRepoRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("runtime.Caller failed")
	}
	// cmd/foundry/script_test.go → repo root
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return "", fmt.Errorf("go.mod not found at %s: %w", root, err)
	}
	return root, nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
