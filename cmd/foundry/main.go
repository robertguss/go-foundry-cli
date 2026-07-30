// Command foundry is the process boundary for the Foundry CLI.
//
// This file is the only permitted os.Exit site (REQ-181) and registers the
// drained SIGPIPE handler required by Section 36.5 so a broken pipe cannot
// kill the process mid-transaction.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Section 36.5 / REQ-158: subscribe to SIGPIPE so writes to a broken
	// stdout/stderr return EPIPE instead of killing the process. The channel
	// is drained so notifications never block. Child processes retain default
	// SIGPIPE disposition (fork/exec resets handlers).
	sigpipe := make(chan os.Signal, 1)
	signal.Notify(sigpipe, syscall.SIGPIPE)
	go func() {
		for range sigpipe {
			// Drained: discard. Go runtime converts subsequent writes to EPIPE.
		}
	}()

	code := run(context.Background(), os.Args[1:])
	os.Exit(code)
}

// run is the sole error-to-exit translation point. Product command wiring
// lands in internal/cli (P1); until then this is a thin scaffold.
func run(ctx context.Context, args []string) int {
	_ = ctx
	_ = args
	// Scaffold placeholder: full Cobra root command arrives with internal/cli.
	// Exit 0 so `go run ./cmd/foundry` and CI smoke builds succeed.
	fmt.Fprintln(os.Stderr, "foundry: scaffold only — commands land in Phase 1 (validate/plan/catalog/version)")
	return 0
}
