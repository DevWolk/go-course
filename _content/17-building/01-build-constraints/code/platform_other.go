//go:build !linux && !darwin && !windows

package main

// The fallback for every system that has no file of its own.
const (
	platformName = "another system"
	exeSuffix    = ""
)
