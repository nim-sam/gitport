// Package cli wires the GitPort commands (init, start, version) through the pecan
// command registry and dispatches on the process arguments.
package cli

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/nim-sam/pecan"
)

const usage = `GitPort is a self-hosted, ssh-accessible git server dashboard.

Usage:
  gitport init    Prompt for the server's starter configuration, then create
                  the .gitport directory with the config and database.
  gitport start   Run the server. Requires an initialized repository.
  gitport version Print the installed version (also --version).
`

// GoReleaser sets version at link time. A go install build carries its module version.
var version string

func buildVersion(release string, info *debug.BuildInfo) string {
	if release != "" {
		return release
	}
	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func versionHandler(_ []string) error {
	info, _ := debug.ReadBuildInfo()
	fmt.Println("gitport", buildVersion(version, info))
	return nil
}

// Run registers the command tree and dispatches on os.Args[1:].
func Run() error {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		return versionHandler(nil)
	}

	pecan.NewCommand().
		WithName("").
		WithDesc("GitPort is a self-hosted, ssh-accessible git server dashboard.").
		WithUsage("gitport <command>").
		WithHandler(rootHandler).
		Register()

	pecan.NewCommand().
		WithName("init").
		WithDesc("Initialize a repository as a GitPort server.").
		WithUsage("gitport init").
		WithHandler(initHandler).
		Register()

	pecan.NewCommand().
		WithName("start").
		WithDesc("Run the GitPort server.").
		WithUsage("gitport start").
		WithHandler(startHandler).
		Register()

	pecan.NewCommand().
		WithName("version").
		WithDesc("Print the installed version.").
		WithUsage("gitport version").
		WithHandler(versionHandler).
		Register()

	if _, err := pecan.App("gitport").Launch(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return err
	}
	return nil
}

func rootHandler(_ []string) error {
	fmt.Print(usage)
	return nil
}
