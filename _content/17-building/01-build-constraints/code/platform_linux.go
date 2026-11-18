package main

// platformName and exeSuffix are declared once per target system. The file
// name ends in _linux, so the go command compiles this file only when GOOS=linux.
const (
	platformName = "Linux"
	exeSuffix    = ""
)
