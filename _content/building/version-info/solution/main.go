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
	if linkerVersion != "" {
		return linkerVersion
	}

	if info == nil {
		return "devel"
	}

	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}

	revision := setting(info, "vcs.revision")
	if revision == "" {
		return "devel"
	}

	v := "devel-" + revision[:min(len(revision), 12)]
	if setting(info, "vcs.modified") == "true" {
		v += "-dirty"
	}

	return v
}

// setting returns the value of the build setting key, or "".
func setting(info *debug.BuildInfo, key string) string {
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value
		}
	}

	return ""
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
