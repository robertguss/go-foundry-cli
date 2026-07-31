//go:build unix

package gitinit_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robertguss/go-foundry-cli/internal/testutil"
	"github.com/robertguss/go-foundry-cli/internal/toolrun"
)

// memLog records GitStep calls for timeline assertions.
type memLog struct {
	mu      sync.Mutex
	entries []logEntry
}

type logEntry struct {
	Step, Outcome, Detail string
}

func (m *memLog) GitStep(step, outcome, detail string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = append(m.entries, logEntry{step, outcome, detail})
}

func (m *memLog) Entries() []logEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]logEntry, len(m.entries))
	copy(out, m.entries)
	return out
}

func (m *memLog) Has(step, outcome string) bool {
	for _, e := range m.Entries() {
		if e.Step == step && e.Outcome == outcome {
			return true
		}
	}
	return false
}

func (m *memLog) DetailContains(substr string) bool {
	for _, e := range m.Entries() {
		if strings.Contains(e.Detail, substr) {
			return true
		}
	}
	return false
}

func captureOrig(t *testing.T) *toolrun.OriginalCWD {
	t.Helper()
	orig, err := toolrun.CaptureOriginalCWD()
	if err != nil {
		t.Fatalf("CaptureOriginalCWD: %v", err)
	}
	t.Cleanup(func() { _ = orig.Close() })
	return orig
}

func openStageFD(t *testing.T, dir string) int {
	t.Helper()
	fd, err := toolrun.OpenDirFD(dir)
	if err != nil {
		t.Fatalf("OpenDirFD(%s): %v", dir, err)
	}
	t.Cleanup(func() { _ = toolrun.CloseFD(fd) })
	return fd
}

func newExecutor(t *testing.T, opts toolrun.BoundStarterOptions) *toolrun.Executor {
	t.Helper()
	orig := captureOrig(t)
	starter, err := toolrun.NewBoundStarter(orig, opts)
	if err != nil {
		t.Fatalf("NewBoundStarter: %v", err)
	}
	ex, err := toolrun.NewExecutor(starter)
	if err != nil {
		t.Fatalf("NewExecutor: %v", err)
	}
	ex.KillGrace = 50 * time.Millisecond
	return ex
}

func lookGit(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	return p
}

func stageWithFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// fakeRunner records StepRequests and optionally runs a real StartChild-less path.
type fakeRunner struct {
	mu       sync.Mutex
	Calls    []toolrun.StepRequest
	Result   toolrun.StepResult
	ResultFn func(toolrun.StepRequest) toolrun.StepResult
}

func (f *fakeRunner) Run(_ context.Context, req toolrun.StepRequest) toolrun.StepResult {
	f.mu.Lock()
	defer f.mu.Unlock()
	// deep-ish copy of request for assertions
	cp := req
	cp.Args = append([]string(nil), req.Args...)
	if req.Env != nil {
		cp.Env = make(map[string]string, len(req.Env))
		for k, v := range req.Env {
			cp.Env[k] = v
		}
	}
	f.Calls = append(f.Calls, cp)
	if f.ResultFn != nil {
		return f.ResultFn(req)
	}
	return f.Result
}

func (f *fakeRunner) CallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Calls)
}

func (f *fakeRunner) Last() toolrun.StepRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.Calls) == 0 {
		return toolrun.StepRequest{}
	}
	return f.Calls[len(f.Calls)-1]
}

// successStep builds a synthetic successful StepResult for fakeRunner tests
// that still need semantic validation to pass — those tests must plant a
// real .git or skip semantic via a real executor.
func successStep(argv []string, env map[string]string) toolrun.StepResult {
	// Use a real zero result shape: OK() requires err==nil, FailClass=="", ExitCode==0.
	// StepResult fields are mostly public; err is private — so we cannot construct
	// a true OK() from outside toolrun without running Executor.
	// Therefore unit tests that need OK() use real Executor + StartChild fake
	// that creates a minimal .git layout, or use real git.
	_ = argv
	_ = env
	return toolrun.StepResult{ExitCode: 0, Argv: argv, EnvHash: toolrun.AllowlistHash(env)}
}

// plantMinimalGit creates the minimum .git layout ValidateSemanticGit accepts.
func plantMinimalGit(t *testing.T, stageDir, branch string) {
	t.Helper()
	if branch == "" {
		branch = "main"
	}
	git := filepath.Join(stageDir, ".git")
	for _, d := range []string{
		filepath.Join(git, "objects", "info"),
		filepath.Join(git, "objects", "pack"),
		filepath.Join(git, "refs", "heads"),
		filepath.Join(git, "refs", "tags"),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(git, "HEAD"), []byte("ref: refs/heads/"+branch+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(git, "config"), []byte("[core]\n\trepositoryformatversion = 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// plantGitViaFakeStart is a StartChild that plants semantic-valid .git and succeeds.
func plantGitViaFakeStart(stageDir, branch string) toolrun.BoundStarterOptions {
	return toolrun.BoundStarterOptions{
		StartChild: func(_ context.Context, binary string, args, env []string, dir string, _ int, _ time.Duration) (int, func() ([]byte, []byte, error), error) {
			if dir != "" {
				return 0, nil, fmt.Errorf("pathname Dir set: %q", dir)
			}
			// Mimic git init by planting layout.
			// Extract branch from args.
			b := branch
			for _, a := range args {
				if strings.HasPrefix(a, "--initial-branch=") {
					b = strings.TrimPrefix(a, "--initial-branch=")
				}
			}
			git := filepath.Join(stageDir, ".git")
			_ = os.MkdirAll(filepath.Join(git, "objects", "info"), 0o755)
			_ = os.MkdirAll(filepath.Join(git, "objects", "pack"), 0o755)
			_ = os.MkdirAll(filepath.Join(git, "refs", "heads"), 0o755)
			_ = os.MkdirAll(filepath.Join(git, "refs", "tags"), 0o755)
			_ = os.WriteFile(filepath.Join(git, "HEAD"), []byte("ref: refs/heads/"+b+"\n"), 0o644)
			_ = os.WriteFile(filepath.Join(git, "config"), []byte("[core]\n\trepositoryformatversion = 0\n"), 0o644)
			_ = binary
			_ = env
			return 7001, func() ([]byte, []byte, error) {
				return []byte("Initialized empty Git repository\n"), nil, nil
			}, nil
		},
	}
}

// ensure no unused import when helpers evolve
var _ = testutil.New
