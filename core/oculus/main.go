package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup

	if len(args) == 1 {
		fmt.Fprintf(os.Stderr, usage)
		os.Exit(1)
	}

	switch args[1] {
	case "init":
		err := config.GenerateNewConfig()
		if err != nil { log.Fatal(err) }
	case "run":
		conf, err := config.ProcessConfigFile()
		if err != nil { log.Fatal(err) }

		fd, err := watcher.NewWatcher()
		if err != nil { fmt.Printf("%v", err) }

		log.Printf("Listening in [ %v ]... \n", conf.Dir)
		wg.Add(1)
		fd.Start(conf, ctx, &wg)
	default:
		log.Fatal("Unknown command \n")
	}

	<-ctx.Done()
	wg.Wait()
}
