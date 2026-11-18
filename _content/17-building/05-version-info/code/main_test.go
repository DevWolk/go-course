package main

import (
	"fmt"
	"runtime/debug"
	"testing"
)

const revision = "c059fb2eb0779aadce783228872a8d861abe2ccb"

// built returns build information with the given main module version and
// settings, given as key, value pairs.
func built(mainVersion string, settings ...string) *debug.BuildInfo {
	info := &debug.BuildInfo{
		GoVersion: "go1.25.0",
		Path:      "example.com/tool",
		Main:      debug.Module{Path: "example.com/tool", Version: mainVersion},
	}

	for i := 0; i+1 < len(settings); i += 2 {
		info.Settings = append(info.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
	}

	return info
}

func TestVersion(t *testing.T) {
	tests := []struct {
		name   string
		linker string
		info   *debug.BuildInfo
		want   string
		hint   string // shown when the result is wrong
	}{
		{name: "no build information", info: nil, want: "devel"},
		{name: "-X without build information", linker: "v2.0.0", info: nil, want: "v2.0.0", hint: "a version set with -X wins"},
		{name: "-X wins", linker: "v2.0.0", info: built("v1.4.0"), want: "v2.0.0", hint: "a version set with -X wins over the module version"},
		{name: "tagged build", info: built("v1.4.0"), want: "v1.4.0", hint: "use info.Main.Version when it is set"},
		{name: "tagged build with changes", info: built("v1.4.0+dirty"), want: "v1.4.0+dirty", hint: "use info.Main.Version as it is"},
		{name: "pseudo-version", info: built("v1.4.1-0.20261118224253-c059fb2eb077"), want: "v1.4.1-0.20261118224253-c059fb2eb077"},
		{name: "go run", info: built("(devel)"), want: "devel", hint: "\"(devel)\" means the go command did not know the version"},
		{name: "empty module version", info: built(""), want: "devel"},
		{
			name: "revision only", info: built("(devel)", "vcs", "git", "vcs.revision", revision, "vcs.modified", "false"),
			want: "devel-c059fb2eb077", hint: "use the first 12 characters of the vcs.revision setting",
		},
		{
			name: "revision with changes", info: built("(devel)", "vcs.revision", revision, "vcs.modified", "true"),
			want: "devel-c059fb2eb077-dirty", hint: "append -dirty when vcs.modified is \"true\"",
		},
		{
			name: "short revision", info: built("(devel)", "vcs.revision", "c059fb2"),
			want: "devel-c059fb2", hint: "a revision may be shorter than 12 characters; slicing past its end panics",
		},
		{
			name: "modified without revision", info: built("(devel)", "vcs.modified", "true"),
			want: "devel", hint: "without vcs.revision there is nothing to report but devel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Version(%q, %s) panicked: %v. Hint: %s", tt.linker, describe(tt.info), r, tt.hint)
				}
			}()

			got := Version(tt.linker, tt.info)
			if got == tt.want {
				return
			}

			msg := fmt.Sprintf("Version(%q, %s) = %q; want %q", tt.linker, describe(tt.info), got, tt.want)
			if tt.hint != "" {
				msg += ". Hint: " + tt.hint
			}

			t.Error(msg)
		})
	}
}

// describe shows the parts of info that Version looks at.
func describe(info *debug.BuildInfo) string {
	if info == nil {
		return "nil"
	}

	s := fmt.Sprintf("{Main.Version: %q", info.Main.Version)
	for _, bs := range info.Settings {
		s += ", " + bs.Key + "=" + bs.Value
	}

	return s + "}"
}
