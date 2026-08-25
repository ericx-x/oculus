package watcher

import (
	"context"
	"fmt"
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

// Watcher manages filesystem notifications for configured directories and files.
type Watcher struct {
	watcher *fsnotify.Watcher
}

// NewWatcher creates and initializes a new Watcher instance.
func NewWatcher() (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		watcher: w,
	}, nil
}

// Close stops the watcher and releases its underlying resources.
func (fw *Watcher) Close() error {
	return fw.watcher.Close()
}

// isExplicitFile checks whether the given path matches any file in the explicitly watched files list.
func isExplicitFile(name string, files []string) bool {
	cleanName := filepath.Clean(name)
	for _, f := range files {
		if filepath.Clean(f) == cleanName {
			return true
		}
	}
	return false
}

// Start begins watching the configured directories and files for changes.
func (fw *Watcher) Start(conf *config.Config, ctx context.Context, wg *sync.WaitGroup) error {
	// Combine Ignore globs and legacy IgnoreDir
	allIgnores := append([]string{}, conf.ToScan.Ignore...)
	for _, ign := range conf.IgnoreDir {
		if ign != "" && !slices.Contains(allIgnores, ign) {
			allIgnores = append(allIgnores, ign)
		}
	}

	// Debounce timer for grouping rapid filesystem events
	d := 1 * time.Second
	timer := time.NewTimer(d)
	timer.Stop()

	// Walk function to add directories and skip ignored ones
	watch := func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip ignored directories
		if e.IsDir() {
			if IsIgnored(p, true, allIgnores) {
				return filepath.SkipDir
			}
			return fw.watcher.Add(p)
		}

		return nil
	}

	// Add all configured directories recursively
	for _, dir := range conf.ToScan.Directories {
		if IsIgnored(dir, true, allIgnores) {
			continue
		}
		if err := filepath.WalkDir(dir, watch); err != nil {
			return fmt.Errorf("failed to walk directory %s: %w", dir, err)
		}
	}

	// Add all explicitly configured individual files
	for _, file := range conf.ToScan.Files {
		if IsIgnored(file, false, allIgnores) {
			continue
		}
		if err := fw.watcher.Add(file); err != nil {
			return fmt.Errorf("failed to watch file %s: %w", file, err)
		}
	}

	go func(ctx context.Context) {
		defer wg.Done()
		defer fw.watcher.Close()

		// Listen for filesystem events
		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}

				// Check if event path matches any ignore patterns
				if IsIgnored(event.Name, false, allIgnores) {
					continue
				}

				if event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) || event.Has(fsnotify.Write) || event.Has(fsnotify.Chmod) {
					ext := filepath.Ext(event.Name)

					// Handle removed or renamed files where Lstat would fail
					if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
						if slices.Contains(conf.Extensions, ext) || isExplicitFile(event.Name, conf.ToScan.Files) {
							timer.Reset(d)
						}
						continue
					}

					// Inspect file/directory info
					info, err := os.Lstat(event.Name)
					if err != nil {
						continue
					}

					// If a new directory was created, recursively watch it if not ignored
					if info.IsDir() {
						if event.Has(fsnotify.Create) && !IsIgnored(event.Name, true, allIgnores) {
							_ = filepath.WalkDir(event.Name, watch)
						}
						continue
					}

					// Trigger debounce timer if file matches desired extensions or explicit file list
					if slices.Contains(conf.Extensions, ext) || isExplicitFile(event.Name, conf.ToScan.Files) {
						timer.Reset(d)
					}
				}
			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				log.Printf("Watcher error: %v\n", err)
			case <-timer.C: // Timer expired with no subsequent events, execute reaction command
				_ = runner.Run(ctx, conf.Command)
			case <-ctx.Done():
				return
			}
		}
	}(ctx)

	return nil
}
