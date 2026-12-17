//go:build windows

package update

import (
	"os/exec"
	"syscall"
)

// detach starts the process without attaching it to the caller's console.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008} }
