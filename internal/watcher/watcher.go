package watcher

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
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

/*
Start the closure for reading
*/
func (fw *FdWatcher) Start(root string, cmd []string) error {
	d := 500 * time.Millisecond
	timer := time.NewTimer(d)
	timer.Stop()

	watch := func(p string, e fs.DirEntry, err error) error {
		if err == nil && e.IsDir() {
			fw.watcher.Add(p)
		}
		return err
	}
	filepath.WalkDir(root, watch)

	go func() {
		defer fw.watcher.Close()
		/*
			Blocks for listen events from fsnotify
		*/
		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) || event.Has(fsnotify.Write) {
					timer.Reset(d)
					fmt.Println("Event detected ", event.String())
					if event.Op.String() == "CREATE" {
						info, err := os.Stat(event.Name)
						if err == nil && info.IsDir() {
							filepath.WalkDir(event.Name, watch)
						}
					}
				}
			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				log.Fatal(err)
			case <-timer.C: // If no event reset the timer then executes the command
				runner.Run(cmd)
			case <-fw.done:
				return
			}
		}
	}()
	return nil
}
