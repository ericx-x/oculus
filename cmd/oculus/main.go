package main

import (
	"flag"
	"log"
	"oculus/oculus/internal/runner"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

func main() {
	path := flag.String("path", "./", "-path='Path to scan'")
	command := flag.String("cmd", "echo 'Detected changes'", "Command to execute")
	flag.Parse()

	absolutePath, err := filepath.Abs(*path)

	if err != nil {
		log.Fatal(err)
	}

	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		log.Fatal("Error creating the watchers", err.Error())
	}
	defer watcher.Close()

	done := make(chan bool)

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}

				if event.Has(fsnotify.Create) || event.Has(fsnotify.Write) {
					log.Printf("Change detected, %s", event.Name)

					runner.Run(*command)
				}

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}

				log.Printf("%s", err.Error())
			}
		}
	}()

	err = watcher.Add(absolutePath)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Listening in %s", absolutePath)
	log.Printf("Executing %s", *command)

	<-done
}
