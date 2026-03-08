//go:build windows

package runner

import (
	"log/slog"
	"os/exec"
	"strconv"
)

// setProcAttr is a no-op on Windows.
func setProcAttr(cmd *exec.Cmd) {}

// killProcess terminates a process and its children on Windows.
// We use taskkill /F /T /PID to forcefully kill the whole tree.
func killProcess(cmd *exec.Cmd, logger *slog.Logger) {
	if cmd.Process == nil {
		return
	}

	pid := cmd.Process.Pid

	// First attempt graceful kill via taskkill (no /F)
	graceful := exec.Command("taskkill", "/T", "/PID", strconv.Itoa(pid))
	if err := graceful.Run(); err != nil {
		logger.Debug("graceful taskkill failed, forcing", "pid", pid, "error", err)
	}

	// Force kill the whole process tree
	force := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid))
	if err := force.Run(); err != nil {
		logger.Debug("forced taskkill result", "pid", pid, "error", err)
	}
}
