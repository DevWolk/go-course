//go:build integration

package main

import (
	"os"
	"os/exec"
	"testing"
)

// TestProgram builds and runs the whole program. Only
// go test -tags integration compiles this file.
func TestProgram(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "run", ".")
	cmd.Env = append(os.Environ(), "TZ=UTC") // TestMain changes this process only

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run . failed: %v", err)
	}

	golden(t, "report", string(out), false)
}
