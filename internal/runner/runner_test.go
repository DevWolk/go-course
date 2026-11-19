package runner_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/workspace"
)

const mainGo = "main.go"

func module(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	files["go.mod"] = workspace.GoMod()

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
		"main_test.go": `package main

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

	res, err := runner.Runner{}.Test(t.Context(), dir)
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

func TestTestWithoutTestsDoesNotPass(t *testing.T) {
	t.Parallel()

	dir := module(t, map[string]string{mainGo: "package main\n\nfunc main() {}\n"})

	res, err := runner.Runner{}.Test(t.Context(), dir)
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
		mainGo:         "package main\n\nfunc main() {}\n",
		"main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { Missing() }\n",
	})

	res, err := runner.Runner{}.Test(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if res.Passed || !strings.Contains(res.Output, "Missing") {
		t.Fatalf("result = %+v, want the build error in the output", res)
	}
}
