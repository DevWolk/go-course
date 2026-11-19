package main

import (
	"fmt"
	"os"
)

// main runs the examples of this lesson in order. On the Go by Example site
// each program is built and started with arguments in the shell; here main
// sets os.Args to those arguments before each example.
func main() {
	fmt.Println("== Command-Line Arguments ==")
	os.Args = []string{"command-line-arguments", "a", "b", "c", "d"}
	exampleCommandLineArguments()
	fmt.Println()
	fmt.Println("== Command-Line Flags ==")
	os.Args = []string{"command-line-flags", "-word=opt", "-numb=7", "-fork", "-svar=flag"}
	exampleCommandLineFlags()
	fmt.Println()
	fmt.Println("== Command-Line Subcommands ==")
	os.Args = []string{"command-line-subcommands", "foo", "-enable", "-name=joe", "a1", "a2"}
	exampleCommandLineSubcommands()
	os.Args = []string{"command-line-subcommands", "bar", "-level", "8", "a1"}
	exampleCommandLineSubcommands()
}
