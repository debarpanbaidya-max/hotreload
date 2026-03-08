//go:build windows

package builder

import "os/exec"

// setProcAttr sets process attributes for Windows.
// On Windows, we don't use process groups the same way as Unix.
func setProcAttr(cmd *exec.Cmd) {
	// No-op on Windows; process tree kill is handled in runner via taskkill
}
