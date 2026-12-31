package main

import (
	"runtime/debug"
	"strings"
)

// version is the Git tag this program was built from, such as "0.8.0". Go
// records it during the build, so it can't differ from the code that is running.
// Without a tag it names the commit, or is "dev" when Go recorded nothing.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	return versionName(info.Main.Version)
}

func versionName(recorded string) string {
	if recorded == "" || recorded == "(devel)" {
		return "dev"
	}
	return strings.TrimPrefix(recorded, "v")
}
