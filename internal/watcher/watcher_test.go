package watcher

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ericx-x/oculus/internal/config"
)

func TestNewWatcherAndClose(t *testing.T) {
	w, err := NewWatcher()
	if err != nil {
		t.Fatalf("NewWatcher failed: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestIsExplicitFile(t *testing.T) {
	files := []string{"Dockerfile", "sub/file.txt", "./README.md"}

	tests := []struct {
		input string
		want  bool
	}{
		{"Dockerfile", true},
		{"./Dockerfile", true},
		{"sub/file.txt", true},
		{"./sub/file.txt", true},
		{"README.md", true},
		{"other.go", false},
	}

	for _, tt := range tests {
		got := isExplicitFile(tt.input, files)
		if got != tt.want {
			t.Errorf("isExplicitFile(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestWatcher_Start(t *testing.T) {
	tmpDir := t.TempDir()
	watchSubDir := filepath.Join(tmpDir, "watched")
	if err := os.MkdirAll(watchSubDir, 0755); err != nil {
		t.Fatalf("failed to create watched sub dir: %v", err)
	}

	ignoreSubDir := filepath.Join(tmpDir, "ignored")
	if err := os.MkdirAll(ignoreSubDir, 0755); err != nil {
		t.Fatalf("failed to create ignored sub dir: %v", err)
	}

	watchFile := filepath.Join(tmpDir, "special.txt")
	if err := os.WriteFile(watchFile, []byte("init"), 0644); err != nil {
		t.Fatalf("failed to create watch file: %v", err)
	}

	conf := &config.Config{
		ToScan: config.ScanConfig{
			Directories: []string{watchSubDir},
			Files:       []string{watchFile},
			Ignore: []string{
				"**/ignored/**",
				"**/*.tmp",
				"**/.git/**",
			},
		},
		Extensions: []string{".go"},
		Command:    []string{"echo", "reaction"},
	}

	w, err := NewWatcher()
	if err != nil {
		t.Fatalf("NewWatcher failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)

	if err := w.Start(conf, ctx, &wg); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Trigger file write on watched file
	time.Sleep(50 * time.Millisecond)
	if err := os.WriteFile(watchFile, []byte("updated"), 0644); err != nil {
		t.Fatalf("failed to write watch file: %v", err)
	}

	// Create a .go file in watched dir
	goFile := filepath.Join(watchSubDir, "main.go")
	if err := os.WriteFile(goFile, []byte("package main"), 0644); err != nil {
		t.Fatalf("failed to write go file: %v", err)
	}

	// Write to an ignored file in watched dir (should be safely ignored)
	tmpIgnoredFile := filepath.Join(watchSubDir, "cache.tmp")
	if err := os.WriteFile(tmpIgnoredFile, []byte("temp"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	// Create a new sub-directory in watched dir
	nestedDir := filepath.Join(watchSubDir, "nested")
	if err := os.MkdirAll(nestedDir, 0755); err != nil {
		t.Fatalf("failed to create nested dir: %v", err)
	}

	// Create a new ignored directory in watched dir
	gitDir := filepath.Join(watchSubDir, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatalf("failed to create git dir: %v", err)
	}

	// Cancel context to stop watcher
	cancel()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Succeeded cleanly
	case <-time.After(2 * time.Second):
		t.Fatal("Watcher did not stop within timeout after context cancellation")
	}
}

