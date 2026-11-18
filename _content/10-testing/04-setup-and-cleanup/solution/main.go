package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Run reads config.txt from the directory named by $APP_HOME and writes a
// greeting to log. A line "name=Ada" in config.txt sets the name.
func Run(ctx context.Context, log io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	home := os.Getenv("APP_HOME")
	if home == "" {
		return errors.New("APP_HOME is not set")
	}

	data, err := os.ReadFile(filepath.Join(home, "config.txt"))
	if err != nil {
		return err
	}

	name := "world"

	for line := range strings.Lines(string(data)) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "name="); ok {
			name = v
		}
	}

	_, err = fmt.Fprintf(log, "hello, %s\n", name)

	return err
}

// setupApp prepares one test of Run:
//
//   - it creates a new temporary directory and points APP_HOME at it;
//   - it writes config to config.txt in that directory;
//   - it creates log.txt in that directory and returns it, open for writing.
//
// When the test ends, the log file is closed, the directory is removed and
// APP_HOME has its old value again.
func setupApp(t *testing.T, config string) *os.File {
	t.Helper()

	home := t.TempDir()
	t.Setenv("APP_HOME", home)

	if err := os.WriteFile(filepath.Join(home, "config.txt"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	log, err := os.Create(filepath.Join(home, "log.txt"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { log.Close() })

	return log
}

// main does by hand what setupApp does in a test.
func main() {
	home, err := os.MkdirTemp("", "app")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(home)

	if err := os.WriteFile(filepath.Join(home, "config.txt"), []byte("name=Gopher\n"), 0o600); err != nil {
		fmt.Println(err)
		return
	}

	os.Setenv("APP_HOME", home)

	if err := Run(context.Background(), os.Stdout); err != nil {
		fmt.Println(err)
	}
}
