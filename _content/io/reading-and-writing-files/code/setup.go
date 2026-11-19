package main

import "os"

// On the Go by Example site, the shell creates /tmp/dat before the program
// reads it:
//
//	$ echo "hello" > /tmp/dat
//	$ echo "go" >> /tmp/dat
//
// This init does the same, so that Run works.
func init() {
	if err := os.WriteFile("/tmp/dat", []byte("hello\ngo\n"), 0o644); err != nil {
		panic(err)
	}
}
