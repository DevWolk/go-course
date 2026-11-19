package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// newDevice creates a folder with GARMIN/Settings/Settings.fit and an empty
// GARMIN/NewFiles, and opens it.
func newDevice(t *testing.T) (*Dir, string) {
	t.Helper()

	root := t.TempDir()
	mkdir(t, filepath.Join(root, "GARMIN", "Settings"))
	mkdir(t, filepath.Join(root, "GARMIN", "NewFiles"))
	write(t, filepath.Join(root, "GARMIN", "Settings", "Settings.fit"), "settings")

	d, err := OpenDir(root)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = d.Close() })

	return d, root
}

func mkdir(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, path, data string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// names lists the entries of dir.
func names(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}

	return out
}

func TestResolve(t *testing.T) {
	d, _ := newDevice(t)

	tests := []struct {
		path    string
		create  bool
		want    string
		wantErr error
	}{
		{path: "GARMIN/Settings/Settings.fit", want: filepath.Join("GARMIN", "Settings", "Settings.fit")},
		{path: "garmin/settings/SETTINGS.FIT", want: filepath.Join("GARMIN", "Settings", "Settings.fit")},
		{path: `Garmin\Settings\settings.fit`, want: filepath.Join("GARMIN", "Settings", "Settings.fit")},
		{path: "/GARMIN//Settings/", want: filepath.Join("GARMIN", "Settings")},
		{path: "", want: "."},
		{path: "garmin/newfiles/New.FIT", create: true, want: filepath.Join("GARMIN", "NewFiles", "New.FIT")},
		{path: "garmin/newfiles/New.FIT", wantErr: ErrNotFound},
		{path: "GARMIN/Music/song.mp3", create: true, wantErr: ErrNotFound},
		{path: "GARMIN/Settings/Settings.fit/x", wantErr: ErrNotFound},
		{path: "GARMIN/../GARMIN/Settings", wantErr: ErrInvalidPath},
		{path: "../outside", create: true, wantErr: ErrInvalidPath},
		{path: "GARMIN/./Settings", wantErr: ErrInvalidPath},
	}

	for _, tt := range tests {
		name := fmt.Sprintf("%q create=%v", tt.path, tt.create)
		t.Run(name, func(t *testing.T) {
			got, err := d.resolve(tt.path, tt.create)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("resolve(%q, %v) = %q, %v; want an error matching %v", tt.path, tt.create, got, err, tt.wantErr)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Fatalf("resolve(%q, %v) = %q, %v; want %q", tt.path, tt.create, got, err, tt.want)
			}
		})
	}
}

func TestResolvePrefersExactName(t *testing.T) {
	d, root := newDevice(t)
	write(t, filepath.Join(root, "GARMIN", "NewFiles", "a.fit"), "lower")
	write(t, filepath.Join(root, "GARMIN", "NewFiles", "A.FIT"), "upper")

	if names := names(t, filepath.Join(root, "GARMIN", "NewFiles")); len(names) != 2 {
		t.Skip("this file system ignores case, so it cannot hold a.fit and A.FIT side by side")
	}

	for _, name := range []string{"a.fit", "A.FIT"} {
		got, err := d.resolve("GARMIN/NewFiles/"+name, false)
		if want := filepath.Join("GARMIN", "NewFiles", name); err != nil || got != want {
			t.Errorf("resolve(%q) = %q, %v; want %q: an exact match wins over a match that ignores case", name, got, err, want)
		}
	}
}

func TestReplaceWritesAndReplaces(t *testing.T) {
	d, root := newDevice(t)

	if err := d.Replace("garmin/NEWFILES/Change.FIT", []byte("one")); err != nil {
		t.Fatalf("Replace of a new file: %v", err)
	}

	if err := d.Replace("GARMIN/NewFiles/change.fit", []byte("two")); err != nil {
		t.Fatalf("Replace of an existing file: %v", err)
	}

	if got := names(t, filepath.Join(root, "GARMIN", "NewFiles")); !slices.Equal(got, []string{"Change.FIT"}) {
		t.Fatalf("GARMIN/NewFiles holds %q; want only Change.FIT. Remove the temporary file, "+
			"and replace the existing entry under its on-disk name.", got)
	}

	data, err := d.Read("GARMIN/NewFiles/CHANGE.FIT")
	if err != nil || string(data) != "two" {
		t.Fatalf("Read after Replace = %q, %v; want \"two\"", data, err)
	}
}

func TestReplaceSwapsInANewFile(t *testing.T) {
	d, root := newDevice(t)
	path := filepath.Join(root, "GARMIN", "Settings", "Settings.fit")

	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := d.Replace("GARMIN/Settings/Settings.fit", []byte("new settings")); err != nil {
		t.Fatalf("Replace: %v", err)
	}

	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if os.SameFile(before, after) {
		t.Error("Replace rewrote the existing file in place, so a crash or a full disk halfway through " +
			"would leave it damaged. Write a temporary file in the same folder and rename it over the old one.")
	}

	if got := names(t, filepath.Join(root, "GARMIN", "Settings")); !slices.Equal(got, []string{"Settings.fit"}) {
		t.Errorf("GARMIN/Settings holds %q after Replace; want only Settings.fit", got)
	}
}

func TestReplaceFailureLeavesNoTemporaryFile(t *testing.T) {
	d, root := newDevice(t)
	// A folder that is not empty cannot be replaced by a file.
	mkdir(t, filepath.Join(root, "GARMIN", "NewFiles", "busy"))
	write(t, filepath.Join(root, "GARMIN", "NewFiles", "busy", "x"), "x")

	if err := d.Replace("GARMIN/NewFiles/busy", []byte("data")); err == nil {
		t.Fatal("Replace over a folder that is not empty succeeded; want an error")
	}

	if got := names(t, filepath.Join(root, "GARMIN", "NewFiles")); !slices.Equal(got, []string{"busy"}) {
		t.Errorf("after the failed Replace GARMIN/NewFiles holds %q; want only busy. "+
			"Remove the temporary file when a step fails.", got)
	}
}

func TestStaysInsideFolder(t *testing.T) {
	d, root := newDevice(t)

	outside := filepath.Join(t.TempDir(), "outside.txt")
	write(t, outside, "secret")

	if err := os.Symlink(outside, filepath.Join(root, "GARMIN", "link")); err != nil {
		t.Skip("cannot create symbolic links here:", err)
	}

	if data, err := d.Read("GARMIN/link"); err == nil {
		t.Errorf("Read through a symbolic link to %s returned %q; want an error", outside, data)
	}

	_ = d.Replace("GARMIN/link", []byte("changed"))

	if data, err := os.ReadFile(outside); err != nil || string(data) != "secret" {
		t.Errorf("the file outside the folder now holds %q, %v; want it unchanged", data, err)
	}
}
