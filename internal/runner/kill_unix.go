//go:build !windows

package runner

import (
	"log/slog"
	"os/exec"
	"syscall"
	"time"
)

// setProcAttr sets process group on Unix so we can kill the whole group.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killProcess sends SIGTERM to the process group, waits, then SIGKILLs.
func killProcess(cmd *exec.Cmd, logger *slog.Logger) {
	if cmd.Process == nil {
		return
	}

	pid := cmd.Process.Pid

	// Try to kill the process group (negative PID = group)
	pgid, err := syscall.Getpgid(pid)
	if err != nil {
		logger.Debug("getpgid failed, killing process directly", "pid", pid, "error", err)
		_ = cmd.Process.Signal(syscall.SIGTERM)
		time.Sleep(gracefulShutdownTimeout)
		_ = cmd.Process.Kill()
		return
	}

	// Send SIGTERM to the entire process group
	if err := syscall.Kill(-pgid, syscall.SIGTERM); err != nil {
		logger.Debug("SIGTERM to group failed", "pgid", pgid, "error", err)
		_ = cmd.Process.Signal(syscall.SIGTERM)
	}

	// Wait for graceful shutdown
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = cmd.Process.Wait()
	}()

	select {
	case <-done:
		return
	case <-time.After(gracefulShutdownTimeout):
	}

	// Force kill
	logger.Debug("process did not exit after SIGTERM, sending SIGKILL", "pgid", pgid)
	if err := syscall.Kill(-pgid, syscall.SIGKILL); err != nil {
		_ = os.Kill(pid) //nolint:staticcheck — fallback
		_ = cmd.Process.Kill()
	}
}


