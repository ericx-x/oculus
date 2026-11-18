package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ericx-x/oculus/internal/config"
)

func TestNew_DisabledUsesStderr(t *testing.T) {
	logger, closer, err := New(config.LoggingConfig{}, ".")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
	if closer != nil {
		t.Errorf("expected nil closer when logging is disabled, got %T", closer)
	}
}

func TestNew_InvalidLevel(t *testing.T) {
	_, _, err := New(config.LoggingConfig{Level: "verbose"}, "")
	if err == nil || !strings.Contains(err.Error(), "invalid logging level") {
		t.Fatalf("expected invalid level error, got %v", err)
	}
}

func TestNew_InvalidFormat(t *testing.T) {
	_, _, err := New(config.LoggingConfig{Format: "xml"}, "")
	if err == nil || !strings.Contains(err.Error(), "invalid logging format") {
		t.Fatalf("expected invalid format error, got %v", err)
	}
}

func TestNew_MissingPathWhenEnabled(t *testing.T) {
	_, _, err := New(config.LoggingConfig{Enabled: true}, "")
	if err == nil || !strings.Contains(err.Error(), "logging.path is required") {
		t.Fatalf("expected missing path error, got %v", err)
	}
}

func TestParseOptions_DefaultsAndNormalization(t *testing.T) {
	level, format, err := parseOptions(config.LoggingConfig{})
	if err != nil {
		t.Fatalf("parseOptions() failed: %v", err)
	}
	if level != slog.LevelInfo {
		t.Errorf("default level = %v, want INFO", level)
	}
	if format != "text" {
		t.Errorf("default format = %q, want text", format)
	}

	_, format, err = parseOptions(config.LoggingConfig{Format: " JSON "})
	if err != nil {
		t.Fatalf("parseOptions() with padded format failed: %v", err)
	}
	if format != "json" {
		t.Errorf("normalized format = %q, want json", format)
	}
}

func TestNewLogger_DefaultLevelAndTextFormat(t *testing.T) {
	level, format, err := parseOptions(config.LoggingConfig{})
	if err != nil {
		t.Fatalf("parseOptions() failed: %v", err)
	}

	var buf bytes.Buffer
	logger := newLogger(false, level, format, &buf)

	logger.Debug("filtered out", "event", "debug_event")
	logger.Info("visible", "event", "visible_event")

	out := buf.String()
	if strings.Contains(out, "debug_event") {
		t.Errorf("debug record was not filtered: %q", out)
	}
	for _, want := range []string{"level=INFO", "msg=visible", "event=visible_event"} {
		if !strings.Contains(out, want) {
			t.Errorf("text record missing %q: %q", want, out)
		}
	}
}

func TestNewLogger_IncludePID(t *testing.T) {
	tests := []struct {
		name    string
		include bool
		wantPID bool
	}{
		{name: "disabled", include: false, wantPID: false},
		{name: "enabled", include: true, wantPID: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, format, err := parseOptions(config.LoggingConfig{Format: "json"})
			if err != nil {
				t.Fatalf("parseOptions() failed: %v", err)
			}

			var buf bytes.Buffer
			logger := newLogger(tt.include, level, format, &buf)
			logger.Info("tick", "event", "tick_event")

			var record map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &record); err != nil {
				t.Fatalf("invalid JSON record: %v", err)
			}
			if record["event"] != "tick_event" {
				t.Errorf("event = %v, want tick_event", record["event"])
			}

			pid, ok := record["pid"].(float64)
			if tt.wantPID && (!ok || int(pid) != os.Getpid()) {
				t.Errorf("pid = %v, want %d", record["pid"], os.Getpid())
			}
			if !tt.wantPID && ok {
				t.Errorf("unexpected pid in record: %v", record["pid"])
			}
		})
	}
}

func TestNew_PathFailures(t *testing.T) {
	workDir := t.TempDir()

	dirPath := filepath.Join(workDir, "logs")
	if err := os.Mkdir(dirPath, 0o755); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if _, _, err := New(config.LoggingConfig{Enabled: true, Path: "logs"}, workDir); err == nil {
		t.Error("expected error when log path is a directory")
	}

	filePath := filepath.Join(workDir, "notadir")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}
	if _, _, err := New(config.LoggingConfig{Enabled: true, Path: "notadir/oculus.log"}, workDir); err == nil {
		t.Error("expected error when a parent path component is a file")
	}
}

