package runner

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

// run execute the command passed as argument
func Run(c string) {
	commSlices := strings.Fields(c)

	if len(commSlices) == 0 {
		return
	}

	command := commSlices[0]
	args := commSlices[:1]

	cmd := exec.Command(command, args...)

	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Println("Executing", command)
	err := cmd.Run()

	if err != nil {
		log.Printf("Error executing the command %v", err)
	}
}
