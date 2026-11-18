package main

import (
	"fmt"
	"runtime/debug"
)

// version is empty unless the build sets it:
//
//	go build -ldflags "-X main.version=v1.2.3"
var version string

// Version returns the version a "version" command prints. It picks the first
// of these that applies:
//
//  1. linkerVersion, when it is not empty;
//  2. info.Main.Version, when it is neither empty nor "(devel)";
//  3. "devel-" and the first 12 characters of the vcs.revision setting, with
//     "-dirty" appended when the vcs.modified setting is "true";
//  4. "devel".
//
// info is nil when the binary has no build information.
func Version(linkerVersion string, info *debug.BuildInfo) string {
	// TODO: implement the four steps.
	return "devel"
}

func main() {
	info, ok := debug.ReadBuildInfo()
	fmt.Println("version:", Version(version, info))

	if !ok {
		fmt.Println("no build information")
		return
	}

	fmt.Println("built with:", info.GoVersion)
	fmt.Println("main module:", info.Main.Path, info.Main.Version)

	for _, s := range info.Settings {
		fmt.Printf("  %s=%s\n", s.Key, s.Value)
	}
}
