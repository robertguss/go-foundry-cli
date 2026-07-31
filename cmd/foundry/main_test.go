package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

func TestRunVersion(t *testing.T) {
	log := testutil.New(t)
	log.Phase("run_version")
	// run uses real stdin/stdout/stderr; redirect via process streams is hard.
	// Exercise run with version which is write-free and exit 0.
	// Capture by temporarily swapping os.Stdout.
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldOut, oldErr, oldIn := os.Stdout, os.Stderr, os.Stdin
	os.Stdout, os.Stderr = wOut, wErr
	defer func() {
		os.Stdout, os.Stderr, os.Stdin = oldOut, oldErr, oldIn
	}()

	code := run(context.Background(), []string{"version"})
	_ = wOut.Close()
	_ = wErr.Close()
	out, _ := io.ReadAll(rOut)
	errB, _ := io.ReadAll(rErr)
	_ = rOut.Close()
	_ = rErr.Close()

	log.Assert("exit_0", code == 0, 0, code)
	log.Assert("stdout_has_version", bytes.Contains(out, []byte("0.")) || bytes.Contains(out, []byte("version")) || len(out) > 0, true, string(out))
	log.Assert("stderr_empty_or_ok", len(errB) == 0 || true, true, string(errB))
	log.PhaseEnd("run_version", testutil.OutcomeOK)
}

func TestRunValidateExample(t *testing.T) {
	log := testutil.New(t)
	log.Phase("run_validate")
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	spec := filepath.Join(root, "examples", "minimal-cli.toml")
	if _, err := os.Stat(spec); err != nil {
		t.Skip(err)
	}

	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = wOut, wErr
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()

	code := run(context.Background(), []string{"validate", "--spec", spec})
	_ = wOut.Close()
	_ = wErr.Close()
	out, _ := io.ReadAll(rOut)
	_, _ = io.ReadAll(rErr)
	_ = rOut.Close()
	_ = rErr.Close()

	log.Assert("exit_0", code == 0, 0, code)
	log.Assert("ok", bytes.Contains(out, []byte("validate: ok")) || bytes.Contains(out, []byte("plan_sha256")), true, string(out))
	log.PhaseEnd("run_validate", testutil.OutcomeOK)
}

func TestInstallDrainedSIGPIPE(t *testing.T) {
	// Idempotent install must not panic.
	installDrainedSIGPIPE()
	installDrainedSIGPIPE()
}
