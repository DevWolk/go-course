package main

// platformName and exeSuffix are declared once per target system. The file
// name ends in _darwin, so the go command compiles this file only when GOOS=darwin.
const (
	platformName = "macOS"
	exeSuffix    = ""
)
