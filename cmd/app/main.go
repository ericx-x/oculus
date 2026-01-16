package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ericx-x/oculus/internal/config"
	"github.com/ericx-x/oculus/internal/watcher"
)

const (
	usage string = "usage:\n init - creates a new config file\n run - start scanning with the config defined in the file"
)

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Fprintf(os.Stdout, usage)
		os.Exit(1)
	}

	switch args[1] {
	case "init":
		go config.NewConf()
	case "run":
		conf := config.Reader()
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
