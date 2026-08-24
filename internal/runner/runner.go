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
	currentCmd *exec.Cmd
)

// Run terminates any currently running process and starts a new execution of the provided command.
func Run(ctx context.Context, c []string) error {
	if len(c) == 0 {
		return fmt.Errorf("no command provided")
	}

	mu.Lock()
	defer mu.Unlock()

	if currentCmd != nil && currentCmd.Process != nil {
		_ = currentCmd.Process.Kill()
		_ = currentCmd.Wait()
	}

	currentCmd = exec.CommandContext(ctx, c[0], c[1:]...)
	currentCmd.Stderr = os.Stderr
	currentCmd.Stdin = os.Stdin
	currentCmd.Stdout = os.Stdout

	if err := currentCmd.Start(); err != nil {
		return err
	}

	cmd := currentCmd
	go func() {
		err := cmd.Wait()
		if err != nil {
			log.Printf("Process finished: %v\n", err)
		}
	}()

	return nil
}
