//go:build !unix

package runner

import (
	"os/exec"
	"time"
)

// configure bounds how long a cancelled run may keep its output pipes open.
// Without process groups, a program started by go run may outlive the kill.
func configure(cmd *exec.Cmd) {
	cmd.WaitDelay = 2 * time.Second
}
