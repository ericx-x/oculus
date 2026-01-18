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
	init - creates a new config file
	run - start scanning with the config defined in the file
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
		err := config.NewConf()
		if err != nil {
			log.Fatal(err)
		}
	case "run":
		conf, err := config.Reader()
		if err != nil {
			log.Fatal(err)
		}
		fd, err := watcher.NewWatcher()
		if err != nil {
			fmt.Printf("%v", err)
		}
		log.Printf("Listening in %s", conf.Path)
		fd.Start(conf.Path, conf.Path)
	default:
		log.Fatal("Command don't know")
	}
	// select {}
}
