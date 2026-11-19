// Package config holds settings that the rest of the program reads.
package config

import "fmt"

// Name is set when the package is initialized, before any importer runs.
var Name = load("Name", "demo")

func load(key, value string) string {
	fmt.Println("config: var", key)
	return value
}

func init() {
	fmt.Println("config: init")
}
