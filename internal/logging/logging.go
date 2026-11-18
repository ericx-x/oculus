// Package logging builds the process logger from the logging configuration.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/ericx-x/oculus/internal/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	defaultFormat     = "text"
	defaultMaxSizeMB  = 10
	defaultMaxBackups = 5
)

// New creates a structured logger from cfg. When logging is enabled, records are
// written to a rotating file whose relative path is resolved against workDir;
// otherwise they are written to stderr using the configured format. The returned
// closer must be closed on shutdown when non-nil.
func New(cfg config.LoggingConfig, workDir string) (*slog.Logger, io.Closer, error) {
	level, format, err := parseOptions(cfg)
	if err != nil {
		return nil, nil, err
	}

	if !cfg.Enabled {
		return newLogger(cfg.IncludePID, level, format, os.Stderr), nil, nil
	}

	path, err := resolvePath(workDir, cfg.Path)
	if err != nil {
		return nil, nil, err
	}
	if err := prepareFile(path); err != nil {
		return nil, nil, err
	}

	rotation := cfg.Rotation
	if rotation.MaxSizeMB <= 0 {
		rotation.MaxSizeMB = defaultMaxSizeMB
	}
	if rotation.MaxBackups <= 0 {
		rotation.MaxBackups = defaultMaxBackups
	}

	file := &lumberjack.Logger{
		Filename:   path,
		MaxSize:    rotation.MaxSizeMB,
		MaxBackups: rotation.MaxBackups,
		Compress:   rotation.Compress,
	}

	return newLogger(cfg.IncludePID, level, format, file), file, nil
}

// parseOptions validates and normalizes the configured level and format.
func parseOptions(cfg config.LoggingConfig) (slog.Level, string, error) {
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return 0, "", err
	}

	format := strings.ToLower(strings.TrimSpace(cfg.Format))
	if format == "" {
		format = defaultFormat
	}
	if format != "json" && format != "text" {
		return 0, "", fmt.Errorf("invalid logging format %q: expected json or text", cfg.Format)
	}

	return level, format, nil
}

// newLogger builds a logger around out, selecting the handler by format and
// attaching the process ID to every record when requested.
func newLogger(includePID bool, level slog.Level, format string, out io.Writer) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(out, opts)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}

	logger := slog.New(handler)
	if includePID {
		logger = logger.With("pid", os.Getpid())
	}

	return logger
}

// parseLevel converts the configured level name into a slog level.
func parseLevel(raw string) (slog.Level, error) {
	if strings.TrimSpace(raw) == "" {
		return slog.LevelInfo, nil
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(raw)); err != nil {
		return 0, fmt.Errorf("invalid logging level %q: %w", raw, err)
	}

	return level, nil
}

// resolvePath returns the absolute log path, resolving relative paths against workDir.
func resolvePath(workDir, path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("logging.path is required when logging is enabled")
	}

	if !filepath.IsAbs(path) {
		base := workDir
		if strings.TrimSpace(base) == "" {
			base = "."
		}
		path = filepath.Join(base, path)
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve logging path: %w", err)
	}

	return abs, nil
}

// prepareFile creates the log directory and verifies the file is writable up front,
// since lumberjack defers opening the file until the first write and would
// otherwise fail silently on a broken path.
func prepareFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create log directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}

	return f.Close()
}
