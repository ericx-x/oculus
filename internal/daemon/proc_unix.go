//go:build !windows

package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// setSysProcAttr configures session decoupling (setsid) on Unix platforms.
func setSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}

// terminateProcess sends SIGTERM to gracefully terminate a process.
func terminateProcess(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGTERM)
}

// killProcess sends SIGKILL to forcefully terminate a process.
func killProcess(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGKILL)
}

// isProcessAlive checks if a process exists using signal 0 and verifies it is not a zombie.
func isProcessAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	err = proc.Signal(syscall.Signal(0))
	if err != nil {
		// EPERM means process exists, but current user lacks permission to send signals
		return err == syscall.EPERM
	}

	// On Linux, verify if process has become a zombie waiting for parent wait
	statData, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err == nil {
		str := string(statData)
		if idx := strings.LastIndex(str, ")"); idx != -1 && len(str) > idx+2 {
			state := str[idx+2 : idx+3]
			if state == "Z" { // Zombie process has terminated
				return false
			}
		}
	}

	return true
}
