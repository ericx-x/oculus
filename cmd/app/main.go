package main

import (
	"fmt"
	"os"

	"github.com/ericx-x/oculus/internal/config"
	"github.com/ericx-x/oculus/internal/watcher"
)

const (
	usage string = "usage:\n init - creates a new config file\n run - start scanning with the config from the file"
)

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Println(usage)
	} else if len(args) == 2 && args[1] == "init" {
		config.CreateConf()
	}

	conf := config.Reader()

	fd, err := watcher.NewWatcher()
	if err != nil {
		fmt.Printf("%v", err)
	}

	fd.Start(conf.Path, conf.Path)
	// log.Printf("Listening in %s", absolutePath)

	// select {}
}
