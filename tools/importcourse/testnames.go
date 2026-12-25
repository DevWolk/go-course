package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// testOnly matches names with the word test, bench or case in them, which a
// learner would not pick for the code under test.
var testOnly = regexp.MustCompile(`^(test|bench|case)|(Test|Bench(mark)?|Case)s?([A-Z0-9.]|$)|tests$|^_$`)

// noteTestNames ends a practice problem's text with the names its test files
// declare. They share the package with the learner's code, and a solution that
// declares one of them again does not build with the tests.
func noteTestNames(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "code", "*_test.go"))
	if err != nil {
		return err
	}

	names := map[string]bool{}

	for _, name := range files {
		src, err := readFile(name)
		if err != nil {
			return err
		}

		if err := addTestNames(names, src); err != nil {
			return err
		}
	}

	// The methods of a type that the tests declare go with the type.
	maps.DeleteFunc(names, func(name string, _ bool) bool {
		recv, _, method := strings.Cut(name, ".")
		return method && names[recv]
	})

	if len(names) == 0 {
		return nil
	}

	lesson := filepath.Join(dir, "lesson.md")

	text, err := readFile(lesson)
	if err != nil {
		return err
	}

	list := "`" + strings.Join(slices.Sorted(maps.Keys(names)), "`, `") + "`"
	note := "\n## Names the tests use\n\nThe test files are part of the same package and already declare " + list + ". Give your own declarations other names, or the tests do not build.\n"

	return writeFile(lesson, append(text, note...))
}

// addTestNames adds the package-level names src declares, and its methods as
// "Type.Method", without the ones that only a test would have.
func addTestNames(names map[string]bool, src []byte) error {
	f, err := parser.ParseFile(token.NewFileSet(), "test.go", src, parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	var found []string

	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
			found = append(found, methodName(fn))
			continue
		}

		found = append(found, declNames(d)...)
	}

	for _, name := range found {
		if !testOnly.MatchString(name) && !strings.HasPrefix(name, "Example") {
			names[name] = true
		}
	}

	return nil
}

// methodName is "Type.Method" for a method.
func methodName(d *ast.FuncDecl) string {
	t := d.Recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}

	return types.ExprString(t) + "." + d.Name.Name
}
