package cli

import (
	"fmt"
	"runtime/debug"
)

// Version is set at build time by GoReleaser through -ldflags.
var Version = ""

// currentVersion returns the build-time version when set, the module version
// recorded for `go install` builds, or "dev" for local builds.
func currentVersion() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func versionHandler(_ []string) error {
	fmt.Println(currentVersion())
	return nil
}
