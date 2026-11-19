package main

import (
	"fmt"
	"regexp"
)

// This pattern is part of the program. If it does not compile, the program
// is wrong, so MustCompile panics as soon as the program starts.
var versionRE = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// compileFilter gets its pattern from the user, who can make a typo.
// That is an error, not a panic.
func compileFilter(pattern string) (*regexp.Regexp, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("filter: %w", err)
	}

	return re, nil
}

// safely runs one job and turns a panic into an error, so a bug in one job
// does not stop the others. recover only works in a deferred function.
func safely(name string, job func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("job %s panicked: %v", name, r)
		}
	}()

	job()

	return nil
}

func main() {
	fmt.Println("v1.2.3 is a version:", versionRE.MatchString("v1.2.3"))

	if _, err := compileFilter("[a-z"); err != nil {
		fmt.Println(err)
	}

	err := safely("count words", func() {
		var counts map[string]int
		counts["go"]++ // bug: a nil map cannot be written to
	})
	fmt.Println(err)

	err = safely("say hello", func() {
		fmt.Println("hello")
	})
	fmt.Println("second job error:", err)
}
