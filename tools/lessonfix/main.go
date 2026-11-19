// Command lessonfix runs go fix over the lessons in a content directory and
// writes the changed files back. Lessons listed in
// internal/lessonfix/keep.json are left alone.
//
//	go run ./tools/lessonfix -content _content
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/lessonfix"
)

func main() {
	dir := flag.String("content", "_content", "course content directory")

	flag.Parse()

	if err := run(context.Background(), *dir); err != nil {
		fmt.Fprintln(os.Stderr, "lessonfix:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir string) error {
	c, err := content.Load(os.DirFS(dir))
	if err != nil {
		return err
	}

	keep, err := lessonfix.Keep()
	if err != nil {
		return err
	}

	for _, l := range c.Lessons() {
		if lessonfix.Kept(keep, l) {
			continue
		}

		changes, err := lessonfix.Fix(ctx, l)
		if err != nil {
			return err
		}

		for _, ch := range changes {
			name, err := target(dir, l, ch)
			if err != nil {
				return err
			}

			if err := os.WriteFile(name, ch.Data, 0o600); err != nil {
				return err
			}

			fmt.Println("fixed", name)
		}
	}

	return nil
}

// target finds the file of a change on disk: lesson directories carry an
// order prefix before the slugs that make up the lesson ID.
func target(dir string, l *content.Lesson, ch lessonfix.Change) (string, error) {
	_, slug, _ := strings.Cut(l.ID, "/")

	chapter, err := numbered(dir, l.Chapter)
	if err != nil {
		return "", err
	}

	lesson, err := numbered(chapter, slug)
	if err != nil {
		return "", err
	}

	sub := "code"
	if ch.Solution {
		sub = "solution"
	}

	return filepath.Join(lesson, sub, filepath.FromSlash(ch.Name)), nil
}

var orderPrefix = regexp.MustCompile(`^[0-9]{2,3}-`)

// numbered returns the directory in dir named NN-slug.
func numbered(dir, slug string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	for _, e := range entries {
		if e.IsDir() && orderPrefix.ReplaceAllString(e.Name(), "") == slug && orderPrefix.MatchString(e.Name()) {
			return filepath.Join(dir, e.Name()), nil
		}
	}

	return "", fmt.Errorf("%s: no directory for %q", dir, slug)
}
