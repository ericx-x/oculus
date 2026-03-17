package runner

import (
	"context"
	"log"
	"os"
	"os/exec"
)

var currentCmd *exec.Cmd

func Run(ctx context.Context, c []string) error {
    if currentCmd != nil && currentCmd.Process != nil {
        currentCmd.Process.Kill() 
        currentCmd.Wait()
    }
    
    currentCmd = exec.CommandContext(ctx, c[0], c[1:]...)
    currentCmd.Stderr = os.Stderr
    currentCmd.Stdin = os.Stdin
    currentCmd.Stdout = os.Stdout
    
    if err := currentCmd.Start(); err != nil {
        return err
    }

    go func() {
        err := currentCmd.Wait()
        if err != nil {
            log.Printf("Proceso finalizado: %v\n", err)
        }
    }()

    return nil
}
