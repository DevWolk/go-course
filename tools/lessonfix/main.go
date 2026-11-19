// Command lessonfix runs go fix over the lessons in a content directory and
// writes the changed files back. Lessons listed in
// internal/lessonfix/keep.json are left alone. A change to an imported
// lesson also goes to the import overlay, so the next import keeps it.
//
//	go run ./tools/lessonfix -content _content -overlay tools/importcourse/overlay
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
	overlay := flag.String("overlay", "tools/importcourse/overlay", "import overlay for imported lessons")

	flag.Parse()

	if err := run(context.Background(), *dir, *overlay); err != nil {
		fmt.Fprintln(os.Stderr, "lessonfix:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir, overlay string) error {
	c, err := content.Load(os.DirFS(dir))
	if err != nil {
		return err
	}

	lay, err := content.ReadLayout(os.DirFS(dir))
	if err != nil {
		return err
	}

	imported := map[string]bool{}

	for _, p := range lay.Parts {
		for _, ch := range p.Chapters {
			for _, l := range ch.Lessons {
				imported[ch.Slug+"/"+l.Slug] = len(l.From) > 0
			}
		}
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
			names := []string{target(dir, l, ch)}
			if imported[l.ID] {
				names = append(names, target(overlay, l, ch))
			}

			for _, name := range names {
				if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
					return err
				}

				if err := os.WriteFile(name, ch.Data, 0o600); err != nil {
					return err
				}

				fmt.Println("fixed", name)
			}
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
