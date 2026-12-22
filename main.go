// Command tanvil manages a Talos Linux cluster through the Talos and Kubernetes Go APIs.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/vchrisb/tanvil/internal/cli"
	"github.com/vchrisb/tanvil/internal/cluster"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	code := report(os.Stderr, cli.NewRootCommand().ExecuteContext(ctx))

	stop()
	os.Exit(code)
}

// report prints err and returns the exit status: 2 when "update --dry-run" found changes, 1 for
// every other error. A cancelled operation is incomplete, so it must not look like a success.
func report(w io.Writer, err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, cluster.ErrChanges):
		fmt.Fprintln(w, err)

		return 2
	case errors.Is(err, cluster.ErrCancelled), errors.Is(err, cluster.ErrDrift):
		fmt.Fprintln(w, err)
	default:
		fmt.Fprintln(w, "Error:", err)
	}

	return 1
}
