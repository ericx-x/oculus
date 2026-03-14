package watcher

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/ericx-x/oculus/internal/runner"
	"github.com/fsnotify/fsnotify"
)

type WatcherS struct {
	watcher *fsnotify.Watcher
	done    chan bool
}

func NewWatcher() (*WatcherS, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &WatcherS{
		watcher: w,
		done:    make(chan bool),
	}, nil
}

// Start the closure for reading
func (fw *WatcherS) Start(root string, ext []string, ignoreDirs []string, cmd []string) error {
	// Set a timer to debounce events stream
	d := 500 * time.Millisecond
	timer := time.NewTimer(d)
	timer.Stop()

	// Function to skip especified dirs and extentions
	watch := func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compare the ignore slice with the created dir
		if e.IsDir() && slices.Contains(ignoreDirs, e.Name()) {
			return filepath.SkipDir
		}

		fw.watcher.Add(p)
		return nil
	}

	filepath.WalkDir(root, watch)

	go func() {
		defer fw.watcher.Close()

		// Blocks for listen events from fsnotify
		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}

				if event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) || event.Has(fsnotify.Write) {
					e := filepath.Ext(event.Name)
					log.Printf("Event detected %v", event.String())
					isDir := false

					if event.Has(fsnotify.Remove) {
						log.Printf("Event detected %v", event.String())
						timer.Reset(d)
						continue
					}

					// Track the file info
					info, err := os.Stat(event.Name)
					if err != nil {
						continue
					}

					// Only if is directory or the extension is desire
					if isDir || slices.Contains(ext, e) {
						if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Chmod) || event.Has(fsnotify.Rename) {
							if event.Has(fsnotify.Create) && info.IsDir() {
								filepath.WalkDir(event.Name, watch)
							}

							timer.Reset(d)
						}
					}
				}
			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				log.Fatal(err)
			case <-timer.C: // If no event reset the timer then executes the command
				go runner.Run(cmd)
			case <-fw.done:
				return
			}
		}
	}()

	return nil
}
