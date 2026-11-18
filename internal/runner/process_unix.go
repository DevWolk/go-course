//go:build unix

package runner

import (
	"os/exec"
	"syscall"
	"time"
)

// configure starts the go command in its own process group so a timeout also
// stops the program it built.
func configure(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
}
