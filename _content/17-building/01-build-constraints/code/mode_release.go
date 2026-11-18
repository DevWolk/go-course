//go:build !debug

package main

// debugBuild is false in an ordinary build, such as go run . without flags.
const debugBuild = false
