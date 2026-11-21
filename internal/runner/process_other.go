//go:build !unix

package runner

import (
	"os/exec"
	"time"
)

// configure bounds how long a cancelled run may keep its output pipes open.
// Without process groups, cancelling go test stops only the go command; the
// test binary stops itself at the -timeout Test passes.
func configure(cmd *exec.Cmd) (stop func()) {
	cmd.WaitDelay = 2 * time.Second

	return func() {}
}
