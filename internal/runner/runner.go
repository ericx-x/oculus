package runner

import (
	"log"
	"os"
	"os/exec"
	"strings"
)

// run execute the command passed as argument
func run(c string) {
	commSlices := strings.Fields(c)

	if len(commSlices) == 0 {
		return
	}

	command := commSlices[0]
	args := commSlices[:1]

	cmd := exec.Command(command, args...)

	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err := cmd.Run()

	if err != nil {
		log.Printf("Error executing the command %v", err)
	} else {
		log.Println("Error executing the command")
	}
}
