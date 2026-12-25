package runner_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

const (
	mainGo    = "main.go"
	testGo    = "main_test.go"
	emptyMain = "package main\n\nfunc main() {}\n"
)

func module(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	files["go.mod"] = "module lesson\n\ngo " + course.GoLanguage() + "\n"

	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

func TestRunKeepsOutputInOrder(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: `package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("one")
	fmt.Fprintln(os.Stderr, "two")
	fmt.Println("three")
}
`})

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if !res.Passed || res.Output != "one\ntwo\nthree\n" {
		t.Fatalf("result = %+v", res)
	}
}

func TestRunReportsBuildErrors(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: "package main\n\nfunc main() { undefined() }\n"})

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || !res.BuildFailed || res.ExitCode == 0 || !strings.Contains(res.Output, "undefined") {
		t.Fatalf("result = %+v, want a failed build that names the error", res)
	}
}

func TestRunReportsAPackageOtherThanMainAsABuildFailure(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: "package lesson\n\nfunc main() {}\n"})

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || !res.BuildFailed || !strings.Contains(res.Output, "no main packages to build") {
		t.Fatalf("result = %+v, want a failed build that says there is no main package", res)
	}
}

func TestRunReportsTheProgramsExitStatus(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(3) }\n"})

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || res.BuildFailed || res.ExitCode != 3 {
		t.Fatalf("result = %+v, want exit status 3 from a program that built", res)
	}
}

func TestRunReportsAPanicAsStatus2(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: "package main\n\nfunc main() { panic(\"boom\") }\n"})

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if res.BuildFailed || res.ExitCode != 2 || !strings.Contains(res.Output, "panic: boom") {
		t.Fatalf("result = %+v, want exit status 2 and the panic message", res)
	}
}

func TestRunWorksInTheLessonDirectory(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{
		mainGo:     "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tb, _ := os.ReadFile(\"data.txt\")\n\tfmt.Print(string(b))\n}\n",
		"data.txt": "from the lesson\n",
	})

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if !res.Passed || res.Output != "from the lesson\n" {
		t.Fatalf("result = %+v, want the program to read data.txt from the lesson directory", res)
	}
}

func TestRunStopsAtTimeout(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: "package main\n\nfunc main() { for {} }\n"})

	start := time.Now()

	res, err := runner.Runner{Timeout: 5 * time.Second}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if !res.TimedOut || res.Passed {
		t.Fatalf("result = %+v, want a timeout", res)
	}

	if elapsed := time.Since(start); elapsed > 15*time.Second {
		t.Fatalf("run took %s after a 5s timeout; the program was not stopped", elapsed)
	}
}

func TestRunCapsOutput(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: `package main

import "strings"

func main() { println(strings.Repeat("x", 10000)) }
`})

	res, err := runner.Runner{MaxOutput: 100}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if !res.Truncated || len(res.Output) > 100 {
		t.Fatalf("output %d bytes, truncated %v", len(res.Output), res.Truncated)
	}
}

func TestTestReportsEachTest(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{
		mainGo: "package main\n\nfunc Add(a, b int) int { return a - b }\n\nfunc main() {}\n",
		testGo: `package main

import "testing"

func TestZero(t *testing.T) {
	if Add(0, 0) != 0 {
		t.Fatal("Add(0, 0) != 0")
	}
}

func TestSum(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add(2, 3) = %d, want 5", got)
	}
}
`,
	})

	res, err := runner.Runner{}.Test(t.Context(), dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || len(res.Tests) != 2 {
		t.Fatalf("result = %+v", res)
	}

	if res.Tests[0].Name != "TestZero" || !res.Tests[0].Passed {
		t.Fatalf("first test = %+v", res.Tests[0])
	}

	if res.Tests[1].Passed || !strings.Contains(res.Tests[1].Output, "Add(2, 3) = -1, want 5") {
		t.Fatalf("second test = %+v", res.Tests[1])
	}
}

// racyModule is a program whose test passes although two goroutines write the
// same variable without a lock.
func racyModule(t *testing.T) string {
	t.Helper()

	return module(t, map[string]string{
		mainGo: "package main\n\nfunc main() {}\n",
		testGo: `package main

import (
	"sync"
	"testing"
)

func TestRacy(t *testing.T) {
	var (
		wg sync.WaitGroup
		n  int
	)

	for range 2 {
		wg.Go(func() { n = 1 })
	}

	wg.Wait()

	if n != 1 {
		t.Fatal(n)
	}
}
`,
	})
}

