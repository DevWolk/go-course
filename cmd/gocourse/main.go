// Command gocourse serves the interactive Go course on localhost and checks
// lessons from the terminal.
package main

import (
	"os"

	"github.com/DevWolk/go-course/internal/app/cli"
)

var version = "dev" // set by the build

func main() { os.Exit(cli.Run(version, os.Args[1:], os.Stdout, os.Stderr)) }
