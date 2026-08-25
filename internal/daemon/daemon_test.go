package daemon

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/ericx-x/oculus/internal/config"
)

func TestReadAndWritePID(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "nested", "sub", "test.pid")

	testPID := 12345
	if err := WritePID(pidFile, testPID); err != nil {
		t.Fatalf("WritePID failed: %v", err)
	}

	readPID, err := ReadPID(pidFile)
	if err != nil {
		t.Fatalf("ReadPID failed: %v", err)
	}

	if readPID != testPID {
		t.Errorf("ReadPID() = %d; want %d", readPID, testPID)
	}
}

func TestReadPID_Errors(t *testing.T) {
	tmpDir := t.TempDir()

	// Non-existent file
	if _, err := ReadPID(filepath.Join(tmpDir, "nonexistent.pid")); err == nil {
		t.Errorf("expected error reading non-existent PID file")
	}

	// Empty file
	emptyFile := filepath.Join(tmpDir, "empty.pid")
	if err := os.WriteFile(emptyFile, []byte("  \n"), 0644); err != nil {
		t.Fatalf("failed to create empty file: %v", err)
	}
	if _, err := ReadPID(emptyFile); err == nil {
		t.Errorf("expected error reading empty PID file")
	}

	// Invalid format
	invalidFile := filepath.Join(tmpDir, "invalid.pid")
	if err := os.WriteFile(invalidFile, []byte("abc\n"), 0644); err != nil {
		t.Fatalf("failed to create invalid file: %v", err)
	}
	if _, err := ReadPID(invalidFile); err == nil {
		t.Errorf("expected error reading invalid PID file")
	}

	// Non-positive PID
	zeroFile := filepath.Join(tmpDir, "zero.pid")
	if err := os.WriteFile(zeroFile, []byte("0\n"), 0644); err != nil {
		t.Fatalf("failed to create zero PID file: %v", err)
	}
	if _, err := ReadPID(zeroFile); err == nil {
		t.Errorf("expected error reading zero PID file")
	}
}

func TestRemovePID(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "test.pid")

	// Non-existent file remove should not fail
	if err := RemovePID(pidFile); err != nil {
		t.Errorf("RemovePID on non-existent file returned error: %v", err)
	}

	// Create and remove
	if err := os.WriteFile(pidFile, []byte("123"), 0644); err != nil {
		t.Fatalf("failed to write pid file: %v", err)
	}
	if err := RemovePID(pidFile); err != nil {
		t.Errorf("RemovePID failed: %v", err)
	}
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Errorf("expected pid file to be deleted")
	}
}

func TestIsProcessRunning(t *testing.T) {
	// Current process should be running
	if !IsProcessRunning(os.Getpid()) {
		t.Errorf("expected current process PID %d to be running", os.Getpid())
	}

	// Invalid / zero PID
	if IsProcessRunning(0) {
		t.Errorf("expected PID 0 to not be running")
	}
	if IsProcessRunning(-1) {
		t.Errorf("expected PID -1 to not be running")
	}

	// Very large unlikely PID
	if IsProcessRunning(99999999) {
		t.Errorf("expected PID 99999999 to not be running")
	}
}

func TestDaemon_StatusAndStalePID(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "oculus.pid")

	d := NewDaemon(config.DaemonConfig{
		Enabled: true,
		PIDFile: pidFile,
		WorkDir: tmpDir,
	})

	if d.PIDFile() != pidFile {
		t.Errorf("d.PIDFile() = %q; want %q", d.PIDFile(), pidFile)
	}
	if d.WorkDir() != tmpDir {
		t.Errorf("d.WorkDir() = %q; want %q", d.WorkDir(), tmpDir)
	}

	// Initially stopped
	status, pid, err := d.Status()
	if err != nil {
		t.Fatalf("d.Status() failed: %v", err)
	}
	if status != "stopped" || pid != 0 {
		t.Errorf("Status() = (%q, %d); want ('stopped', 0)", status, pid)
	}

	// Write stale PID
	if err := WritePID(pidFile, 99999999); err != nil {
		t.Fatalf("failed to write stale PID: %v", err)
	}

	// Calling IsRunning should detect stale PID, clean it up, and return false
	running, p, err := d.IsRunning()
	if err != nil {
		t.Fatalf("d.IsRunning() failed: %v", err)
	}
	if running || p != 0 {
		t.Errorf("IsRunning() with stale PID = (%v, %d); want (false, 0)", running, p)
	}

	// Verify stale PID file was deleted
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Errorf("expected stale PID file to be deleted")
	}
}

