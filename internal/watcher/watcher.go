package watcher

import (
	"context"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/ericx-x/oculus/internal/config"
	"github.com/ericx-x/oculus/internal/runner"
	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	watcher *fsnotify.Watcher
}

func NewWatcher() (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		watcher: w,
	}, nil
}

// Start the closure for reading
func (fw *Watcher) Start(conf *config.Config, ctx context.Context, wg *sync.WaitGroup) error {
	// Set a timer to debounce events stream
	d := 1 * time.Second
	timer := time.NewTimer(d)
	timer.Stop()
	defer wg.Done()

	// Walk Function to skip especified dirs and extentions
	watch := func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compare the ignore slice with the created dir
		if e.IsDir() && slices.Contains(conf.IgnoreDir, e.Name()) {
			return filepath.SkipDir
		}

		fw.watcher.Add(p)
		return nil
	}

	filepath.WalkDir(conf.Dir, watch)

	go func(ctx context.Context) {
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
					isDir := false

					if event.Has(fsnotify.Remove) {
						timer.Reset(d)
						continue
					}

					// Track the file info
					info, err := os.Lstat(event.Name)
					if err != nil {
						continue
					}

					// Only if is directory or the extension is desire
					if isDir || slices.Contains(conf.Extensions, e) {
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
				runner.Run(ctx, conf.Command)
			case <-ctx.Done():
				return
			}
		}
	}(ctx)

	return nil
}
