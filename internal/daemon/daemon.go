package daemon

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ericx-x/oculus/internal/config"
)

const (
	// DaemonChildEnv is the environment variable used to indicate the process is running as the decoupled daemon child.
	DaemonChildEnv = "OCULUS_DAEMON_CHILD"
)

// Daemon handles the background daemon lifecycle, PID management, and process decoupling.
type Daemon struct {
	config  config.DaemonConfig
	pidFile string
	workDir string
}

// NewDaemon initializes a new Daemon instance from DaemonConfig.
func NewDaemon(cfg config.DaemonConfig) *Daemon {
	pidFile := cfg.PIDFile
	if pidFile == "" {
		pidFile = "./.oculus.pid"
	}

	workDir := cfg.WorkDir
	if workDir == "" {
		workDir = "."
	}

	return &Daemon{
		config:  cfg,
		pidFile: pidFile,
		workDir: workDir,
	}
}

// PIDFile returns the configured PID file path.
func (d *Daemon) PIDFile() string {
	return d.pidFile
}

// WorkDir returns the configured working directory.
func (d *Daemon) WorkDir() string {
	return d.workDir
}

// IsRunning checks whether the daemon is actively running.
// If a stale PID file exists, it cleans it up and returns false.
func (d *Daemon) IsRunning() (bool, int, error) {
	pid, err := ReadPID(d.pidFile)
	if err != nil {
		if os.IsNotExist(err) {
			return false, 0, nil
		}
		// Invalid PID file content, remove it
		_ = RemovePID(d.pidFile)
		return false, 0, nil
	}

	if IsProcessRunning(pid) {
		return true, pid, nil
	}

	// Stale PID file: process no longer exists
	_ = RemovePID(d.pidFile)
	return false, 0, nil
}

// StartBackground spawns a detached background child process.
func (d *Daemon) StartBackground(execPath string, args []string) (int, error) {
	running, pid, err := d.IsRunning()
	if err != nil {
		return 0, err
	}
	if running {
		return pid, fmt.Errorf("daemon is already running (PID %d)", pid)
	}

	if execPath == "" {
		execPath, err = os.Executable()
		if err != nil {
			return 0, fmt.Errorf("failed to determine executable path: %w", err)
		}
	}

	absWorkDir, err := filepath.Abs(d.workDir)
	if err != nil {
		return 0, fmt.Errorf("failed to resolve work directory %s: %w", d.workDir, err)
	}

	// Prepare child process execution
	cmd := exec.Command(execPath, args...)
	cmd.Dir = absWorkDir
	cmd.Env = append(os.Environ(), DaemonChildEnv+"=1")
	setSysProcAttr(cmd)

	// Detach standard file descriptors
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("failed to start background daemon: %w", err)
	}

	childPID := cmd.Process.Pid
	if err := WritePID(d.pidFile, childPID); err != nil {
		_ = killProcess(childPID)
		return 0, fmt.Errorf("failed to write pid file: %w", err)
	}

	return childPID, nil
}

// RunForeground runs the monitoring process in the current process, manages signals, and handles PID file cleanup.
func (d *Daemon) RunForeground(ctx context.Context, runnerFunc func(ctx context.Context) error) error {
	running, pid, err := d.IsRunning()
	if err != nil {
		return err
	}
	if running {
		return fmt.Errorf("daemon is already running (PID %d)", pid)
	}

	// Write PID file for the running process
	if err := WritePID(d.pidFile, os.Getpid()); err != nil {
		return fmt.Errorf("failed to write pid file: %w", err)
	}
	defer RemovePID(d.pidFile)

	sigCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	return runnerFunc(sigCtx)
}

// Stop terminates the currently running daemon process gracefully (SIGTERM), and forcefully (SIGKILL) if timeout is exceeded.
func (d *Daemon) Stop() error {
	running, pid, err := d.IsRunning()
	if err != nil {
		return err
	}
	if !running {
		return fmt.Errorf("daemon is not running")
	}

	if err := terminateProcess(pid); err != nil {
		return fmt.Errorf("failed to send terminate signal to PID %d: %w", pid, err)
	}

	// Wait up to 5 seconds for process to exit
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if !IsProcessRunning(pid) {
			_ = RemovePID(d.pidFile)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Force kill if process hasn't exited
	_ = killProcess(pid)

	// Wait up to 2 seconds for forced kill
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !IsProcessRunning(pid) {
			_ = RemovePID(d.pidFile)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	_ = RemovePID(d.pidFile)
	if IsProcessRunning(pid) {
		return fmt.Errorf("failed to stop daemon process (PID %d)", pid)
	}

	return nil
}

// Status returns the current status and PID of the daemon.
func (d *Daemon) Status() (status string, pid int, err error) {
	running, pid, err := d.IsRunning()
	if err != nil {
		return "error", 0, err
	}
	if running {
		return "running", pid, nil
	}
	return "stopped", 0, nil
}

// Restart stops the daemon if running, then starts it again in the background.
func (d *Daemon) Restart(execPath string, args []string) (int, error) {
	running, _, err := d.IsRunning()
	if err != nil {
		return 0, err
	}
	if running {
		if err := d.Stop(); err != nil {
			return 0, fmt.Errorf("failed to stop daemon during restart: %w", err)
		}
	}

	return d.StartBackground(execPath, args)
}

// IsDaemonChild checks if the current execution is running as the decoupled daemon child.
func IsDaemonChild() bool {
	return os.Getenv(DaemonChildEnv) == "1"
}
