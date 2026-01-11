package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"github.com/ericx-x/oculus/internal/watcher"
)

func main() {
	path := flag.String("path", "./", "-path='Path to scan'")
	command := flag.String("cmd", "echo 'Detected changes'", "Command to execute")
	flag.Parse()

	absolutePath, err := filepath.Abs(*path)
	if err != nil {
		log.Fatal(err)
	}

	fd, err := watcher.NewWatcher()
	if err != nil {
		fmt.Printf("%v", err)
	}

	fd.Start(absolutePath, *command)

	log.Printf("Listening in %s", absolutePath)

	select {}
}
