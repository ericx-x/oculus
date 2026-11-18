package runner

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"
)

var (
	mu         sync.Mutex
	cancelPrev context.CancelFunc
	donePrev   chan struct{}
)

// Run terminates any currently running process and starts a new execution of the
// provided command without a timeout. Failures are reported through logger.
func Run(ctx context.Context, c []string, logger *slog.Logger) error {
	return RunWithTimeout(ctx, 0, c, logger)
}

// RunWithTimeout terminates any currently running process and starts a new execution
// of the provided command. A positive timeout kills the command when it expires;
// the timeout context is released only after the process exits. Failures are
// reported through logger.
func RunWithTimeout(ctx context.Context, timeout time.Duration, c []string, logger *slog.Logger) error {
	if len(c) == 0 {
		return fmt.Errorf("no command provided")
	}

	mu.Lock()
	defer mu.Unlock()

	// Terminate previous execution and wait for its completion to avoid race conditions
	if cancelPrev != nil {
		cancelPrev()
		if donePrev != nil {
			<-donePrev
		}
	}

	cmdCtx, cmdCancel := context.WithCancel(ctx)

	var timeoutCancel context.CancelFunc
	if timeout > 0 {
		cmdCtx, timeoutCancel = context.WithTimeout(cmdCtx, timeout)
	}

	cmdDone := make(chan struct{})

	cmd := exec.CommandContext(cmdCtx, c[0], c[1:]...)
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	if err := cmd.Start(); err != nil {
		cmdCancel()
		if timeoutCancel != nil {
			timeoutCancel()
		}
		close(cmdDone)
		cancelPrev = nil
		donePrev = nil
		return err
	}

	cancelPrev = cmdCancel
	donePrev = cmdDone

	go func() {
		defer close(cmdDone)
		defer cmdCancel()
		if timeoutCancel != nil {
			defer timeoutCancel()
		}
		if err := cmd.Wait(); err != nil {
			logger.Error("process exited with error",
				"event", "process_failed",
				"error", err,
			)
		}
	}()

	return nil
}
