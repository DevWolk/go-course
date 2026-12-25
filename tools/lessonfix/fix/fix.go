// Package fix runs go fix over lesson code, so the lessons use the
// forms of the Go release the course targets.
//
// Some lessons keep an older form on purpose: it is the lesson's subject, or
// the code is bad so the lesson can show why. keep.json lists them with the
// reason.
package fix

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/workspace"
)

//go:embed keep.json
var keepJSON []byte

// Keep returns the lessons go fix leaves alone and why. A key is a lesson ID
// or "chapter/*" for a whole chapter.
func Keep() (map[string]string, error) {
	keep := map[string]string{}
	if err := json.Unmarshal(keepJSON, &keep); err != nil {
		return nil, fmt.Errorf("keep.json: %w", err)
	}

	return keep, nil
}

// Kept reports whether keep lists the lesson, by ID or by chapter.
func Kept(keep map[string]string, l *content.Lesson) bool {
	if _, ok := keep[l.ID]; ok {
		return true
	}

	_, ok := keep[l.Chapter+"/*"]

	return ok
}

// Change is one lesson file as go fix rewrote it.
type Change struct {
	Name     string // relative to code/ or solution/
	Solution bool
	Data     []byte
}

// Lesson returns the files of the lesson that go fix changes: the starting code,
// and the solution applied over it. When the starting code does not
// type-check, which go fix needs, the files the solution does not replace,
// such as the tests, are fixed together with the solution.
func Lesson(ctx context.Context, l *content.Lesson) ([]Change, error) {
	if !l.HasCode() || l.Expect == content.ExpectBuildError && l.Kind != content.KindExercise {
		return nil, nil // an example that shows a compile error
	}

	var code []Change

	fixed := false

	if l.Expect != content.ExpectBuildError {
		changes, err := fixTree(ctx, l.Files, l.Files)

		switch {
		case err == nil:
			code, fixed = changes, true
		case l.Kind != content.KindExercise:
			return nil, fmt.Errorf("%s: %w", l.ID, err)
		}
	}

	if len(l.Solution) == 0 {
		return code, nil
	}

	report := l.Solution
	if !fixed {
		for _, f := range l.Files {
			if !slices.ContainsFunc(l.Solution, func(s content.File) bool { return s.Name == f.Name }) {
				report = append(slices.Clip(report), f)
			}
		}
	}

	solved, err := fixTree(ctx, append(append([]content.File{}, l.Files...), l.Solution...), report)
	if err != nil {
		return nil, fmt.Errorf("%s solution: %w", l.ID, err)
	}

	for i := range solved {
		solved[i].Solution = slices.ContainsFunc(l.Solution, func(s content.File) bool { return s.Name == solved[i].Name })
	}

	return append(code, solved...), nil
}

// fixTree writes files as a lesson module, runs go fix and returns those of
// report that changed. Later files replace earlier ones of the same name.
func fixTree(ctx context.Context, files, report []content.File) ([]Change, error) {
	dir, err := os.MkdirTemp("", "lessonfix")
	if err != nil {
		return nil, err
	}

	defer func() { _ = os.RemoveAll(dir) }()

	written := map[string][]byte{"go.mod": []byte(workspace.GoMod())}
	for _, f := range files {
		written[f.Name] = f.Data
	}

	for name, data := range written {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, err
		}

		if err := os.WriteFile(path, data, 0o600); err != nil {
			return nil, err
		}
	}

	cmd := exec.CommandContext(ctx, "go", "fix", "./...")
	cmd.Dir = dir

	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off", "GOENV=off", "GOFLAGS=")

	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, errors.New("go fix: " + string(bytes.TrimSpace(out)))
	}

	var changes []Change

	for _, f := range report {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.Name))) //nolint:gosec // G304: a file this function wrote into its own temporary directory
		if err != nil {
			return nil, err
		}

		if !bytes.Equal(data, written[f.Name]) {
			changes = append(changes, Change{Name: f.Name, Data: data})
		}
	}

	return changes, nil
}
