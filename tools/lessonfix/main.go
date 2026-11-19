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
			name := target(dir, l, ch)
			if err := os.WriteFile(name, ch.Data, 0o600); err != nil {
				return err
			}

			fmt.Println("fixed", name)
		}
	}

	return nil
}

// target is the file of a change on disk.
func target(dir string, l *content.Lesson, ch lessonfix.Change) string {
	sub := "code"
	if ch.Solution {
		sub = "solution"
	}

	return filepath.Join(dir, filepath.FromSlash(l.ID), sub, filepath.FromSlash(ch.Name))
}
