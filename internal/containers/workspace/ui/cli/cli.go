// Package cli adapts the learner's files to terminal commands.
package cli

import (
	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/clix"
)

// Command runs the workspace actions from a terminal.
type Command struct {
	Actions workspace.Actions
	Out     *clix.Printer
}

// Path prints the lesson's directory.
func (c Command) Path(id string) error {
	dir, err := c.Actions.Path.Run(id)
	if err != nil {
		return err
	}

	c.Out.Printf("%s\n", dir)

	return nil
}

// Reset restores the lesson's starting code.
func (c Command) Reset(id string) error {
	_, err := c.Actions.Reset.Run(id)

	return err
}
