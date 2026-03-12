package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ericx-x/oculus/internal/config"
	"github.com/ericx-x/oculus/internal/watcher"
)

const (
	usage string = `usage: <name> <command>

command-list: 
	"init" - creates a new config file
	"run" - start scanning the path defined in the file
`
)

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Fprintf(os.Stderr, usage)
		os.Exit(1)
	}

	switch args[1] {
	case "init":
		err := config.GenerateNewConfig()
		if err != nil {
			log.Fatal(err)
		}
	case "run":
		conf, err := config.ProcessConfigFile()
		if err != nil {
			log.Fatal(err)
		}
		fd, err := watcher.NewWatcher()
		if err != nil {
			fmt.Printf("%v", err)
		}
		log.Printf("Listening in %s", conf.Path)
		fd.Start(conf.Path, conf.Command)
	default:
		log.Fatal("Unknown command")
	}

	/*
		This select blocks the main thread
	*/
	select {}
}
