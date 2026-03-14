package runner

import (
	"log"
	"os"
	"os/exec"
)

// Take the slice of strings and execute the command
func Run(c []string) error {
	log.Println("Runing", c)
	cmd := exec.Command(c[0], c[1:]...)
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}