func TestNew_AbsolutePathIgnoresWorkDir(t *testing.T) {
	workDir := t.TempDir()
	target := filepath.Join(t.TempDir(), "absolute.log")

	logger, closer, err := New(config.LoggingConfig{Enabled: true, Path: target}, workDir)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	logger.Info("absolute")
	if err := closer.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}

	if _, err := os.Stat(target); err != nil {
		t.Errorf("expected log file at absolute path %s: %v", target, err)
	}
	if _, err := os.Stat(filepath.Join(workDir, target)); !os.IsNotExist(err) {
		t.Errorf("unexpected log file created under workDir: %v", err)
	}
}

func TestNew_WritesRotatingFile(t *testing.T) {
	workDir := t.TempDir()
	cfg := config.LoggingConfig{
		Enabled: true,
		Path:    "logs/oculus.log",
		Level:   "info",
		Format:  "json",
		Rotation: config.RotationConfig{
			MaxSizeMB:  1,
			MaxBackups: 2,
			Compress:   true,
		},
	}

	logger, closer, err := New(cfg, workDir)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	if closer == nil {
		t.Fatal("expected non-nil closer when logging is enabled")
	}

	logger.Debug("filtered out", "event", "debug_event")
	logger.Info("monitor started", "event", "monitor_started", "rules", 2)

	if err := closer.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(workDir, "logs", "oculus.log"))
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 record at info level, got %d: %q", len(lines), data)
	}

	var record map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("invalid JSON record: %v", err)
	}

	if record["event"] != "monitor_started" {
		t.Errorf("event = %v, want monitor_started", record["event"])
	}
	if record["msg"] != "monitor started" {
		t.Errorf("msg = %v, want %q", record["msg"], "monitor started")
	}
}

func TestNew_Rotation(t *testing.T) {
	workDir := t.TempDir()
	cfg := config.LoggingConfig{
		Enabled: true,
		Path:    "logs/oculus.log",
		Rotation: config.RotationConfig{
			MaxSizeMB:  1,
			MaxBackups: 2,
		},
	}

	logger, closer, err := New(cfg, workDir)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	payload := strings.Repeat("x", 1024)
	for i := 0; i < 2200; i++ {
		logger.Info(payload)
	}
	if err := closer.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}

	backups, err := filepath.Glob(filepath.Join(workDir, "logs", "oculus-*.log"))
	if err != nil {
		t.Fatalf("failed to list backups: %v", err)
	}
	if len(backups) == 0 {
		t.Fatal("expected at least one rotated backup")
	}
	if len(backups) > cfg.Rotation.MaxBackups {
		t.Errorf("backup count = %d, want at most %d", len(backups), cfg.Rotation.MaxBackups)
	}
}

func TestNew_ConcurrentWrites(t *testing.T) {
	level, format, err := parseOptions(config.LoggingConfig{Format: "json"})
	if err != nil {
		t.Fatalf("parseOptions() failed: %v", err)
	}

	var buf bytes.Buffer
	logger := newLogger(false, level, format, &buf)

	const goroutines = 8
	const recordsPerGoroutine = 50

	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < recordsPerGoroutine; j++ {
				logger.Info("concurrent", "event", fmt.Sprintf("event-%d-%d", id, j))
			}
		}(i)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != goroutines*recordsPerGoroutine {
		t.Fatalf("record count = %d, want %d", len(lines), goroutines*recordsPerGoroutine)
	}

	seen := make(map[string]bool, len(lines))
	for _, line := range lines {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("invalid JSON record: %v", err)
		}
		event, ok := record["event"].(string)
		if !ok {
			t.Fatalf("missing event attribute in record: %s", line)
		}
		if seen[event] {
			t.Errorf("duplicate event %q", event)
		}
		seen[event] = true
	}
}
