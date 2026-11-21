package main

import (
	"bytes"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DevWolk/go-course/internal/content"
)

func TestFingerprintChangesWithTheLearnersFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	l := &content.Lesson{Files: []content.File{
		{Name: "main.go", Editable: true},
		{Name: "main_test.go"},
	}}

	missing := fingerprint(dir, l)
	if !strings.Contains(missing, "main.go:missing") {
		t.Fatalf("fingerprint = %q, want a missing file noted", missing)
	}

	name := filepath.Join(dir, "main.go")
	if err := os.WriteFile(name, []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	first := fingerprint(dir, l)
	if first == missing {
		t.Fatal("creating main.go did not change the fingerprint")
	}

	later := time.Now().Add(time.Second)
	if err := os.Chtimes(name, later, later); err != nil {
		t.Fatal(err)
	}

	if fingerprint(dir, l) == first {
		t.Fatal("saving main.go did not change the fingerprint")
	}

	if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(fingerprint(dir, l), "main_test.go") {
		t.Fatal("read-only files must not trigger a rerun")
	}
}

const wsFlag = "-workspace"

func TestCommandsFromTheTerminal(t *testing.T) {
	t.Parallel()

	ws := t.TempDir()

	var out, errOut bytes.Buffer

	if code := run([]string{wsFlag, ws, "list"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "basics/packages") {
		t.Fatalf("list: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := run([]string{wsFlag, ws, "run", "basics/packages"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "My favorite number is") {
		t.Fatalf("run: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := run([]string{wsFlag, ws, "check", "flowcontrol/exercise-loops-and-functions"}, &out, &errOut); code != 1 || !strings.Contains(out.String(), "Sqrt(2) = 0, want within") {
		t.Fatalf("check the starting code: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := run([]string{wsFlag, ws, "run", "interfaces/type-assertions"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "exit status 2, as this lesson expects") {
		t.Fatalf("run an example that panics on purpose: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := run([]string{wsFlag, ws, "run", "basics/exported-names"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "does not build, as this lesson expects") {
		t.Fatalf("run an example that does not build on purpose: %d %s %s", code, out.String(), errOut.String())
	}

	errOut.Reset()

	if code := run([]string{wsFlag, ws, "check", "basics/packages"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "not an exercise") {
		t.Fatalf("check an example: %d %s", code, errOut.String())
	}

	if code := run([]string{wsFlag, ws, "nonsense"}, &out, &errOut); code != 2 {
		t.Fatalf("unknown command: %d, want 2", code)
	}
}

func TestCourseURL(t *testing.T) {
	t.Parallel()

	for addr, want := range map[string]string{
		"127.0.0.1:3999": "http://127.0.0.1:3999/",
		"127.0.0.2:4000": "http://127.0.0.2:4000/",
		"[::1]:3999":     "http://[::1]:3999/",
		"0.0.0.0:3999":   "http://127.0.0.1:3999/",
		"127.0.0.1:80":   "http://127.0.0.1/",
	} {
		ap, err := netip.ParseAddrPort(addr)
		if err != nil {
			t.Fatal(err)
		}

		if got := courseURL(net.TCPAddrFromAddrPort(ap)); got != want {
			t.Errorf("courseURL(%s) = %s, want %s", addr, got, want)
		}
	}
}
