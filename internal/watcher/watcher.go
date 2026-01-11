package watcher

import (
	"fmt"
	"log"
	"time"

	"github.com/ericx-x/oculus/internal/runner"
	"github.com/fsnotify/fsnotify"
)

type FdWatcher struct {
	watcher *fsnotify.Watcher
	done    chan bool
}

func NewWatcher() (*FdWatcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &FdWatcher{
		watcher: w,
		done:    make(chan bool),
	}, nil
}

// Start the closure for reading
func (fw *FdWatcher) Start(p string, cmd string) {
	err := fw.watcher.Add(p)
	d := 500 * time.Millisecond
	timer := time.NewTimer(d)
	timer.Stop()

	if err != nil {
		log.Fatal(err)
		return
	}

	go func() {
		defer fw.watcher.Close()

		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) || event.Has(fsnotify.Write) || event.Has(fsnotify.Chmod) {
					fmt.Println("Event detected ", event.String())

					timer.Reset(d)
				}

			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				fmt.Printf("Error reported %v", err)

			case <-timer.C:
				runner.Run(cmd)

			case <-fw.done:
				return
			}
		}
	}()
}
