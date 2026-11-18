package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// TestSetupAppUndoesItsChanges runs setupApp in a subtest and checks, after
// the subtest has ended, that everything it changed has been undone.
func TestSetupAppUndoesItsChanges(t *testing.T) {
	const before = "the value before the test"

	t.Setenv("APP_HOME", before)

	var (
		log  *os.File
		home string
	)

	ok := t.Run("setupApp", func(t *testing.T) {
		log = setupApp(t, "name=Ada\n")
		home = os.Getenv("APP_HOME")

		if log == nil {
			t.Fatal("setupApp returned nil; it should return the open log file")
		}

		if home == before || home == "" {
			t.Fatalf("APP_HOME = %q; setupApp should point it at the new directory with t.Setenv", home)
		}

		config, err := os.ReadFile(filepath.Join(home, "config.txt"))
		if err != nil {
			t.Fatalf("cannot read config.txt in APP_HOME: %v", err)
		}

		if string(config) != "name=Ada\n" {
			t.Errorf("config.txt holds %q, want %q", config, "name=Ada\n")
		}

		if dir := filepath.Dir(log.Name()); dir != home || filepath.Base(log.Name()) != "log.txt" {
			t.Errorf("the log file is %s, want log.txt in APP_HOME (%s)", log.Name(), home)
		}

		if _, err := log.WriteString("test\n"); err != nil {
			t.Errorf("cannot write to the log file: %v. Create it with os.Create.", err)
		}
	})
	if !ok {
		return
	}

	if got := os.Getenv("APP_HOME"); got != before {
		t.Errorf("after the test, APP_HOME = %q, want %q. Set it with t.Setenv, which restores the old value.", got, before)
	}

	if _, err := os.Stat(home); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("after the test, the directory %s is still there. Create it with t.TempDir, which removes it.", home)
	}

	if _, err := log.WriteString("after\n"); !errors.Is(err, os.ErrClosed) {
		t.Errorf("after the test, the log file is still open. Close it in a function that you register with t.Cleanup.")
	}
}

// TestSetupAppUsesNewDirectories checks that two tests do not share a
// directory.
func TestSetupAppUsesNewDirectories(t *testing.T) {
	var homes []string

	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			if setupApp(t, "") == nil {
				t.Fatal("setupApp returned nil; it should return the open log file")
			}

			homes = append(homes, os.Getenv("APP_HOME"))
		})
	}

	if len(homes) == 2 && homes[0] == homes[1] {
		t.Errorf("two tests got the same directory %s; each call to setupApp should create a new one with t.TempDir", homes[0])
	}
}
