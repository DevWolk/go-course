//go:build unix

package runner

import (
	"os/exec"
	"syscall"
	"time"
)

// configure starts the command in its own process group, so that a timeout
// also stops the program the go command built and anything it started. The
// returned stop ends what is left of that group once the command has ended:
// processes the program started and did not wait for.
func configure(cmd *exec.Cmd) (stop func()) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second

	return func() {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // ESRCH when nothing is left
		}
	}
}
