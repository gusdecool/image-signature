//go:build !windows

package update

import (
	"os/exec"
	"syscall"
)

// detach starts the process in a separate session.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
