package watcher

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/ericx-x/oculus/internal/config"
	"github.com/ericx-x/oculus/internal/runner"
	"github.com/fsnotify/fsnotify"
)

// Watcher manages filesystem notifications driven entirely by the rules configuration.
type Watcher struct {
	watcher *fsnotify.Watcher
	logger  *slog.Logger
}

// NewWatcher creates and initializes a new Watcher instance that reports through logger.
func NewWatcher(logger *slog.Logger) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		watcher: w,
		logger:  logger,
	}, nil
}

// Close stops the watcher and releases its underlying resources.
func (fw *Watcher) Close() error {
	return fw.watcher.Close()
}

// eventTypeMatches reports whether the fsnotify event matches any of the rule's declared event types.
// An empty events list is treated as matching all event types.
func eventTypeMatches(event fsnotify.Event, ruleEvents []string) bool {
	if len(ruleEvents) == 0 {
		return true
	}

	for _, e := range ruleEvents {
		switch strings.ToLower(e) {
		case "modify", "write":
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Chmod) {
				return true
			}
		case "create":
			if event.Has(fsnotify.Create) {
				return true
			}
		case "delete", "remove":
			if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
				return true
			}
		case "rename":
			if event.Has(fsnotify.Rename) {
				return true
			}
		}
	}

	return false
}

// globPrefix returns the non-glob leading segment of a glob pattern, used as the watch root.
// For example, "./internal/**/*.go" yields "./internal"; "/srv/app/**/*.go" yields "/srv/app".
func globPrefix(pattern string) string {
	slashed := filepath.ToSlash(pattern)
	isAbs := strings.HasPrefix(slashed, "/")

	parts := strings.Split(strings.TrimPrefix(slashed, "/"), "/")
	var prefix []string
	for _, p := range parts {
		if strings.ContainsAny(p, "*?[{") {
			break
		}
		prefix = append(prefix, p)
	}

	if len(prefix) == 0 {
		if isAbs {
			return "/"
		}
		return "."
	}

	result := strings.Join(prefix, "/")
	if isAbs {
		result = "/" + result
		return filepath.FromSlash(result)
	}

	// filepath.Join cleans redundant ./ prefixes and normalises separators.
	result = filepath.Join(prefix...)
	if result == "" || result == "." {
		return "."
	}
	return result
}

// deriveWatchRoots extracts unique, non-glob prefix paths from all rule patterns.
// These are the directories that fsnotify must recursively register.
func deriveWatchRoots(rules []config.RuleConfig) []string {
	seen := map[string]bool{}
	var roots []string
	for _, rule := range rules {
		root := globPrefix(rule.Pattern)
		if !seen[root] {
			seen[root] = true
			roots = append(roots, root)
		}
	}
	return roots
}

// Start begins watching based on each rule's pattern. Watch roots are derived automatically
// from rule patterns, eliminating the need for a separate to-scan configuration.
func (fw *Watcher) Start(conf *config.Config, ctx context.Context, wg *sync.WaitGroup) error {
	// Walk function: registers directories, skipping ignored ones.
	watch := func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if IsIgnored(p, true, conf.Ignore) {
				return filepath.SkipDir
			}
			return fw.watcher.Add(p)
		}
		return nil
	}

	roots := deriveWatchRoots(conf.Rules)
	for _, root := range roots {
		if IsIgnored(root, true, conf.Ignore) {
			continue
		}
		if err := filepath.WalkDir(root, watch); err != nil {
			return fmt.Errorf("failed to walk directory %s: %w", root, err)
		}
	}

	// Build one debounce timer per rule. A minimum floor of 1ms prevents
	// a zero-duration timer from firing before the Reset call returns.
	timers := make([]*time.Timer, len(conf.Rules))
	for i, rule := range conf.Rules {
		d := time.Duration(rule.DebounceMS) * time.Millisecond
		if d <= 0 {
			d = 1 * time.Millisecond
		}
		t := time.NewTimer(d)
		t.Stop()
		timers[i] = t
	}

	// One goroutine per rule drains its dedicated timer and dispatches the command.
	for i, rule := range conf.Rules {
		go func(rule config.RuleConfig, t *time.Timer) {
			for {
				select {
				case <-t.C:
					if rule.Unexpected {
						fw.logger.Warn("unexpected change detected",
							"event", "unexpected_change",
							"rule", rule.Name,
						)
						continue
					}
					cmdArgs := strings.Fields(rule.Command)
					timeout := time.Duration(rule.TimeoutSeconds) * time.Second
					if err := runner.RunWithTimeout(ctx, timeout, cmdArgs, fw.logger); err != nil {
						fw.logger.Error("rule command failed",
							"event", "command_failed",
							"rule", rule.Name,
							"error", err,
						)
					}
				case <-ctx.Done():
					return
				}
			}
		}(rule, timers[i])
	}

	go func(ctx context.Context) {
		defer wg.Done()
		defer fw.watcher.Close()

		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}

				if IsIgnored(event.Name, false, conf.Ignore) {
					continue
				}

				// Dynamically register any newly created subdirectory.
				if event.Has(fsnotify.Create) {
					_ = filepath.WalkDir(event.Name, watch)
				}

				// Match the event against every enabled rule and arm the appropriate timer.
				normalized := filepath.ToSlash(event.Name)
				for i, rule := range conf.Rules {
					if !rule.Enabled {
						continue
					}
					if !eventTypeMatches(event, rule.Events) {
						continue
					}
					matched, _ := doublestar.Match(rule.Pattern, normalized)
					if matched {
						fw.logger.Info("rule matched",
							"event", "rule_matched",
							"rule", rule.Name,
							"file", normalized,
						)

						d := time.Duration(rule.DebounceMS) * time.Millisecond
						if d <= 0 {
							d = 1 * time.Millisecond
						}
						timers[i].Reset(d)
					}
				}

			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				fw.logger.Error("watcher error",
					"event", "watcher_error",
					"error", err,
				)

			case <-ctx.Done():
				return
			}
		}
	}(ctx)

	return nil
}
