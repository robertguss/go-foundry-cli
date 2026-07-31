// Command foundry is the process boundary for the Foundry CLI.
//
// This file is the only permitted os.Exit site (REQ-181) and registers the
// drained SIGPIPE handler required by Section 36.5 so a broken pipe cannot
// kill the process mid-transaction.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/robertguss/go-foundry-cli/internal/cli"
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

	// Single signal owner for cancellation (Section 13.6 / REQ-036): SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	code := run(ctx, os.Args[1:])
	os.Exit(code)
}

// run is the sole error-to-exit translation point (REQ-181).
func run(ctx context.Context, args []string) int {
	return cli.Run(ctx, args, cli.Streams{
		In:  os.Stdin,
		Out: os.Stdout,
		Err: os.Stderr,
	}, cli.Options{})
}
