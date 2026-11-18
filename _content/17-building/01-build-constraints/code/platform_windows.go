package main

// platformName and exeSuffix are declared once per target system. The file
// name ends in _windows, so the go command compiles this file only when GOOS=windows.
const (
	platformName = "Windows"
	exeSuffix    = ".exe"
)
