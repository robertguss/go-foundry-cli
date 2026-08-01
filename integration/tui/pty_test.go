//go:build tui_pty

package tui_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"github.com/robertguss/go-foundry-cli/internal/testutil"
)

// TestTUI_PTY_QuitRestore builds a generated TUI and checks the process exits
// 0 after sending 'q' under a PTY (Section 18.6 smoke). Full E4 matrices remain
// the reference for termios equality; this guards the generated shell binary.
func TestTUI_PTY_QuitRestore(t *testing.T) {
	log := testutil.New(t)
	log.Phase("pty_quit")
	dest := generateMinimalTUI(t, log)
	bin := buildTUIBinary(t, log, dest, "smoke-tui")

	cmd := exec.Command(bin)
	cmd.Dir = dest
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "TERM=xterm-256color")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Fail("pty_start", err.Error())
	}
	defer func() { _ = ptmx.Close() }()

	// Give the program a moment to enter the alternate screen.
	time.Sleep(200 * time.Millisecond)
	if _, err := ptmx.Write([]byte("q")); err != nil {
		log.Fail("write_q", err.Error())
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				log.Fail("wait", err.Error())
			}
		}
		log.Assert("exit_0", code == 0, 0, code)
		log.Step("pty_quit", testutil.OutcomeOK, "exit="+itoa(code))
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Signal(syscall.SIGTERM)
		log.Fail("timeout", "TUI did not exit after q")
	}
	log.PhaseEnd("pty_quit", testutil.OutcomeOK)
}

// TestTUI_PTY_SIGINT exits 130 under external interrupt.
func TestTUI_PTY_SIGINT(t *testing.T) {
	log := testutil.New(t)
	log.Phase("pty_sigint")
	dest := generateMinimalTUI(t, log)
	bin := buildTUIBinary(t, log, dest, "smoke-tui")

	cmd := exec.Command(bin)
	cmd.Dir = dest
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "TERM=xterm-256color")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Fail("pty_start", err.Error())
	}
	defer func() { _ = ptmx.Close() }()
	time.Sleep(200 * time.Millisecond)
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		log.Fail("sigint", err.Error())
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				log.Fail("wait", err.Error())
			}
		}
		// 130 is normative; some environments may surface 2 — accept 130 only.
		log.Assert("exit_130", code == 130, 130, code)
		log.Step("pty_sigint", testutil.OutcomeOK, "exit="+itoa(code)+" path="+filepath.Base(bin))
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		log.Fail("timeout", "TUI did not exit after SIGINT")
	}
	log.PhaseEnd("pty_sigint", testutil.OutcomeOK)
}

// TestTUI_PTY_DistributionQuitRestore is product E2E C4: generated public TUI
// with profiles=["distribution"] exits 0 after 'q' under a PTY
// (go-foundry-cli-79a.6).
func TestTUI_PTY_DistributionQuitRestore(t *testing.T) {
	log := testutil.New(t)
	log.Phase("pty_dist_quit")
	dest := generateDistributionTUI(t, log)
	bin := buildTUIBinary(t, log, dest, "dist-tui")

	cmd := exec.Command(bin)
	cmd.Dir = dest
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "TERM=xterm-256color")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Fail("pty_start", err.Error())
	}
	defer func() { _ = ptmx.Close() }()

	time.Sleep(200 * time.Millisecond)
	if _, err := ptmx.Write([]byte("q")); err != nil {
		log.Fail("write_q", err.Error())
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				log.Fail("wait", err.Error())
			}
		}
		log.Assert("exit_0", code == 0, 0, code)
		log.Step("pty_dist_quit", testutil.OutcomeOK, "exit="+itoa(code))
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Signal(syscall.SIGTERM)
		log.Fail("timeout", "dist TUI did not exit after q")
	}
	log.PhaseEnd("pty_dist_quit", testutil.OutcomeOK)
}
