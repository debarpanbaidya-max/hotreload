//go:build !windows

package builder

import (
	"os/exec"
	"syscall"
)

// setProcAttr sets process attributes for Unix.
// We set a new process group so we can kill the entire group.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
