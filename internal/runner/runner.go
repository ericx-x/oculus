package runner

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
)

var (
	mu         sync.Mutex
	cancelPrev context.CancelFunc
	donePrev   chan struct{}
)

// Run terminates any currently running process and starts a new execution of the provided command.
func Run(ctx context.Context, c []string) error {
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
	cmdDone := make(chan struct{})

	cmd := exec.CommandContext(cmdCtx, c[0], c[1:]...)
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	if err := cmd.Start(); err != nil {
		cmdCancel()
		close(cmdDone)
		cancelPrev = nil
		donePrev = nil
		return err
	}

	cancelPrev = cmdCancel
	donePrev = cmdDone

	go func() {
		defer close(cmdDone)
		err := cmd.Wait()
		if err != nil {
			log.Printf("Process finished: %v\n", err)
		}
	}()

	return nil
}