func TestTestFindsADataRaceOnlyWithTheRaceDetector(t *testing.T) {
	t.Parallel()

	dir := racyModule(t)

	res, err := runner.Runner{}.Test(t.Context(), dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if !res.Passed {
		t.Fatalf("result = %+v, want a pass without the race detector", res)
	}

	res, err = runner.Runner{}.Test(t.Context(), dir, true)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || len(res.Tests) != 1 || !strings.Contains(res.Tests[0].Output, "DATA RACE") {
		t.Fatalf("result = %+v, want the test to fail with a data race", res)
	}
}

func TestTestRunsWithoutTheRaceDetectorWhereItIsMissing(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no shell for a go command without -race")
	}

	for name, message := range map[string]string{
		"no cgo":                "go: -race requires cgo; enable cgo by setting CGO_ENABLED=1",
		"unsupported platform":  "-race is not supported on linux/386",
		"no C compiler for cgo": "# runtime/cgo\ncgo: C compiler \"gcc\" not found: exec: \"gcc\": executable file not found in $PATH",
		"no C library headers":  "# runtime/cgo\n_cgo_export.c:3:10: fatal error: stdlib.h: No such file or directory",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			script := "#!/bin/sh\nfor a; do if [ \"$a\" = -race ]; then echo '" + message + "' >&2; exit 2; fi; done\nexec go \"$@\"\n"

			// A process that a parallel test starts while the script is open for
			// writing inherits it, and Linux does not run a file open for writing.
			goCmd := filepath.Join(t.TempDir(), "go")

			syscall.ForkLock.RLock()

			err := os.WriteFile(goCmd, []byte(script), 0o700) //nolint:gosec // G306: the test runs this script

			syscall.ForkLock.RUnlock()

			if err != nil {
				t.Fatal(err)
			}

			res, err := runner.Runner{Go: goCmd}.Test(t.Context(), racyModule(t), true)
			if err != nil {
				t.Fatal(err)
			}

			if !res.Passed || !strings.Contains(res.Output, "race detector is not available") {
				t.Fatalf("result = %+v, want a pass and a note that the race detector is missing", res)
			}
		})
	}
}

func TestTestWithoutTestsDoesNotPass(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: emptyMain})

	res, err := runner.Runner{}.Test(t.Context(), dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed {
		t.Fatalf("result = %+v, want no pass without tests", res)
	}
}

func TestTestReportsBuildErrors(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{
		mainGo: emptyMain,
		testGo: "package main\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { Missing() }\n",
	})

	res, err := runner.Runner{}.Test(t.Context(), dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || !strings.Contains(res.Output, "Missing") {
		t.Fatalf("result = %+v, want the build error in the output", res)
	}
}

func TestTestKeepsResultsWhenOutputIsCapped(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{
		mainGo: emptyMain,
		testGo: `package main

import (
	"fmt"
	"testing"
)

func TestNoisy(t *testing.T) {
	for i := range 2000 {
		fmt.Println("line", i)
	}
}

func TestQuiet(t *testing.T) {}
`,
	})

	res, err := runner.Runner{MaxOutput: 4096}.Test(t.Context(), dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if !res.Truncated || !res.Passed || len(res.Tests) != 2 {
		t.Fatalf("result: truncated %v, passed %v, %d tests; want truncated output and both tests passed", res.Truncated, res.Passed, len(res.Tests))
	}
}

func TestRunStopsWhatTheProgramLeftRunning(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("no sleep command")
	}

	dir := module(t, map[string]string{mainGo: `package main

import (
	"os"
	"os/exec"
)

func main() {
	c := exec.Command("sleep", "60")
	c.Stdout = os.Stdout
	if err := c.Start(); err != nil {
		panic(err)
	}
}
`})

	start := time.Now()

	res, err := runner.Runner{Timeout: 20 * time.Second}.Run(t.Context(), dir)
	if err != nil {
		t.Fatalf("Run error = %v, want a finished run", err)
	}

	if res.ExitCode != 0 || res.TimedOut || !strings.Contains(res.Output, "kept running") {
		t.Fatalf("result = %+v, want exit 0 and a note about the stopped process", res)
	}

	if elapsed := time.Since(start); elapsed > 15*time.Second {
		t.Fatalf("Run took %s, want it to end soon after the program", elapsed)
	}
}

func TestRunIgnoresTheUsersGoEnv(t *testing.T) {
	dir := module(t, map[string]string{mainGo: emptyMain})

	env := filepath.Join(t.TempDir(), "goenv")
	if err := os.WriteFile(env, []byte("GOFLAGS=-race\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GOENV", env)

	res, err := runner.Runner{}.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if !res.Passed {
		t.Fatalf("result = %+v, want the build to ignore GOFLAGS from the go env file", res)
	}
}
