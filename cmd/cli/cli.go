package main

import (
	"github.com/ju4n97/sentinel/cli/block"
	"github.com/ju4n97/sentinel/cli/version"
	sversion "github.com/ju4n97/sentinel/internal/version"
	"github.com/urfave/cli/v3"
)

// newCLI returns the root Sentinel command.
func newCLI() *cli.Command {
	return &cli.Command{
		Name:                  "sentinel",
		Description:           "Sentinel is a cross-platform system-level website blocker for Linux, macOS, and Windows. Supports blocklists, scheduling, focus sessions, and unblock challenges.",
		Version:               sversion.GetVersion(),
		Usage:                 "command-line tool for blocking websites and managing focus sessions",
		Suggest:               true,
		EnableShellCompletion: true,
		Commands: []*cli.Command{
			version.Command,
			block.Command,
		},
	}
}
