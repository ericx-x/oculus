package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ReadPID reads and parses the process ID from the specified PID file.
func ReadPID(pidFile string) (int, error) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, err
	}

	content := strings.TrimSpace(string(data))
	if content == "" {
		return 0, fmt.Errorf("pid file %s is empty", pidFile)
	}

	pid, err := strconv.Atoi(content)
	if err != nil {
		return 0, fmt.Errorf("invalid pid format in %s: %w", pidFile, err)
	}

	if pid <= 0 {
		return 0, fmt.Errorf("invalid non-positive pid %d in %s", pid, pidFile)
	}

	return pid, nil
}

// WritePID writes the given process ID into the specified PID file.
// It ensures that the parent directory exists before writing.
func WritePID(pidFile string, pid int) error {
	dir := filepath.Dir(pidFile)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory for pid file %s: %w", pidFile, err)
		}
	}

	data := []byte(strconv.Itoa(pid) + "\n")
	if err := os.WriteFile(pidFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write pid file %s: %w", pidFile, err)
	}

	return nil
}

// RemovePID deletes the specified PID file if it exists.
func RemovePID(pidFile string) error {
	if _, err := os.Stat(pidFile); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.Remove(pidFile)
}

// IsProcessRunning checks whether a process with the given PID is currently active.
func IsProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	return isProcessAlive(pid)
}
