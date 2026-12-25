// Package cli adapts the course outline to a terminal command.
package cli

import (
	"github.com/DevWolk/go-course/internal/containers/lessons"
	"github.com/DevWolk/go-course/internal/ship/clix"
)

// Command runs the lessons actions from a terminal.
type Command struct {
	Actions lessons.Actions
	Out     *clix.Printer
}

// List prints every lesson and marks the completed ones.
func (c Command) List() error {
	course, err := c.Actions.Outline.Run()
	if err != nil {
		return err
	}

	for _, ch := range course.Chapters {
		c.Out.Printf("%s\n", ch.Title)

		for _, l := range ch.Lessons {
			mark := " "
			if course.Progress[l.ID].Done {
				mark = "x"
			}

			c.Out.Printf("  [%s] %-40s %s\n", mark, l.ID, l.Title)
		}
	}

	return c.Out.Err()
}