func TestDaemon_RunForeground(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "oculus.pid")

	d := NewDaemon(config.DaemonConfig{
		Enabled: true,
		PIDFile: pidFile,
		WorkDir: tmpDir,
	})

	executed := false
	err := d.RunForeground(context.Background(), func(ctx context.Context) error {
		executed = true

		// While running, PID file must exist and contain our PID
		p, err := ReadPID(pidFile)
		if err != nil {
			t.Errorf("failed to read pid file during run: %v", err)
		}
		if p != os.Getpid() {
			t.Errorf("pid file contains %d; want current PID %d", p, os.Getpid())
		}

		// Double-run check should fail
		running, _, _ := d.IsRunning()
		if !running {
			t.Errorf("expected daemon to report running during foreground execution")
		}

		return nil
	})

	if err != nil {
		t.Fatalf("RunForeground failed: %v", err)
	}
	if !executed {
		t.Errorf("expected runnerFunc to be executed")
	}

	// After foreground run completes, PID file must be cleaned up
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Errorf("expected PID file to be removed after RunForeground")
	}
}

func TestDaemon_Stop_NotRunning(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "oculus.pid")

	d := NewDaemon(config.DaemonConfig{
		Enabled: true,
		PIDFile: pidFile,
		WorkDir: tmpDir,
	})

	if err := d.Stop(); err == nil {
		t.Errorf("expected error when stopping a non-running daemon, got nil")
	}
}

func TestDaemon_StartBackgroundAndStop(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "oculus.pid")

	d := NewDaemon(config.DaemonConfig{
		Enabled: true,
		PIDFile: pidFile,
		WorkDir: tmpDir,
	})

	// Use test helper process to simulate background daemon
	childPID, err := d.StartBackground(os.Args[0], []string{"-test.run=TestHelperDaemonProcess"})
	if err != nil {
		t.Fatalf("StartBackground failed: %v", err)
	}

	if childPID <= 0 {
		t.Fatalf("invalid child PID %d", childPID)
	}

	// Verify running
	running, pid, err := d.IsRunning()
	if err != nil {
		t.Fatalf("IsRunning() failed: %v", err)
	}
	if !running || pid != childPID {
		t.Errorf("IsRunning() = (%v, %d); want (true, %d)", running, pid, childPID)
	}

	// Double start should fail
	if _, err := d.StartBackground(os.Args[0], []string{"-test.run=TestHelperDaemonProcess"}); err == nil {
		t.Errorf("expected double start to fail, got nil")
	}

	// Stop daemon
	if err := d.Stop(); err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}

	// Verify stopped
	running, _, _ = d.IsRunning()
	if running {
		t.Errorf("expected daemon to be stopped after Stop()")
	}
}

func TestDaemon_Restart(t *testing.T) {
	tmpDir := t.TempDir()
	pidFile := filepath.Join(tmpDir, "oculus.pid")

	d := NewDaemon(config.DaemonConfig{
		Enabled: true,
		PIDFile: pidFile,
		WorkDir: tmpDir,
	})

	// Start daemon
	firstPID, err := d.StartBackground(os.Args[0], []string{"-test.run=TestHelperDaemonProcess"})
	if err != nil {
		t.Fatalf("StartBackground failed: %v", err)
	}

	// Restart daemon
	newPID, err := d.Restart(os.Args[0], []string{"-test.run=TestHelperDaemonProcess"})
	if err != nil {
		t.Fatalf("Restart failed: %v", err)
	}

	if newPID == firstPID {
		t.Errorf("expected new PID after restart, got same PID %d", newPID)
	}

	// Stop daemon
	if err := d.Stop(); err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}
}

func TestIsDaemonChild(t *testing.T) {
	// Not in child mode initially
	orig := os.Getenv(DaemonChildEnv)
	defer os.Setenv(DaemonChildEnv, orig)

	_ = os.Unsetenv(DaemonChildEnv)
	if IsDaemonChild() {
		t.Errorf("expected IsDaemonChild() to be false when env is unset")
	}

	_ = os.Setenv(DaemonChildEnv, "1")
	if !IsDaemonChild() {
		t.Errorf("expected IsDaemonChild() to be true when env is '1'")
	}
}

// TestHelperDaemonProcess is a helper process used by TestDaemon_StartBackgroundAndStop.
func TestHelperDaemonProcess(t *testing.T) {
	if os.Getenv(DaemonChildEnv) != "1" {
		return
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigCh:
		os.Exit(0)
	case <-time.After(10 * time.Second):
		os.Exit(0)
	}
}

