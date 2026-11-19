package main

import (
	"fmt"
	"slices"
	"strings"
)

// module is the module path of the project the rules guard.
const module = "example.com/watchctl"

// featureEdges declares the only imports allowed from one feature's core to
// another feature. A new edge needs a review here.
var featureEdges = map[string][]string{
	"connect":  {"apps"},
	"workouts": {"connect"},
}

// approvedLibraries lists, per importing package, the third-party packages
// that were reviewed for it.
var approvedLibraries = map[string][]string{
	module + "/internal/ship/usb": {"github.com/google/gousb"},
}

// within reports whether path is prefix or a package below it.
func within(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// feature returns the feature that path belongs to, such as "apps" for
// example.com/watchctl/internal/containers/apps/ui/http, or "".
func feature(path string) string {
	rest, ok := strings.CutPrefix(path, module+"/internal/containers/")
	if !ok {
		return ""
	}

	name, _, _ := strings.Cut(rest, "/")

	return name
}

// featureUI reports whether path is a UI adapter of a feature, below its ui
// directory.
func featureUI(path string) bool {
	f := feature(path)
	return f != "" && within(path, module+"/internal/containers/"+f+"/ui")
}

// infrastructure reports whether path is shared infrastructure.
func infrastructure(path string) bool {
	return within(path, module+"/internal/ship")
}

// thirdParty reports whether path belongs to another module that is not
// the standard library: its first element contains a dot.
func thirdParty(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return strings.Contains(first, ".") && !within(path, module)
}

// Imports returns the import paths of a Go source file, in source order.
func Imports(src string) ([]string, error) {
	// TODO: parse src with go/parser in ImportsOnly mode, then unquote the
	// Path of each import spec with strconv.Unquote.
	return nil, fmt.Errorf("Imports is not written yet")
}

// Violation returns why package from may not import package to, or "" when
// the import is allowed. The rules, checked in this order:
//
//  1. Only packages within module/cmd and module/internal/app may import
//     module/internal/app or a package below it.
//  2. Infrastructure may not import a feature.
//  3. A feature's UI may import no feature but its own.
//  4. A feature's core (a feature package that is not UI) may not import a
//     feature UI, and may import another feature only through featureEdges.
//  5. Infrastructure and feature cores may import a third-party package only
//     if approvedLibraries lists it for them.
func Violation(from, to string) string {
	return "" // TODO
}

// Check returns the forbidden imports of the files of package pkg, sorted.
func Check(pkg string, files map[string]string) []string {
	var out []string

	for name, src := range files {
		imports, err := Imports(src)
		if err != nil {
			out = append(out, fmt.Sprintf("%s: %v", name, err))
			continue
		}

		for _, imp := range imports {
			if reason := Violation(pkg, imp); reason != "" {
				out = append(out, fmt.Sprintf("%s: %s -> %s: %s", name, pkg, imp, reason))
			}
		}
	}

	slices.Sort(out)

	return out
}

func main() {
	files := map[string]string{
		"sync.go": `package connect

import (
	"context"
	"net/http"

	"example.com/watchctl/internal/containers/apps"
	"example.com/watchctl/internal/containers/health"
	"example.com/watchctl/internal/ship/fit"
)
`,
		"handler.go": `package connect

import web "example.com/watchctl/internal/containers/connect/ui/http"
`,
		"retry.go": `package connect

import "github.com/cenkalti/backoff/v4"
`,
	}

	problems := Check(module+"/internal/containers/connect", files)
	for _, p := range problems {
		fmt.Println(p)
	}

	fmt.Println(len(problems), "forbidden imports")
}
